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
// stays the game's own record. Only under the launcher (Store.Text) the text
// file is read after it and wins, is written back into it at startup, and
// every save writes both.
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

// fullscreen=on/off lives in settings.ini too, so the launcher can start the
// game fullscreen. It isn't part of PINBALL.CFG: the game keeps it in
// fullscreen.cfg, and under the launcher the two are kept in step.
const textFullscreenKey = "fullscreen"

func textFullscreen(text []byte) (fullscreen, ok bool) {
	s := bufio.NewScanner(bytes.NewReader(text))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		key, value, found := strings.Cut(line, "=")
		if !found || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.ToLower(strings.TrimSpace(key)) != textFullscreenKey {
			continue
		}
		switch strings.ToLower(strings.Trim(strings.TrimSpace(value), `"`)) {
		case "on":
			fullscreen, ok = true, true
		case "off":
			fullscreen, ok = false, true
		}
	}
	return fullscreen, ok
}

func fullscreenLine(fullscreen bool) string {
	if fullscreen {
		return textFullscreenKey + "=on\n"
	}
	return textFullscreenKey + "=off\n"
}

// withFullscreen returns text with its fullscreen line set (or added).
func withFullscreen(text []byte, fullscreen bool) []byte {
	var b bytes.Buffer
	set := false
	s := bufio.NewScanner(bytes.NewReader(text))
	for s.Scan() {
		line := s.Text()
		key, _, found := strings.Cut(strings.TrimSpace(line), "=")
		if found && strings.ToLower(strings.TrimSpace(key)) == textFullscreenKey {
			if !set {
				b.WriteString(fullscreenLine(fullscreen))
				set = true
			}
			continue
		}
		b.WriteString(line + "\n")
	}
	if !set {
		b.WriteString(fullscreenLine(fullscreen))
	}
	return b.Bytes()
}

// LoadLauncherFullscreen is LoadFullscreen under the launcher: the
// fullscreen key of settings.ini wins and is written into fullscreen.cfg.
func LoadLauncherFullscreen(directory string) (bool, error) {
	b, e := os.ReadFile(filepath.Join(directory, TextName))
	if e == nil {
		if fullscreen, ok := textFullscreen(b); ok {
			if current, ce := LoadFullscreen(directory); ce != nil || current != fullscreen {
				if se := SaveFullscreen(directory, fullscreen); se != nil {
					return fullscreen, se
				}
			}
			return fullscreen, nil
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return false, e
	}
	return LoadFullscreen(directory)
}

// SaveLauncherFullscreen writes fullscreen.cfg and the settings.ini key.
func SaveLauncherFullscreen(directory string, fullscreen bool) error {
	if e := SaveFullscreen(directory, fullscreen); e != nil {
		return e
	}
	b, e := os.ReadFile(filepath.Join(directory, TextName))
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return e
	}
	return saveFile(directory, TextName, withFullscreen(b, fullscreen))
}
