package crt

import (
	"os"
	"strings"
	"testing"
)

func TestAndroidShaderMatchesShared(t *testing.T) {
	raw, err := os.ReadFile("../../hosts/android/app/src/main/cpp/crt_shader.h")
	if err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(string(raw), "// CRT-GLSL-BEGIN\n")
	body, _, ok2 := strings.Cut(after, "// CRT-GLSL-END")
	if !ok || !ok2 || body != FragmentShader {
		t.Fatal("hosts/android/.../crt_shader.h differs from internal/crt/shader.glsl")
	}
}
