// Package original finds a game's original files in whatever the player
// has: the game's folder, a folder above it, a CD image, a GOG
// installation (its CD is the image game.gog) or a GOG installer that was
// never run. The game itself says which folder holds its files, so nothing
// here depends on a release or its version.
package original

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ErrNotFound reports a choice without the game's files.
var ErrNotFound = errors.New("the original game files were not found there")

const (
	maxDepth   = 4    // folders below the chosen one
	maxFolders = 2000 // a wrong choice, such as a whole drive, ends soon
)

// Find returns the folder that holds the game's files, as has tells, in or
// below chosen, a folder or a file. Files packed in images and installers
// are unpacked into a new folder below temp; cleanup removes it. The
// player's own files are only read.
func Find(chosen, temp string, has func(dir string) bool) (dir string, cleanup func(), err error) {
	s := &search{temp: temp, has: has}
	dir, err = s.choice(chosen)
	if err == nil && dir == "" {
		err = ErrNotFound
		if s.problem != nil {
			err = s.problem
		}
	}
	if err != nil {
		s.cleanup()
		return "", func() {}, err
	}
	return dir, s.cleanup, nil
}

type search struct {
	temp    string
	made    []string
	has     func(string) bool
	folders int
	problem error // the first installer or image that could not be read
}

func (s *search) cleanup() {
	for _, d := range s.made {
		os.RemoveAll(d)
	}
	s.made = nil
}

func (s *search) stage() (string, error) {
	d, err := os.MkdirTemp(s.temp, ".original-*")
	if err == nil {
		s.made = append(s.made, d)
	}
	return d, err
}

func (s *search) choice(chosen string) (string, error) {
	info, err := os.Stat(chosen)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return s.folder(chosen, 0, true)
	}
	switch {
	case isInstaller(chosen):
		return s.installer(chosen)
	case isImage(chosen):
		return s.image(chosen)
	}
	// one of the game's own files stands for its folder
	return s.folder(filepath.Dir(chosen), 0, false)
}

// folder looks at dir itself, then at what is packed in it, then below it.
func (s *search) folder(dir string, depth int, installers bool) (string, error) {
	if s.has(dir) {
		return dir, nil
	}
	if s.folders++; s.folders > maxFolders {
		return "", nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil // no permission: not the game's folder
	}
	var below []string
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		switch {
		case e.IsDir():
			if !strings.HasPrefix(e.Name(), ".") {
				below = append(below, p)
			}
			continue
		case isImage(p):
			if found, err := s.image(p); found != "" || err != nil {
				return found, err
			}
		case installers && isInstaller(p):
			if found, err := s.installer(p); found != "" || err != nil {
				return found, err
			}
		}
	}
	if depth == maxDepth {
		return "", nil
	}
	for _, p := range below {
		if found, err := s.folder(p, depth+1, false); found != "" || err != nil {
			return found, err
		}
	}
	return "", nil
}

func (s *search) image(name string) (string, error) {
	iso, err := OpenImage(name)
	if err != nil {
		return "", nil
	}
	defer iso.Close()
	return s.unpacked(func(dir string) error { return iso.Extract("", dir) })
}

func (s *search) installer(name string) (string, error) {
	in, err := openInstaller(name)
	if err != nil {
		if !errors.Is(err, errNotInstaller) {
			s.failed(err)
		}
		return "", nil
	}
	defer in.Close()
	return s.unpacked(func(dir string) error {
		return in.Extract(dir, gameFile)
	})
}

// gameFile leaves out what GOG adds to a game: DOSBox and its own files.
func gameFile(file string) bool {
	top, _, _ := strings.Cut(strings.ToUpper(file), "/")
	return top != "DOSBOX" && top != "__SUPPORT"
}

// unpacked fills a new folder and looks for the game in it. A folder
// without the game goes at once.
func (s *search) unpacked(fill func(dir string) error) (string, error) {
	dir, err := s.stage()
	if err != nil {
		return "", err
	}
	if err := fill(dir); err != nil {
		s.failed(err)
	} else if found, err := s.folder(dir, 0, false); found != "" || err != nil {
		return found, err
	}
	os.RemoveAll(dir)
	return "", nil
}

func (s *search) failed(err error) {
	if s.problem == nil {
		s.problem = err
	}
}

func isImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".gog", ".iso", ".bin", ".img":
		return true
	}
	return false
}

func isInstaller(name string) bool { return strings.EqualFold(filepath.Ext(name), ".exe") }
