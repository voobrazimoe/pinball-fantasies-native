package original

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"compress/zlib"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/ulikunitz/xz/lzma"
)

// Inno Setup is the installer GOG packs its Windows games with. The reader
// finds its files from the structures the versions have in common and checks
// each extracted file with the checksum the installer stores, so it is not
// tied to one version of Inno Setup or of a game's installer.

var errNotInstaller = errors.New("not an Inno Setup installer")

// The setup loader's offset table starts with this mark.
var innoMark = []byte("rDlPtS\xcd\xe6\xd7\x7b\x0b\x2a")

const (
	innoVersionSize = 64       // the version text before the headers
	innoMaxHeader   = 64 << 20 // unpacked headers of any real installer fit
	innoMaxFile     = 1 << 30
	readAhead       = 1 << 20
)

type installer struct {
	f     *os.File
	data  int64 // where the file data starts
	files []innoFile
}

// innoFile is one file under {app}, the folder the game installs into.
type innoFile struct {
	name     string // slash path below {app}
	chunk    int64  // the compressed chunk, from data
	offset   int64  // place in the unpacked chunk
	size     int64
	packed   int64 // the chunk's compressed size
	checksum []byte
}

// openInstaller reads the file list of an Inno Setup installer.
func openInstaller(name string) (*installer, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	s := &installer{f: f}
	if err := s.readHeaders(); err != nil {
		f.Close()
		return nil, err
	}
	return s, nil
}

func (s *installer) Close() error { return s.f.Close() }

func (s *installer) readHeaders() error {
	at, err := s.offsets()
	if err != nil {
		return err
	}
	version := make([]byte, innoVersionSize)
	if _, err := s.f.ReadAt(version, at); err != nil || !bytes.HasPrefix(version, []byte("Inno Setup Setup Data (")) {
		return errNotInstaller
	}
	r := io.NewSectionReader(s.f, at+innoVersionSize, 1<<62-at)
	entries, err := innoBlock(r)
	if err != nil {
		return fmt.Errorf("unsupported installer (%s): %w", strings.TrimRight(string(version), "\x00"), err)
	}
	locations, err := innoBlock(r)
	if err != nil {
		return fmt.Errorf("unsupported installer (%s): %w", strings.TrimRight(string(version), "\x00"), err)
	}
	if err := s.list(entries, locations); err != nil {
		return fmt.Errorf("unsupported installer (%s): %w", strings.TrimRight(string(version), "\x00"), err)
	}
	return nil
}

// offsets finds the headers and the file data through the loader's table,
// which sits in the resources near the start of the program.
func (s *installer) offsets() (headers int64, err error) {
	head := make([]byte, 4<<20)
	n, err := s.f.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return 0, err
	}
	head = head[:n]
	if !bytes.HasPrefix(head, []byte("MZ")) {
		return 0, errNotInstaller
	}
	for {
		i := bytes.Index(head, innoMark)
		if i < 0 {
			return 0, errNotInstaller
		}
		head = head[i:]
		if len(head) >= 44 {
			// mark, table version, total size, then the setup program's
			// offset, size and checksum, the two offsets, the table's checksum
			le := binary.LittleEndian
			if le.Uint32(head[12:]) == 1 && crc32.ChecksumIEEE(head[:40]) == le.Uint32(head[40:]) {
				s.data = int64(le.Uint32(head[36:]))
				if s.data == 0 {
					return 0, errors.New("the installer's data is in separate .bin files; install the game and choose its folder")
				}
				return int64(le.Uint32(head[32:])), nil
			}
		}
		head = head[1:]
	}
}

// innoBlock reads one header block: checksum, stored size, a compressed
// flag, then pieces of up to 4096 bytes behind their own checksums.
func innoBlock(r io.Reader) ([]byte, error) {
	var head [9]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return nil, err
	}
	le := binary.LittleEndian
	size := int64(le.Uint32(head[4:]))
	if crc32.ChecksumIEEE(head[4:]) != le.Uint32(head[:]) || size > innoMaxHeader {
		return nil, errors.New("unknown header layout")
	}
	stored := make([]byte, 0, size)
	for size > 0 {
		piece := make([]byte, min(size, 4096+4))
		if _, err := io.ReadFull(r, piece); err != nil {
			return nil, err
		}
		if len(piece) < 5 || crc32.ChecksumIEEE(piece[4:]) != le.Uint32(piece) {
			return nil, errors.New("damaged header")
		}
		stored = append(stored, piece[4:]...)
		size -= int64(len(piece))
	}
	if head[8] == 0 {
		return stored, nil
	}
	z, err := lzma1(bytes.NewReader(stored))
	if err != nil {
		return nil, err
	}
	out, err := io.ReadAll(io.LimitReader(z, innoMaxHeader))
	// The stream has no end mark in some versions; its records are checked
	// one by one later.
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	return out, nil
}

