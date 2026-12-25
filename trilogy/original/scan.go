package original

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Place is a folder that Scan passes.
type Place struct {
	// Trail are the folders from the chosen one down to this one. Below a
	// folder with an image or an installer comes the folder it was unpacked
	// to, so that what lies beside the image, as the CD's music tracks of a GOG
	// installation do, can be told from a place inside it.
	Trail []string
	// Packed tells that the place was unpacked, from an image or an installer.
	Packed bool
}

// Dir is the place's own folder.
func (p Place) Dir() string { return p.Trail[len(p.Trail)-1] }

// Scanner looks through whatever the player chose for more than one game.
type Scanner struct {
	// Temp is the folder in which images and installers are unpacked, each
	// into a new folder that goes as soon as Scan is through with it.
	Temp string
	// Visit gets every folder, each before those below it. It copies what it
	// wants before it returns. When it returns false, Scan does not go into the
	// folder or what is packed there; fs.SkipAll ends the scan without an error.
	Visit func(Place) (enter bool, err error)
	// Unpack, when set, is called before an image or installer is unpacked.
	// An error ends the scan.
	Unpack func(name string) error

	folders int
	problem error
}

// Scan passes chosen, a folder or a file, what is packed in it and the folders
// below. Installers count in the chosen folder and the ones right in it.
// Problem has the first installer that could not be read, which does not end
// the scan. The player's own files are only read.
func (s *Scanner) Scan(chosen string) error {
	s.folders, s.problem = 0, nil
	err := s.choice(chosen)
	if errors.Is(err, fs.SkipAll) {
		return nil
	}
	return err
}

// Problem is the first installer or image that could not be read, or nil.
func (s *Scanner) Problem() error { return s.problem }

func (s *Scanner) choice(chosen string) error {
	info, err := os.Stat(chosen)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return s.folder(Place{Trail: []string{chosen}}, 0)
	}
	beside := Place{Trail: []string{filepath.Dir(chosen)}}
	switch {
	case isInstaller(chosen):
		if ok, err := s.installer(beside, chosen); ok || err != nil {
			return err
		}
	case isImage(chosen):
		if ok, err := s.image(beside, chosen); ok || err != nil {
			return err
		}
	}
	if s.problem != nil {
		return nil
	}
	// one of the game's own files stands for its folder
	_, err = s.Visit(beside)
	return err
}

func (s *Scanner) folder(p Place, depth int) error {
	enter, err := s.Visit(p)
	if err != nil || !enter {
		return err
	}
	if s.folders++; s.folders > maxFolders {
		return nil
	}
	entries, err := os.ReadDir(p.Dir())
	if err != nil {
		return nil // no permission: not a game's folder
	}
	var below []string
	for _, e := range entries {
		name := filepath.Join(p.Dir(), e.Name())
		var err error
		switch {
		case e.IsDir():
			if !strings.HasPrefix(e.Name(), ".") {
				below = append(below, name)
			}
		case isImage(name):
			_, err = s.image(p, name)
		case !p.Packed && depth <= 1 && isInstaller(name):
			_, err = s.installer(p, name)
		}
		if err != nil {
			return err
		}
	}
	if depth == maxDepth {
		return nil
	}
	for _, name := range below {
		if err := s.folder(Place{Trail: p.with(name), Packed: p.Packed}, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (p Place) with(dir string) []string {
	return append(p.Trail[:len(p.Trail):len(p.Trail)], dir)
}

// image and installer tell whether name is one.
func (s *Scanner) image(p Place, name string) (bool, error) {
	iso, err := OpenImage(name)
	if err != nil {
		return false, nil
	}
	defer iso.Close()
	return true, s.unpacked(p, name, func(dir string) error { return iso.Extract("", dir) })
}

func (s *Scanner) installer(p Place, name string) (bool, error) {
	in, err := openInstaller(name)
	if err != nil {
		if !errors.Is(err, errNotInstaller) {
			s.failed(name, err)
		}
		return false, nil
	}
	defer in.Close()
	return true, s.unpacked(p, name, func(dir string) error { return in.Extract(dir, gameFile) })
}

func (s *Scanner) unpacked(p Place, name string, fill func(dir string) error) error {
	if s.Unpack != nil {
		if err := s.Unpack(name); err != nil {
			return err
		}
	}
	dir, err := os.MkdirTemp(s.Temp, ".original-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := fill(dir); err != nil {
		s.failed(name, err)
		return nil
	}
	return s.folder(Place{Trail: p.with(dir), Packed: true}, 0)
}

func (s *Scanner) failed(name string, err error) {
	if s.problem == nil {
		s.problem = &fs.PathError{Op: "read", Path: filepath.Base(name), Err: err}
	}
}
