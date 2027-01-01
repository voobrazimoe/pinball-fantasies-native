// Package settings separates native configuration from the original DOS record.
package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"pinballfantasies/internal/dosname"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	shared "github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"
)

// ScrollMode extends the three DOS camera modes with native presentation OFF.
type ScrollMode uint8

const (
	ScrollHard ScrollMode = iota
	ScrollMedium
	ScrollSoft
	ScrollOff
)

type CRTMode uint8

const (
	CRTOff CRTMode = iota
	CRTLottesFast
	CRTHyllian
	CRTPiLite
)

var crtNames = [...]string{"OFF    ", "LOTTES ", "HYLLIAN", "PI     "}

// Config contains native settings only. DOS S_MODE belongs to LegacyRecord.
type Config struct {
	Balls, Angle      byte
	ScrollMode        ScrollMode
	Music, Resolution byte
	CRT               CRTMode
	// MatrixTop puts the dot matrix above the scrolling field, as on the
	// Amiga; DOS has it below. The whole-table view keeps its own place, on top
	// unless WholeBottom is set.
	MatrixTop, WholeBottom byte
	// Turn is how the host turns the picture (hostabi.Turn).
	Turn byte
	// PadHints shows the panel with the gamepad's buttons.
	PadHints byte
	// Headphones softens the stereo (trilogy/headphones).
	Headphones byte
}

type LegacyRecord struct{ Balls, Angle, Scrolling, Music, Resolution, Mode byte }

func DecodeLegacy(b []byte) (LegacyRecord, error) {
	if len(b) != 6 {
		return LegacyRecord{}, fmt.Errorf("DOS PINBALL.CFG requires six bytes")
	}
	for i, v := range b {
		max := byte(1)
		if i == 2 {
			max = 2
		}
		if v > max {
			return LegacyRecord{}, fmt.Errorf("invalid DOS field %d: %d", i, v)
		}
	}
	return LegacyRecord{b[0], b[1], b[2], b[3], b[4], b[5]}, nil
}
func (r LegacyRecord) Native() Config {
	return Config{Balls: r.Balls, Angle: r.Angle, ScrollMode: ScrollMode(r.Scrolling), Music: r.Music, Resolution: r.Resolution}
}
func Defaults() Config { return Config{ScrollMode: ScrollMedium} }

// Legacy preserves the accepted high-mode, low-angle, soft-scroll oracles.
func Legacy() Config { return Config{Angle: 1, ScrollMode: ScrollSoft, Resolution: 1} }