// lzma1 opens a raw stream: five property bytes, then the data.
func lzma1(r io.Reader) (io.Reader, error) {
	var head [13]byte
	if _, err := io.ReadFull(r, head[:5]); err != nil {
		return nil, err
	}
	for i := 5; i < 13; i++ {
		head[i] = 0xff // size not known
	}
	return lzma.NewReader(io.MultiReader(bytes.NewReader(head[:]), r))
}

// list pairs the file entries with their locations. An entry is a run of
// strings (source, destination and eight more), the Windows versions it is
// for, then the number of its location.
func (s *installer) list(entries, locations []byte) error {
	const versions = 20
	le := binary.LittleEndian
	type found struct {
		name string
		at   uint32
	}
	var all []found
	seen := map[found]bool{}
	last := uint32(0)
	for _, wide := range []bool{true, false} {
		app := []byte("{app}\\")
		if wide {
			app = utf16le("{app}\\")
		}
		for i := 0; ; i++ {
			j := bytes.Index(entries[i:], app)
			if j < 0 {
				break
			}
			i += j
			if i < 4 {
				continue
			}
			name, rest, ok := innoString(entries[i-4:], wide)
			for n := 0; ok && n < 8; n++ {
				_, rest, ok = innoString(rest, wide)
			}
			// A packed file has no source name before its destination, and no
			// external size (after its location and attributes). Shortcuts
			// and other records name {app} too.
			if !ok || i < 8 || le.Uint32(entries[i-8:]) != 0 || len(rest) < versions+16 || le.Uint64(rest[versions+8:]) != 0 {
				continue
			}
			at := le.Uint32(rest[versions:])
			if at >= uint32(len(locations)) || seen[found{name, at}] {
				continue
			}
			seen[found{name, at}] = true
			all = append(all, found{name, at})
			last = max(last, at)
		}
		if len(all) != 0 {
			break
		}
	}
	if len(all) == 0 {
		return errors.New("no game files found")
	}
	// Records have one size: slices, chunk start, three 64-bit sizes, the
	// checksum, times and versions. The checksum's kind follows from it.
	size, sum := 0, 0
	for _, n := range []int{sha1.Size, sha256.Size, md5.Size} {
		for _, flags := range []int{2, 1, 3} {
			record := 36 + n + 16 + flags
			if size == 0 && len(locations)%record == 0 && int(last) < len(locations)/record && s.recordsFit(locations, record) {
				size, sum = record, n
			}
		}
	}
	if size == 0 {
		return errors.New("unknown file records")
	}
	for _, x := range all {
		r := locations[int(x.at)*size:]
		if le.Uint32(r) != 0 || le.Uint32(r[4:]) != 0 {
			return errors.New("the installer's data is in separate .bin files; install the game and choose its folder")
		}
		name := strings.ReplaceAll(strings.TrimPrefix(x.name, "{app}\\"), "\\", "/")
		if !filepath.IsLocal(filepath.FromSlash(name)) || strings.Contains(name, "{") {
			continue
		}
		s.files = append(s.files, innoFile{
			name: name, chunk: int64(le.Uint32(r[8:])), offset: int64(le.Uint64(r[12:])),
			size: int64(le.Uint64(r[20:])), packed: int64(le.Uint64(r[28:])),
			checksum: bytes.Clone(r[36 : 36+sum]),
		})
	}
	return nil
}

// recordsFit tells whether every record of this size points at the start of
// a chunk.
func (s *installer) recordsFit(b []byte, size int) bool {
	var mark [4]byte
	for ; len(b) >= size; b = b[size:] {
		at := int64(binary.LittleEndian.Uint32(b[8:]))
		if _, err := s.f.ReadAt(mark[:], s.data+at); err != nil || string(mark[:]) != "zlb\x1a" {
			return false
		}
	}
	return true
}

func utf16le(s string) []byte {
	var b []byte
	for _, c := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return b
}

