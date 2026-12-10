// Package settings holds what the trilogy games keep beside their own
// option records: the fullscreen preference (fullscreen.cfg) and, under
// RecompLauncher, settings.ini, a plain key=value copy of the options that
// the launcher edits. Each game maps its own options onto the keys.
package settings

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TextName is the launcher-editable key=value file.
const TextName = "settings.ini"

const fullscreenName = "fullscreen.cfg"

// SaveFile writes name in directory atomically (temporary file, rename).
func SaveFile(directory, name string, b []byte) error {
	if e := os.MkdirAll(directory, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(directory, ".options-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), filepath.Join(directory, name))
}

// Keys reads key=value lines: keys and values lower case, quotes and
// spaces trimmed; comments, section headers and other lines are skipped,
// so a hand-edited file never stops the game.
func Keys(text []byte) map[string]string {
	m := map[string]string{}
	s := bufio.NewScanner(bytes.NewReader(text))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		m[strings.ToLower(strings.TrimSpace(key))] = strings.ToLower(strings.Trim(strings.TrimSpace(value), `"`))
	}
	return m
}

// ReadText reads settings.ini in directory; a missing file is no keys.
func ReadText(directory string) (map[string]string, error) {
	b, e := os.ReadFile(filepath.Join(directory, TextName))
	if errors.Is(e, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if e != nil {
		return nil, e
	}
	return Keys(b), nil
}

// WithKey returns text with key's line set to value (or added).
func WithKey(text []byte, key, value string) []byte {
	var b bytes.Buffer
	set := false
	s := bufio.NewScanner(bytes.NewReader(text))
	for s.Scan() {
		line := s.Text()
		k, _, found := strings.Cut(strings.TrimSpace(line), "=")
		if found && strings.ToLower(strings.TrimSpace(k)) == key {
			if !set {
				b.WriteString(key + "=" + value + "\n")
				set = true
			}
			continue
		}
		b.WriteString(line + "\n")
	}
	if !set {
		b.WriteString(key + "=" + value + "\n")
	}
	return b.Bytes()
}

// SetText sets keys in settings.ini, keeping its other lines.
func SetText(directory string, keys ...[2]string) error {
	b, e := os.ReadFile(filepath.Join(directory, TextName))
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return e
	}
	for _, kv := range keys {
		b = WithKey(b, kv[0], kv[1])
	}
	return SaveFile(directory, TextName, b)
}

// FullscreenKey is fullscreen=on/off in settings.ini.
const FullscreenKey = "fullscreen"

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

// LoadFullscreen reads fullscreen.cfg ("1" or "0"); missing is windowed.
func LoadFullscreen(directory string) (bool, error) {
	b, err := os.ReadFile(filepath.Join(directory, fullscreenName))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	switch string(b) {
	case "1\n":
		return true, nil
	case "0\n":
		return false, nil
	default:
		return false, fmt.Errorf("invalid fullscreen preference in %s", fullscreenName)
	}
}

// SaveFullscreen writes fullscreen.cfg.
func SaveFullscreen(directory string, fullscreen bool) error {
	value := "0\n"
	if fullscreen {
		value = "1\n"
	}
	return SaveFile(directory, fullscreenName, []byte(value))
}

// LoadLauncherFullscreen is LoadFullscreen under the launcher: the
// fullscreen key of settings.ini wins and is written into fullscreen.cfg.
func LoadLauncherFullscreen(directory string) (bool, error) {
	keys, e := ReadText(directory)
	if e != nil {
		return false, e
	}
	switch keys[FullscreenKey] {
	case "on", "off":
		fullscreen := keys[FullscreenKey] == "on"
		if current, ce := LoadFullscreen(directory); ce != nil || current != fullscreen {
			if se := SaveFullscreen(directory, fullscreen); se != nil {
				return fullscreen, se
			}
		}
		return fullscreen, nil
	}
	return LoadFullscreen(directory)
}

// SaveLauncherFullscreen writes fullscreen.cfg and the settings.ini key.
func SaveLauncherFullscreen(directory string, fullscreen bool) error {
	if e := SaveFullscreen(directory, fullscreen); e != nil {
		return e
	}
	return SetText(directory, [2]string{FullscreenKey, onOff(fullscreen)})
}