// Native v2 stored CRT on/off. Native v3 stores the selected profile, with
// Lottes Fast taking the place of the old ON value. OFF can still be saved as v1.
// v4 adds the matrix place of the scrolling view and v5 that of the whole
// table, v6 the turn, v7 the gamepad hints and v8 the headphones. Each is written only
// when it differs from the default, so older versions keep reading the file.
func (c Config) Bytes() []byte {
	b := []byte{'P', 'F', 'N', 'C', 1, 5, c.Balls, c.Angle, byte(c.ScrollMode), c.Music, c.Resolution}
	if c.CRT != CRTOff {
		b[4], b[5] = 3, 6
		b = append(b, byte(c.CRT))
	}
	if c.MatrixTop != 0 {
		b[4], b[5] = 4, 7
		b = append(b[:11], byte(c.CRT), c.MatrixTop)
	}
	if c.WholeBottom != 0 {
		b[4], b[5] = 5, 8
		b = append(b[:11], byte(c.CRT), c.MatrixTop, c.WholeBottom)
	}
	if c.Turn != 0 {
		b[4], b[5] = 6, 9
		b = append(b[:11], byte(c.CRT), c.MatrixTop, c.WholeBottom, c.Turn)
	}
	if c.PadHints != 0 {
		b[4], b[5] = 7, 10
		b = append(b[:11], byte(c.CRT), c.MatrixTop, c.WholeBottom, c.Turn, c.PadHints)
	}
	if c.Headphones != 0 {
		b[4], b[5] = 8, 11
		b = append(b[:11], byte(c.CRT), c.MatrixTop, c.WholeBottom, c.Turn, c.PadHints, c.Headphones)
	}
	return b
}
func (c Config) Validate() error {
	if c.Balls > 1 || c.Angle > 1 || c.ScrollMode > ScrollOff || c.Music > 1 || c.Resolution > 1 || c.CRT > CRTPiLite || c.MatrixTop > 1 || c.WholeBottom > 1 || c.Turn > byte(hostabi.TurnLeft) || c.PadHints > 1 || c.Headphones > 1 {
		return fmt.Errorf("invalid native settings")
	}
	return nil
}
func Decode(b []byte) (Config, error) {
	if len(b) >= 4 && string(b[:4]) == "PFNC" {
		if len(b) < 6 {
			return Defaults(), fmt.Errorf("truncated native header")
		}
		version := b[4]
		payload := 6
		switch version {
		case 1:
			payload = 5
		case 2, 3:
		case 4:
			payload = 7
		case 5:
			payload = 8
		case 6:
			payload = 9
		case 7:
			payload = 10
		case 8:
			payload = 11
		default:
			return Defaults(), fmt.Errorf("unsupported native config version %d", version)
		}
		if int(b[5]) != payload || len(b) != 6+payload {
			return Defaults(), fmt.Errorf("invalid native payload length")
		}
		c := Config{Balls: b[6], Angle: b[7], ScrollMode: ScrollMode(b[8]), Music: b[9], Resolution: b[10]}
		if version >= 2 {
			if version == 2 && b[11] > 1 {
				return Defaults(), fmt.Errorf("invalid native CRT value %d", b[11])
			}
			c.CRT = CRTMode(b[11])
		}
		if version >= 4 {
			c.MatrixTop = b[12]
		}
		if version >= 5 {
			c.WholeBottom = b[13]
		}
		if version >= 6 {
			c.Turn = b[14]
		}
		if version >= 7 {
			c.PadHints = b[15]
		}
		if version >= 8 {
			c.Headphones = b[16]
		}
		if e := c.Validate(); e != nil {
			return Defaults(), e
		}
		return c, nil
	}
	r, e := DecodeLegacy(b)
	if e != nil {
		return Defaults(), e
	}
	return r.Native(), nil // Both DOS COLOR and MONO import to native COLOR.
}
func (c *Config) CycleCRT() {
	c.CRT = (c.CRT + 1) % CRTMode(len(crtNames))
}

// Cycle changes a row of the options. MATRIX is the place in the chosen view.
func (c *Config) Cycle(row int) {
	if row == 5 {
		c.CycleCRT()
		return
	}
	if row == 2 {
		c.ScrollMode = (c.ScrollMode + 1) % 4
		return
	}
	matrix := &c.MatrixTop
	if c.FullTable() {
		matrix = &c.WholeBottom
	}
	fields := [10]*byte{&c.Balls, &c.Angle, nil, &c.Music, &c.Resolution, nil, matrix, nil, &c.PadHints, &c.Headphones}
	if row < 0 || row >= len(fields) {
		return
	}
	if field := fields[row]; field != nil {
		*field = (*field + 1) % 2
	}
}
func (c Config) Values() [10]string {
	matrix := "BOTTOM"
	if c.matrixAbove() {
		matrix = "TOP   "
	}
	return [10]string{[]string{"3", "5"}[c.Balls], []string{"HIGH  ", "LOW   "}[c.Angle], []string{"HARD  ", "MEDIUM", "SOFT  ", "OFF   "}[c.ScrollMode], []string{"ON ", "OFF"}[c.Music], []string{"NORMAL", "HIGH  "}[c.Resolution], crtNames[c.CRT], matrix, hostabi.Turn(c.Turn).Label(), []string{"OFF", "ON "}[c.PadHints], []string{"OFF", "ON "}[c.Headphones]}
}

// FieldHeight is the source camera viewport, even when native OFF hides it.
func (c Config) FieldHeight() int {
	if c.Resolution == 0 {
		return 207
	}
	return 317
}

