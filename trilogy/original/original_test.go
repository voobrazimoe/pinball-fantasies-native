package original

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ulikunitz/xz/lzma"
)

type packedFile struct {
	name string
	data []byte
}

// installerBytes builds a small installer with Inno Setup's layout: the
// loader's table, the two header blocks, then one LZMA2 chunk a file.
func installerBytes(t *testing.T, files []packedFile) []byte {
	t.Helper()
	le := binary.LittleEndian
	str := func(s string) []byte {
		u := utf16le(s)
		return append(le.AppendUint32(nil, uint32(len(u))), u...)
	}
	var entries, records, data []byte
	// a shortcut names {app} as well and must not be taken for a file
	entries = append(entries, str("{group}\\Game")...)
	entries = append(entries, str("{app}\\DOSBOX\\dosbox.exe")...)
	entries = append(entries, make([]byte, 200)...)
	entries[len(entries)-100] = 1
	for i, f := range files {
		entries = append(entries, str("")...)
		entries = append(entries, str("{app}\\"+strings.ReplaceAll(f.name, "/", "\\"))...)
		for range 8 {
			entries = append(entries, str("")...)
		}
		entries = append(entries, make([]byte, 20)...) // Windows versions
		entries = le.AppendUint32(entries, uint32(i))
		entries = append(entries, make([]byte, 12)...) // attributes, external size
		entries = append(entries, 0xff, 0xff, 0, 0, 0)

		var chunk bytes.Buffer
		chunk.WriteByte(0x18)
		w, err := lzma.Writer2Config{DictCap: 1 << 23}.NewWriter2(&chunk)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(f.data)
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		sum := sha1.Sum(f.data)
		records = append(records, make([]byte, 8)...)
		records = le.AppendUint32(records, uint32(len(data)))
		records = le.AppendUint64(records, 0)
		records = le.AppendUint64(records, uint64(len(f.data)))
		records = le.AppendUint64(records, uint64(chunk.Len()))
		records = append(records, sum[:]...)
		records = append(records, make([]byte, 18)...)
		data = append(append(data, "zlb\x1a"...), chunk.Bytes()...)
	}
	block := func(b []byte, packed bool) []byte {
		if packed {
			var z bytes.Buffer
			w, err := lzma.WriterConfig{DictCap: 1 << 20, EOSMarker: true}.NewWriter(&z)
			if err != nil {
				t.Fatal(err)
			}
			w.Write(b)
			w.Close()
			b = append(z.Bytes()[:5:5], z.Bytes()[13:]...)
		}
		var body []byte
		for len(b) != 0 {
			n := min(len(b), 4096)
			body = le.AppendUint32(body, crc32.ChecksumIEEE(b[:n]))
			body = append(body, b[:n]...)
			b = b[n:]
		}
		head := le.AppendUint32(nil, uint32(len(body)))
		if packed {
			head = append(head, 1)
		} else {
			head = append(head, 0)
		}
		return append(append(le.AppendUint32(nil, crc32.ChecksumIEEE(head)), head...), body...)
	}
	const table = 128
	out := make([]byte, table+44)
	copy(out, "MZ")
	dataAt := len(out)
	out = append(out, data...)
	headersAt := len(out)
	version := make([]byte, innoVersionSize)
	copy(version, "Inno Setup Setup Data (5.5.0) (u)")
	out = append(out, version...)
	out = append(out, block(entries, true)...)
	out = append(out, block(records, false)...)
	copy(out[table:], innoMark)
	le.PutUint32(out[table+12:], 1)
	le.PutUint32(out[table+32:], uint32(headersAt))
	le.PutUint32(out[table+36:], uint32(dataAt))
	le.PutUint32(out[table+40:], crc32.ChecksumIEEE(out[table:table+40]))
	return out
}

// discBytes builds an image with raw 2352-byte sectors, the data 24 bytes
// in, like game.gog: root/dir/file.
func discBytes(dir, file string, data []byte) []byte {
	le := binary.LittleEndian
	record := func(name string, lba, length int, folder bool) []byte {
		r := make([]byte, (33+len(name)+1)/2*2)
		r[0] = byte(len(r))
		le.PutUint32(r[2:], uint32(lba))
		le.PutUint32(r[10:], uint32(length))
		if folder {
			r[25] = 2
		}
		r[32] = byte(len(name))
		copy(r[33:], name)
		return r
	}
	img := make([]byte, 24*2352)
	put := func(lba int, b []byte) { copy(img[lba*2352+24:], b) }
	put(16, append([]byte("\x01CD001"), make([]byte, 150)...))
	put(16, append(append([]byte("\x01CD001"), make([]byte, 150)...), record("\x00", 20, 2048, true)...))
	put(20, record(dir, 21, 2048, true))
	put(21, record(file+";1", 22, len(data), false))
	put(22, data)
	return img
}

func holds(name string) func(string) bool {
	return func(dir string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	}
}

