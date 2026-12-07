package settings

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// TextName is a plain key=value copy of the options that a launcher can edit
// (RecompLauncher edits only ini/toml/json files). The binary PINBALL.CFG
// stays the game's own record; when the text file exists it is read after it
// and wins, and every save writes both.
const TextName = "settings.ini"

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
	default:
		return (*byte)(&c.CRT)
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

func hasText(directory string) bool {
	_, e := os.Stat(filepath.Join(directory, TextName))
	return e == nil
}
