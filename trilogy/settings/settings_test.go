package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLauncherFullscreenKeepsOtherKeys(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, TextName), []byte("; comment\nballs=5\nFullscreen = \"ON\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if on, err := LoadLauncherFullscreen(dir); err != nil || !on {
		t.Fatalf("launcher fullscreen %v %v", on, err)
	}
	if on, _ := LoadFullscreen(dir); !on {
		t.Fatal("settings.ini not copied into fullscreen.cfg")
	}
	if err := SaveLauncherFullscreen(dir, false); err != nil {
		t.Fatal(err)
	}
	keys, _ := ReadText(dir)
	if keys["balls"] != "5" || keys["fullscreen"] != "off" {
		t.Fatalf("keys %v", keys)
	}
}
