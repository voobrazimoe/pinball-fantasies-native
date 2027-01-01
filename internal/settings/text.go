package settings

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	shared "github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"
)

// TextName is a plain key=value copy of the options that a launcher can edit
// (RecompLauncher edits only ini/toml/json files). The binary PINBALL.CFG
// stays the game's own record. Only under the launcher (Store.Text) the text
// file is read after it and wins, is written back into it at startup, and
// every save writes both.
const TextName = shared.TextName

var textKeys = []struct {
	key    string
	values []string
}{
	{"balls", []string{"3", "5"}},
	{"angle", []string{"high", "low"}},
	{"scrolling", []string{"hard", "medium", "soft", "off"}},
	{"music", []string{"on", "off"}},
	{"resolution", []string{"normal", "high"}},
	{"crt", []string{"off", "lottes", "hyllian", "pi"}},
	{"matrix", []string{"bottom", "top"}},
	{"matrix-table", []string{"top", "bottom"}},
	{"rotate", []string{hostabi.TurnNone.String(), hostabi.TurnRight.String(), hostabi.TurnLeft.String()}},
	{"gamepad-hints", []string{"off", "on"}},
	{"headphones", []string{"off", "on"}},
}

func (c *Config) textField(i int) *byte {
	switch i {
	case 0:
		return &c.Balls
	case 1:
		return &c.Angle
	case 2:
		return (*byte)(&c.ScrollMode)
	case 3:
		return &c.Music
	case 4:
		return &c.Resolution
	case 5:
		return (*byte)(&c.CRT)
	case 6:
		return &c.MatrixTop
	case 7:
		return &c.WholeBottom
	case 8:
		return &c.Turn
	case 9:
		return &c.PadHints
	default:
		return &c.Headphones
	}
}

// Text writes the options as key=value lines, in the menu's order.
func (c Config) Text() []byte {
	var b bytes.Buffer
	b.WriteString("; Pinball Fantasies options. The in-game Options menu (F5) writes this file too.\n")
	for i, k := range textKeys {
		b.WriteString(k.key + "=" + k.values[*c.textField(i)] + "\n")
	}
	return b.Bytes()
}

// ApplyText overlays the keys it knows; unknown keys, bad values, comments
// and section headers are ignored, so a hand-edited file never stops the game.
func (c Config) ApplyText(text []byte) Config {
	s := bufio.NewScanner(bytes.NewReader(text))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.ToLower(strings.Trim(strings.TrimSpace(value), `"`))
		for i, k := range textKeys {
			if k.key != key {
				continue
			}
			for v, name := range k.values {
				if name == value {
					*c.textField(i) = byte(v)
				}
			}
		}
	}
	return c
}

func loadText(directory string, c Config) (Config, error) {
	b, e := os.ReadFile(filepath.Join(directory, TextName))
	if errors.Is(e, os.ErrNotExist) {
		return c, nil
	}
	if e != nil {
		return c, e
	}
	return c.ApplyText(b), nil
}

// fullscreen=on/off lives in settings.ini too, so the launcher can start the
// game fullscreen. It isn't part of PINBALL.CFG: the game keeps it in
// fullscreen.cfg, and under the launcher the two are kept in step (shared
// trilogy settings).
func textFullscreen(text []byte) (fullscreen, ok bool) {
	switch shared.Keys(text)[shared.FullscreenKey] {
	case "on":
		return true, true
	case "off":
		return false, true
	}
	return false, false
}

func fullscreenLine(fullscreen bool) string {
	if fullscreen {
		return shared.FullscreenKey + "=on\n"
	}
	return shared.FullscreenKey + "=off\n"
}

// LoadLauncherFullscreen is LoadFullscreen under the launcher.
func LoadLauncherFullscreen(directory string) (bool, error) {
	return shared.LoadLauncherFullscreen(directory)
}

// SaveLauncherFullscreen writes fullscreen.cfg and the settings.ini key.
func SaveLauncherFullscreen(directory string, fullscreen bool) error {
	return shared.SaveLauncherFullscreen(directory, fullscreen)
}