func write(t *testing.T, name string, b []byte) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, b, 0600); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestFind(t *testing.T) {
	want := []byte("table data")
	disc := discBytes("FANTASY", "TABLE1.PRG", want)
	setup := installerBytes(t, []packedFile{
		{"readme.txt", []byte("hello")}, {"game.gog", disc}, {"MUSIC/Track02.ogg", []byte("ogg")}, {"DOSBOX/dosbox.conf", []byte("x")},
	})
	root := t.TempDir()
	loose := write(t, filepath.Join(root, "loose", "PFD", "FANTASY", "TABLE1.PRG"), want)
	installed := write(t, filepath.Join(root, "installed", "game.gog"), disc)
	installer := write(t, filepath.Join(root, "downloads", "setup_game.exe"), setup)
	write(t, filepath.Join(root, "downloads", "other.exe"), []byte("MZ something else"))
	for name, chosen := range map[string]string{
		"folder": filepath.Dir(loose), "folder above": filepath.Join(root, "loose"), "one file": loose,
		"installation": filepath.Dir(installed), "image": installed,
		"installer": installer, "folder with an installer": filepath.Dir(installer),
	} {
		temp := t.TempDir()
		dir, cleanup, err := Find(chosen, temp, holds("TABLE1.PRG"))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if b, _ := os.ReadFile(filepath.Join(dir, "TABLE1.PRG")); !bytes.Equal(b, want) {
			t.Errorf("%s: read %q", name, b)
		}
		cleanup()
		if left, _ := os.ReadDir(temp); len(left) != 0 {
			t.Errorf("%s: left %v", name, left)
		}
	}
	// a game may want the installation itself, not what is in its image
	dir, cleanup, err := Find(installer, t.TempDir(), holds("game.gog"))
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if b, _ := os.ReadFile(filepath.Join(dir, "MUSIC", "Track02.ogg")); string(b) != "ogg" {
		t.Errorf("music %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "DOSBOX")); err == nil {
		t.Error("unpacked DOSBox")
	}
}

func TestFindRefuses(t *testing.T) {
	temp := t.TempDir()
	if _, _, err := Find(t.TempDir(), temp, holds("TABLE1.PRG")); !errors.Is(err, ErrNotFound) {
		t.Error("empty folder:", err)
	}
	good := installerBytes(t, []packedFile{{"TABLE1.PRG", bytes.Repeat([]byte("data"), 500)}})
	at := bytes.Index(good, []byte("zlb\x1a"))
	for name, b := range map[string][]byte{
		"cut":        good[:len(good)-40],
		"no headers": good[:len(good)/2],
		"changed":    append(append(bytes.Clone(good[:at+12]), good[at+12]^0x55), good[at+13:]...),
	} {
		p := write(t, filepath.Join(t.TempDir(), "setup.exe"), b)
		if _, _, err := Find(p, temp, holds("TABLE1.PRG")); err == nil {
			t.Errorf("%s installer accepted", name)
		} else {
			t.Log(name, err)
		}
	}
	outside := write(t, filepath.Join(t.TempDir(), "setup.exe"), installerBytes(t, []packedFile{{"../../TABLE1.PRG", []byte("x")}}))
	if _, _, err := Find(outside, temp, holds("TABLE1.PRG")); err == nil {
		t.Error("a file outside the folder was accepted")
	}
	if left, _ := os.ReadDir(temp); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

// TestInstallers unpacks real installers: ORIGINAL_INSTALLERS is a folder
// with setup_*.exe files, each of which must hold a disc image.
func TestInstallers(t *testing.T) {
	dir := os.Getenv("ORIGINAL_INSTALLERS")
	if dir == "" {
		t.Skip("ORIGINAL_INSTALLERS not set")
	}
	names, _ := filepath.Glob(filepath.Join(dir, "setup_*.exe"))
	for _, name := range names {
		t.Run(filepath.Base(name), func(t *testing.T) {
			t.Parallel()
			_, cleanup, err := Find(name, t.TempDir(), holds("game.gog"))
			if err != nil {
				t.Fatal(err)
			}
			cleanup()
		})
	}
}

// A folder with the installers of several games, as a program for all of them
// imports it.
func TestScan(t *testing.T) {
	root, temp := t.TempDir(), t.TempDir()
	write(t, filepath.Join(root, "setup_a.exe"), installerBytes(t, []packedFile{
		{"game.gog", discBytes("GAME", "A.PRG", []byte("a"))}, {"MUSIC/Track02.ogg", []byte("ogg")}, {"DOSBOX/A.PRG", []byte("x")}}))
	write(t, filepath.Join(root, "more", "setup_b.exe"), installerBytes(t, []packedFile{{"B.PRG", []byte("b")}}))
	write(t, filepath.Join(root, "loose", "deep", "C.PRG"), []byte("c"))
	write(t, filepath.Join(root, "setup_cut.exe"), installerBytes(t, []packedFile{{"D.PRG", bytes.Repeat([]byte("d"), 500)}})[:300])
	found := map[string]Place{}
	var unpacked []string
	s := &Scanner{Temp: temp, Visit: func(p Place) (bool, error) {
		for _, name := range []string{"A.PRG", "B.PRG", "C.PRG"} {
			if _, err := os.Stat(filepath.Join(p.Dir(), name)); err == nil {
				found[name] = p
				if name == "A.PRG" {
					// what lies beside the image is still there
					if _, err := os.Stat(filepath.Join(p.Trail[len(p.Trail)-3], "MUSIC", "Track02.ogg")); err != nil {
						t.Error(p.Trail, err)
					}
				}
				return false, nil
			}
		}
		return true, nil
	}, Unpack: func(name string) error { unpacked = append(unpacked, filepath.Base(name)); return nil }}
	if err := s.Scan(root); err != nil {
		t.Fatal(err)
	}
	if len(found) != 3 || !found["A.PRG"].Packed || !found["B.PRG"].Packed || found["C.PRG"].Packed {
		t.Errorf("found %v", found)
	}
	if s.Problem() == nil {
		t.Error("the cut installer is not reported")
	}
	if left, _ := os.ReadDir(temp); len(left) != 0 {
		t.Errorf("left %v", left)
	}
	t.Log(unpacked, s.Problem())
}
