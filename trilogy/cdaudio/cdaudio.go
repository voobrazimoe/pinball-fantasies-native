// Package cdaudio plays a game CD's audio tracks from OGG files, as GOG
// ships them (MUSIC\Track02.ogg and on, the CD's data track being track 1).
// A DOS game asks MSCDEX for sectors (1/75 s); the game's core answers it
// with a Disc and mixes the Player's output with its own sound.
package cdaudio

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"github.com/jfreymuth/oggvorbis"
)

// SectorsPerSecond is the CD's rate of audio sectors (frames of 1/75 s).
const SectorsPerSecond = 75

// Track is one audio track of a Disc.
type Track struct {
	Number  int
	Path    string
	Start   int // first sector (HSG, the data track starting at 0)
	Sectors int
}

// Disc is a CD whose track 1 is data and whose audio tracks are OGG files.
type Disc struct {
	DataSectors int
	Tracks      []Track
}

var trackName = regexp.MustCompile(`(?i)^track0*(\d+)\.ogg$`)

// Open finds TrackNN.ogg in dir (any letter case). The data track takes
// dataSectors, then each audio track follows after the usual 2 s gap.
// A folder without tracks gives a Disc with none.
func Open(dir string, dataSectors int) (*Disc, error) {
	d := &Disc{DataSectors: dataSectors}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return d, nil
		}
		return nil, err
	}
	for _, e := range entries {
		m := trackName.FindStringSubmatch(e.Name())
		if m == nil || e.IsDir() {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if n < 2 {
			continue
		}
		d.Tracks = append(d.Tracks, Track{Number: n, Path: filepath.Join(dir, e.Name())})
	}
	sort.Slice(d.Tracks, func(i, j int) bool { return d.Tracks[i].Number < d.Tracks[j].Number })
	pos := dataSectors
	for i := range d.Tracks {
		t := &d.Tracks[i]
		f, err := os.Open(t.Path)
		if err != nil {
			return nil, err
		}
		samples, format, err := oggvorbis.GetLength(f)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", t.Path, err)
		}
		pos += 2 * SectorsPerSecond
		t.Start = pos
		t.Sectors = int(samples * SectorsPerSecond / int64(format.SampleRate))
		pos += t.Sectors
	}
	return d, nil
}

// Last is the highest track number (1 when there are no audio tracks).
func (d *Disc) Last() int {
	if len(d.Tracks) == 0 {
		return 1
	}
	return d.Tracks[len(d.Tracks)-1].Number
}

// LeadOut is the sector after the last track.
func (d *Disc) LeadOut() int {
	if len(d.Tracks) == 0 {
		return d.DataSectors
	}
	t := d.Tracks[len(d.Tracks)-1]
	return t.Start + t.Sectors
}

// Start is track n's first sector; track 1 is the data track at 0.
func (d *Disc) Start(n int) (int, bool) {
	if n == 1 {
		return 0, true
	}
	for _, t := range d.Tracks {
		if t.Number == n {
			return t.Start, true
		}
	}
	return 0, false
}

// Find is the audio track holding sector s.
func (d *Disc) Find(s int) (Track, bool) {
	for _, t := range d.Tracks {
		if s >= t.Start-2*SectorsPerSecond && s < t.Start+t.Sectors {
			return t, true
		}
	}
	return Track{}, false
}

// RedBook packs sector s as MSCDEX's Red Book address: frame, second and
// minute bytes, the 2 s lead-in counted.
func RedBook(s int) uint32 {
	s += 2 * SectorsPerSecond
	return uint32(s%75) | uint32(s/75%60)<<8 | uint32(s/4500)<<16
}

// HSG unpacks a Red Book address.
func HSG(rb uint32) int {
	return int(rb>>16&0xFF)*4500 + int(rb>>8&0xFF)*75 + int(rb&0xFF) - 2*SectorsPerSecond
}

// Player plays sectors of a Disc as 16-bit stereo at a fixed rate.
type Player struct {
	disc  *Disc
	rate  int
	f     *os.File
	r     *oggvorbis.Reader
	src   []float32 // decoded, interleaved by r's channels
	pos   float64   // in source frames, into src
	left  int       // output frames still to play
	buf   []float32
	Track int // the playing track, 0 when stopped
}

// NewPlayer plays d at rate frames per second.
func NewPlayer(d *Disc, rate int) *Player { return &Player{disc: d, rate: rate} }

// Disc is the disc the player plays.
func (p *Player) Disc() *Disc { return p.disc }

// Playing tells whether audio plays.
func (p *Player) Playing() bool { return p.r != nil && p.left > 0 }

// Stop ends the audio.
func (p *Player) Stop() {
	if p.f != nil {
		p.f.Close()
	}
	p.f, p.r, p.src, p.left, p.Track = nil, nil, nil, 0, 0
}

// Play plays count sectors from sector start, within the track that holds
// start (a real drive would go on into the next track; the games ask for
// one track at a time).
func (p *Player) Play(start, count int) error {
	p.Stop()
	t, ok := p.disc.Find(start)
	if !ok || count <= 0 {
		return nil
	}
	from := max(0, start-t.Start)
	count = min(count, t.Sectors-from)
	if count <= 0 {
		return nil
	}
	f, err := os.Open(t.Path)
	if err != nil {
		return err
	}
	r, err := oggvorbis.NewReader(f)
	if err != nil {
		f.Close()
		return err
	}
	if from > 0 {
		if err := r.SetPosition(int64(from) * int64(r.SampleRate()) / SectorsPerSecond); err != nil {
			f.Close()
			return err
		}
	}
	p.f, p.r, p.Track = f, r, t.Number
	p.pos = 0
	p.left = int(int64(count) * int64(p.rate) / SectorsPerSecond)
	return nil
}

// Render gives n stereo frames (little-endian int16 pairs); silence when
// stopped.
func (p *Player) Render(n int) []byte {
	out := make([]byte, n*4)
	if !p.Playing() {
		return out
	}
	ch := p.r.Channels()
	step := float64(p.r.SampleRate()) / float64(p.rate)
	for i := 0; i < n && p.left > 0; i++ {
		k := int(p.pos)
		for (k+1)*ch >= len(p.src) {
			if !p.decode() {
				p.left = 0
				break
			}
			k = int(p.pos)
		}
		if p.left == 0 {
			break
		}
		fr := float32(p.pos - float64(k))
		for c := 0; c < 2; c++ {
			sc := min(c, ch-1)
			a, b := p.src[k*ch+sc], p.src[(k+1)*ch+sc]
			v := (a + (b-a)*fr) * 32767
			v = max(-32768, min(32767, v))
			s := uint16(int16(v))
			out[i*4+c*2], out[i*4+c*2+1] = byte(s), byte(s>>8)
		}
		p.pos += step
		p.left--
	}
	if p.left == 0 {
		p.Stop()
	}
	return out
}

// decode drops the frames already played and appends the next chunk.
func (p *Player) decode() bool {
	ch := p.r.Channels()
	if k := int(p.pos); k > 0 {
		k = min(k, len(p.src)/ch)
		p.src = append(p.src[:0], p.src[k*ch:]...)
		p.pos -= float64(k)
	}
	if p.buf == nil {
		p.buf = make([]float32, 4096*ch)
	}
	for try := 0; try < 8; try++ {
		m, err := p.r.Read(p.buf)
		if m > 0 {
			p.src = append(p.src, p.buf[:m]...)
			return true
		}
		if err != nil {
			return false // io.EOF or a broken file: the track ends
		}
	}
	return false
}