func innoString(b []byte, wide bool) (string, []byte, bool) {
	if len(b) < 4 {
		return "", nil, false
	}
	n := binary.LittleEndian.Uint32(b)
	b = b[4:]
	if n > 4096 || int(n) > len(b) || wide && n%2 != 0 {
		return "", nil, false
	}
	text, rest := b[:n], b[n:]
	if !wide {
		return string(text), rest, true
	}
	u := make([]uint16, n/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(text[2*i:])
	}
	return string(utf16.Decode(u)), rest, true
}

// Extract writes the files want accepts below dir, keeping their paths.
func (s *installer) Extract(dir string, want func(name string) bool) error {
	chunks := map[int64][]innoFile{}
	for _, f := range s.files {
		if want(f.name) {
			chunks[f.chunk] = append(chunks[f.chunk], f)
		}
	}
	for _, files := range chunks {
		sort.SliceStable(files, func(i, j int) bool { return files[i].offset < files[j].offset })
		if err := s.extractChunk(dir, files); err != nil {
			return err
		}
	}
	return nil
}

func (s *installer) extractChunk(dir string, files []innoFile) error {
	// 4 bytes of mark; the sizes in the records are checked by the checksum
	packed := io.NewSectionReader(s.f, s.data+files[0].chunk+4, files[0].packed)
	last := files[len(files)-1]
	r, err := unpackChunk(packed, last.offset+last.size)
	if err != nil {
		return err
	}
	at := int64(0)
	for i := 0; i < len(files); i++ {
		f := files[i]
		if f.size < 0 || f.size > innoMaxFile || f.offset < at {
			return fmt.Errorf("%s: damaged installer record", f.name)
		}
		if _, err := io.CopyN(io.Discard, r, f.offset-at); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
		target := filepath.Join(dir, filepath.FromSlash(f.name))
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		if err := writeChecked(target, r, f); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
		at = f.offset + f.size
		// The same data can install under several names.
		for i+1 < len(files) && files[i+1].offset == f.offset {
			i++
			if _, err := os.Stat(target); err != nil || files[i].name == f.name {
				continue
			}
			if err := copyFile(target, filepath.Join(dir, filepath.FromSlash(files[i].name))); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeChecked(target string, r io.Reader, f innoFile) error {
	var h hash.Hash
	switch len(f.checksum) {
	case md5.Size:
		h = md5.New()
	case sha1.Size:
		h = sha1.New()
	default:
		h = sha256.New()
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	buffered := bufio.NewWriterSize(out, readAhead)
	_, err = io.CopyN(io.MultiWriter(buffered, h), r, f.size)
	if e := buffered.Flush(); err == nil {
		err = e
	}
	if e := out.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if !bytes.Equal(h.Sum(nil), f.checksum) {
		// Inno Setup rewrites the calls in 32-bit programs so that they pack
		// better. No game file is such a program: leave them out.
		if ext := strings.ToLower(filepath.Ext(f.name)); ext == ".exe" || ext == ".dll" {
			return os.Remove(target)
		}
		return errors.New("the installer's checksum does not match; it may be damaged")
	}
	return nil
}

// unpackChunk tells the compression from the first bytes: the headers name
// it at a place that moves between versions. No match reaches further back
// than size, the part that is read, so the dictionary need not be larger.
func unpackChunk(r *io.SectionReader, size int64) (io.Reader, error) {
	var head [3]byte
	if _, err := r.ReadAt(head[:], 0); err != nil {
		return nil, err
	}
	switch {
	case head[0] == 0x5d:
		return lzma1(bufio.NewReaderSize(r, readAhead))
	case head[0] == 0x78:
		return zlib.NewReader(bufio.NewReaderSize(r, readAhead))
	case string(head[:]) == "BZh":
		return bzip2.NewReader(bufio.NewReaderSize(r, readAhead)), nil
	case head[0] <= 40:
		// LZMA2: one byte for the dictionary size
		if _, err := r.Seek(1, io.SeekStart); err != nil {
			return nil, err
		}
		bits := int64(2 | head[0]&1)
		return lzma.Reader2Config{DictCap: int(max(lzma.MinDictCap, min(bits<<(head[0]/2+11), size, 256<<20)))}.NewReader2(bufio.NewReaderSize(r, readAhead))
	}
	return nil, errors.New("unknown compression")
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0600)
}