// FullTable reports the whole-table view: no camera, all 576 rows.
func (c Config) FullTable() bool { return c.ScrollMode == ScrollOff }
func (c Config) RenderHeight() int {
	if c.ScrollMode == ScrollOff {
		return 576
	}
	return c.FieldHeight()
}
func (c Config) MatrixY() int {
	if c.TableY() != 0 {
		return 0
	}
	return c.RenderHeight()
}

// matrixAbove reports the place of the matrix in the chosen view.
func (c Config) matrixAbove() bool {
	if c.FullTable() {
		return c.WholeBottom == 0
	}
	return c.MatrixTop != 0
}
func (c Config) TableY() int {
	if c.matrixAbove() {
		return 33
	}
	return 0
}

// OFF retains SOFT's internal camera arithmetic; it only changes composition.
func (c Config) ScrollFactor() int16 { return [...]int16{20, 11, 9, 9}[c.ScrollMode] }

// MonoDAC implements pelle_2_bw, on six-bit DAC units.
func MonoDAC(p [768]byte) [768]byte {
	for i := 0; i < len(p); i += 3 {
		v := byte((int(p[i]>>2) + int(p[i+1]>>2) + int(p[i+2]>>2)) / 3)
		v = (v << 2) | (v >> 4)
		p[i], p[i+1], p[i+2] = v, v, v
	}
	return p
}

// MonoRGB implements COLOR_2_BW on already recalculated light RGB triplets.
func MonoRGB(b []byte) []byte {
	b = append([]byte(nil), b...)
	for i := 0; i+2 < len(b); i += 3 {
		v := byte((int(b[i]) + int(b[i+1]) + int(b[i+2])) / 3)
		b[i], b[i+1], b[i+2] = v, v, v
	}
	return b
}

type Store struct {
	Directory, SeedDirectory string
	// Text turns on settings.ini beside PINBALL.CFG, only under RecompLauncher.
	// Without it the store reads and writes PINBALL.CFG alone, as before.
	Text bool
}

func (s Store) Load() (Config, error) {
	b, e := dosname.ReadFile(s.Directory, "PINBALL.CFG")
	if os.IsNotExist(e) && s.SeedDirectory != "" {
		b, e = dosname.ReadFile(s.SeedDirectory, "PINBALL.CFG")
	}
	c := Defaults()
	if e != nil && !os.IsNotExist(e) {
		return Config{}, e
	}
	if e == nil {
		if decoded, de := Decode(b); de == nil {
			c = decoded
		}
	}
	if !s.Text {
		return c, nil
	}
	merged, e := loadText(s.Directory, c)
	if e != nil {
		return merged, e
	}
	// settings.ini (edited by the launcher) wins at startup and is written
	// back into the game's own PINBALL.CFG straight away.
	if merged != c {
		if e := saveFile(s.Directory, "PINBALL.CFG", merged.Bytes()); e != nil {
			return merged, e
		}
	}
	return merged, nil
}
func (s Store) Save(c Config) error {
	if e := c.Validate(); e != nil {
		return e
	}
	if e := saveFile(s.Directory, "PINBALL.CFG", c.Bytes()); e != nil {
		return e
	}
	if s.Text {
		text := c.Text()
		// Keep the launcher's fullscreen key; F5 doesn't own it.
		if old, e := os.ReadFile(filepath.Join(s.Directory, TextName)); e == nil {
			if fullscreen, ok := textFullscreen(old); ok {
				text = append(text, fullscreenLine(fullscreen)...)
			}
		}
		return saveFile(s.Directory, TextName, text)
	}
	return nil
}

func LoadFullscreen(directory string) (bool, error) { return shared.LoadFullscreen(directory) }

func SaveFullscreen(directory string, fullscreen bool) error {
	return shared.SaveFullscreen(directory, fullscreen)
}

func saveFile(directory, name string, b []byte) error { return shared.SaveFile(directory, name, b) }
