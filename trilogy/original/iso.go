package original

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Image reads an ISO 9660 image with 2048-byte sectors or raw 2352-byte ones
// (game.gog is MODE2 with the data 24 bytes into each sector).
type Image struct {
	f          *os.File
	size, data int64
	length     int64
	root       entry
}

type entry struct {
	name   string
	lba    uint32
	length uint32
	dir    bool
}

// OpenImage opens an image and finds its primary volume descriptor.
func OpenImage(name string) (*Image, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	iso := &Image{f: f, length: info.Size()}
	for _, l := range [][2]int64{{2352, 16}, {2352, 24}, {2048, 0}} {
		iso.size, iso.data = l[0], l[1]
		b, err := iso.read(16, 2048)
		if err == nil && string(b[1:6]) == "CD001" {
			iso.root = parseEntry(b[156:190])
			return iso, nil
		}
	}
	f.Close()
	return nil, errors.New("not an ISO 9660 image")
}

func (iso *Image) Close() error { return iso.f.Close() }

func (iso *Image) read(lba uint32, n uint32) ([]byte, error) {
	if int64(n)/2048*iso.size > iso.length {
		return nil, errors.New("damaged disc image")
	}
	sectors := (int64(n) + 2047) / 2048
	raw := make([]byte, sectors*iso.size)
	if _, err := iso.f.ReadAt(raw, int64(lba)*iso.size); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	out := make([]byte, 0, sectors*2048)
	for ; len(raw) != 0; raw = raw[iso.size:] {
		out = append(out, raw[iso.data:iso.data+2048]...)
	}
	return out[:n], nil
}

func parseEntry(r []byte) entry {
	nl := min(int(r[32]), len(r)-33)
	name := string(r[33 : 33+nl])
	if i := strings.IndexByte(name, ';'); i >= 0 {
		name = name[:i]
	}
	return entry{name: name, lba: binary.LittleEndian.Uint32(r[2:]), length: binary.LittleEndian.Uint32(r[10:]), dir: r[25]&2 != 0}
}

func (iso *Image) list(dir entry) ([]entry, error) {
	data, err := iso.read(dir.lba, dir.length)
	if err != nil {
		return nil, err
	}
	var out []entry
	for i := 0; i < len(data); {
		l := int(data[i])
		if l == 0 {
			i = (i/2048 + 1) * 2048
			continue
		}
		if i+l > len(data) || l < 34 {
			break
		}
		r := data[i : i+l]
		i += l
		if r[32] == 1 && (r[33] == 0 || r[33] == 1) {
			continue
		}
		out = append(out, parseEntry(r))
	}
	return out, nil
}

func (iso *Image) find(rel string) (entry, error) {
	cur := iso.root
	cur.name = ""
	for _, p := range strings.Split(rel, "/") {
		if p == "" {
			continue
		}
		ents, err := iso.list(cur)
		if err != nil {
			return entry{}, err
		}
		i := slices.IndexFunc(ents, func(e entry) bool { return strings.EqualFold(e.name, p) })
		if i < 0 {
			return entry{}, fmt.Errorf("%s: %w", rel, os.ErrNotExist)
		}
		cur = ents[i]
	}
	return cur, nil
}

// Has tells whether the slash path rel is on the disc, without case.
func (iso *Image) Has(rel string) bool {
	_, err := iso.find(rel)
	return err == nil
}

// Extract writes the folder or file rel ("" for the whole disc) to dst,
// names below it in upper case.
func (iso *Image) Extract(rel, dst string) error {
	e, err := iso.find(rel)
	if err != nil {
		return err
	}
	return iso.extract(e, dst, 0)
}

func (iso *Image) extract(e entry, dst string, depth int) error {
	if depth > 8 { // ISO 9660's own limit
		return errors.New("damaged disc image")
	}
	if e.name != "" && !filepath.IsLocal(e.name) {
		return fmt.Errorf("bad name in the disc image: %q", e.name)
	}
	if !e.dir {
		b, err := iso.read(e.lba, e.length)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0600)
	}
	if err := os.MkdirAll(dst, 0700); err != nil {
		return err
	}
	ents, err := iso.list(e)
	if err != nil {
		return err
	}
	for _, c := range ents {
		if err := iso.extract(c, filepath.Join(dst, strings.ToUpper(c.name)), depth+1); err != nil {
			return err
		}
	}
	return nil
}
