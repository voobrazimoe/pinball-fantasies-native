package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func sameDirectory(a, b string) bool {
	x, e1 := os.Stat(a)
	y, e2 := os.Stat(b)
	return e1 == nil && e2 == nil && os.SameFile(x, y)
}

func TestPortableRoots(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Portable Game Ж 日本")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	exe, app := filepath.Join(root, "pinballfantasies.exe"), filepath.Join(root, "Game.AppImage")
	for _, p := range []string{exe, app} {
		if err := os.WriteFile(p, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		exe, app string
		linux    bool
	}{
		{exe, "", false}, {exe, "", true}, {"/nonexistent/mount/game", app, true}, {exe, app, false},
	} {
		got, err := portableRoot(tc.exe, tc.app, tc.linux)
		if err != nil || !sameDirectory(got, root) {
			t.Fatalf("root=%q err=%v", got, err)
		}
	}
	if _, err := portableRoot(exe, filepath.Join(root, "missing.AppImage"), true); err == nil {
		t.Fatal("invalid APPIMAGE must not silently use mounted exe")
	}
	link := filepath.Join(t.TempDir(), "linked-game")
	if err := os.Symlink(exe, link); err == nil && runtime.GOOS != "windows" {
		if got, err := portableRoot(link, "", true); err != nil || !sameDirectory(got, root) {
			t.Fatalf("symlink root %q %v", got, err)
		}
	}
}
