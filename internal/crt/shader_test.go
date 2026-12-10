// Package crt only checks the Android copy of the shared CRT shader.
package crt

import (
	"os"
	"strings"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/crt"
)

func TestAndroidShaderMatchesShared(t *testing.T) {
	raw, err := os.ReadFile("../../hosts/android/app/src/main/cpp/crt_shader.h")
	if err != nil {
		t.Fatal(err)
	}
	// Windows checkouts may turn both files into CRLF.
	lf := strings.NewReplacer("\r\n", "\n")
	_, after, ok := strings.Cut(lf.Replace(string(raw)), "// CRT-GLSL-BEGIN\n")
	body, _, ok2 := strings.Cut(after, "// CRT-GLSL-END")
	if !ok || !ok2 || body != lf.Replace(crt.FragmentShader) {
		t.Fatal("hosts/android/.../crt_shader.h differs from trilogy/crt/shader.glsl")
	}
}
