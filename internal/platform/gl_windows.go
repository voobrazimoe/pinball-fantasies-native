//go:build windows

package platform

import (
	"fmt"
	"image"
	"os"
	"pinballfantasies/internal/crt"
	"pinballfantasies/internal/diagnostics"
	"pinballfantasies/internal/settings"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// OpenGL presentation for the Win32 host. The unfiltered frame is uploaded as
// a small texture and drawn over the letterboxed viewport, with the CRT
// profile applied by the shared fragment shader. Pacing stays with the host:
// the vblank wait (PF12_VSYNC) runs before drawing exactly as for GDI, and a
// swap interval of 1 only keeps a fullscreen flip from tearing.
// PF12_RENDERER=gdi, or any OpenGL failure, keeps the GDI presenter,
// and the CRT option is hidden.

var opengl32 = syscall.NewLazyDLL("opengl32.dll")

func gl(name string) *syscall.LazyProc { return cachedProc(opengl32, name) }

const (
	glColorBufferBit  = 0x4000
	glTexture2D       = 0x0de1
	glTextureMinFilt  = 0x2801
	glTextureMagFilt  = 0x2800
	glTextureWrapS    = 0x2802
	glTextureWrapT    = 0x2803
	glNearest         = 0x2600
	glClampToEdge     = 0x812f
	glRGBA            = 0x1908
	glUnsignedByte    = 0x1401
	glFloat           = 0x1406
	glTriangleStrip   = 0x0005
	glUnpackAlignment = 0x0cf5
	glUnpackRowLength = 0x0cf2
	glVersion         = 0x1f02
	glRenderer        = 0x1f01
	glFragmentShader  = 0x8b30
	glVertexShader    = 0x8b31
	glCompileStatus   = 0x8b81
	glLinkStatus      = 0x8b82
	glArrayBuffer     = 0x8892
	glTexture0        = 0x84c0
	glBlend           = 0x0be2
	glDepthTest       = 0x0b71
	glDither          = 0x0bd0
)

const vertexShader = `attribute vec2 aPosition;
attribute vec2 aTexCoord;
varying vec2 vTexCoord;
void main() {
    gl_Position = vec4(aPosition, 0.0, 1.0);
    vTexCoord = aTexCoord;
}
`

const plainShader = `#ifdef GL_ES
precision mediump float;
#endif
varying vec2 vTexCoord;
uniform sampler2D uTexture;
void main() {
    gl_FragColor = texture2D(uTexture, vTexCoord);
}
`

// Full-viewport strip: position xy, texture uv with row 0 at the top.
var quad = [16]float32{
	-1, -1, 0, 1,
	1, -1, 1, 1,
	-1, 1, 0, 0,
	1, 1, 1, 0,
}

type glProgram struct {
	id                              uintptr
	texture, source, mode, strength int32
}

type glPresenter struct {
	dc, context uintptr
	procs       map[string]uintptr
	plain, crt  glProgram
	texture     uint32
	textureSize image.Point
	mode        settings.CRTMode
	handedOver  time.Time // when the last frame went to SwapBuffers
}

func (p *glPresenter) proc(name string) uintptr {
	if a, ok := p.procs[name]; ok {
		return a
	}
	a, _, _ := gl("wglGetProcAddress").Call(uintptr(unsafe.Pointer(syscall.StringBytePtr(name))))
	if a <= 3 || a == ^uintptr(0) {
		if gl(name).Find() == nil {
			a = gl(name).Addr()
		} else {
			a = 0
		}
	}
	p.procs[name] = a
	return a
}

func (p *glPresenter) call(name string, args ...uintptr) uintptr {
	if a := p.proc(name); a != 0 {
		r, _, _ := syscall.SyscallN(a, args...)
		return r
	}
	return 0
}

func (p *glPresenter) callGL(name string, args ...uintptr) uintptr {
	r, _, _ := gl(name).Call(args...)
	return r
}

type pixelFormat struct {
	Size, Version                                  uint16
	Flags                                          uint32
	PixelType, ColorBits                           byte
	RedBits, RedShift, GreenBits, GreenShift       byte
	BlueBits, BlueShift, AlphaBits, AlphaShift     byte
	AccumBits, AccumRed, AccumGreen, AccumBlue     byte
	AccumAlpha, DepthBits, StencilBits, AuxBuffers byte
	LayerType, Reserved                            byte
	LayerMask, VisibleMask, DamageMask             uint32
}

// openGL makes a GL 2.0 context on the window. On failure the window stays
// usable for GDI (a pixel format, once set, does not stop GDI blits).
func openGL(hwnd uintptr) (p *glPresenter, err error) {
	if os.Getenv("PF12_RENDERER") == "gdi" {
		return nil, fmt.Errorf("disabled by PF12_RENDERER=gdi")
	}
	if e := opengl32.Load(); e != nil {
		return nil, e
	}
	dc, _, e := up("GetDC").Call(hwnd)
	if dc == 0 {
		return nil, apiError("GetDC", e)
	}
	p = &glPresenter{dc: dc, procs: map[string]uintptr{}}
	defer func() {
		if err != nil {
			p.close(hwnd)
			p = nil
		}
	}()
	pfd := pixelFormat{Version: 1, Flags: 0x4 | 0x20 | 0x1, ColorBits: 32, LayerType: 0}
	pfd.Size = uint16(unsafe.Sizeof(pfd))
	format, _, e := gdi32.NewProc("ChoosePixelFormat").Call(dc, uintptr(unsafe.Pointer(&pfd)))
	if format == 0 {
		return p, apiError("ChoosePixelFormat", e)
	}
	if v, _, e := gdi32.NewProc("SetPixelFormat").Call(dc, format, uintptr(unsafe.Pointer(&pfd))); v == 0 {
		return p, apiError("SetPixelFormat", e)
	}
	context, _, e := gl("wglCreateContext").Call(dc)
	if context == 0 {
		return p, apiError("wglCreateContext", e)
	}
	p.context = context
	if v, _, e := gl("wglMakeCurrent").Call(dc, context); v == 0 {
		return p, apiError("wglMakeCurrent", e)
	}
	version := glString(p.callGL("glGetString", glVersion))
	diagnostics.Printf("PF12 OpenGL %s on %s\n", version, glString(p.callGL("glGetString", glRenderer)))
	for _, name := range []string{"glCreateShader", "glCreateProgram", "glUseProgram", "glVertexAttribPointer", "glUniform1i", "glUniform1fv", "glUniform2fv", "glActiveTexture"} {
		if p.proc(name) == 0 {
			return p, fmt.Errorf("OpenGL %s lacks %s", version, name)
		}
	}
	// One frame per refresh comes from the host's vblank wait; interval 1 only
	// keeps a flip-model fullscreen from tearing.
	p.call("wglSwapIntervalEXT", 1)
	if p.plain, err = p.program(plainShader); err != nil {
		return p, err
	}
	if p.crt, err = p.program(crt.FragmentShader); err != nil {
		// The plain image still works; the CRT option is hidden.
		diagnostics.Printf("PF12 OpenGL CRT shader unavailable: %v\n", err)
		p.crt = glProgram{}
		err = nil
	}
	p.callGL("glGenTextures", 1, uintptr(unsafe.Pointer(&p.texture)))
	p.callGL("glBindTexture", glTexture2D, uintptr(p.texture))
	for _, parameter := range [][2]uintptr{{glTextureMinFilt, glNearest}, {glTextureMagFilt, glNearest}, {glTextureWrapS, glClampToEdge}, {glTextureWrapT, glClampToEdge}} {
		p.callGL("glTexParameteri", glTexture2D, parameter[0], parameter[1])
	}
	p.callGL("glPixelStorei", glUnpackAlignment, 4)
	for _, capability := range []uintptr{glBlend, glDepthTest, glDither} {
		p.callGL("glDisable", capability)
	}
	if e := p.callGL("glGetError"); e != 0 {
		return p, fmt.Errorf("OpenGL setup error %#x", e)
	}
	return p, nil
}

func glString(p uintptr) string {
	if p == 0 {
		return "?"
	}
	var b []byte
	for i := uintptr(0); i < 256; i++ {
		c := *(*byte)(unsafe.Pointer(p + i))
		if c == 0 {
			break
		}
		b = append(b, c)
	}
	return string(b)
}

func (p *glPresenter) shader(kind uintptr, source string) (uintptr, error) {
	id := p.call("glCreateShader", kind)
	if id == 0 {
		return 0, fmt.Errorf("glCreateShader failed")
	}
	text := append([]byte("#version 110\n"+source), 0)
	pointer := uintptr(unsafe.Pointer(&text[0]))
	p.call("glShaderSource", id, 1, uintptr(unsafe.Pointer(&pointer)), 0)
	p.call("glCompileShader", id)
	runtime.KeepAlive(text)
	var ok int32
	p.call("glGetShaderiv", id, glCompileStatus, uintptr(unsafe.Pointer(&ok)))
	if ok == 0 {
		log := make([]byte, 1024)
		var n int32
		p.call("glGetShaderInfoLog", id, uintptr(len(log)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&log[0])))
		p.call("glDeleteShader", id)
		return 0, fmt.Errorf("shader: %s", log[:max(0, min(int(n), len(log)))])
	}
	return id, nil
}

func (p *glPresenter) program(fragment string) (glProgram, error) {
	vertex, err := p.shader(glVertexShader, vertexShader)
	if err != nil {
		return glProgram{}, err
	}
	defer p.call("glDeleteShader", vertex)
	pixel, err := p.shader(glFragmentShader, fragment)
	if err != nil {
		return glProgram{}, err
	}
	defer p.call("glDeleteShader", pixel)
	id := p.call("glCreateProgram")
	p.call("glAttachShader", id, vertex)
	p.call("glAttachShader", id, pixel)
	p.call("glBindAttribLocation", id, 0, uintptr(unsafe.Pointer(syscall.StringBytePtr("aPosition"))))
	p.call("glBindAttribLocation", id, 1, uintptr(unsafe.Pointer(syscall.StringBytePtr("aTexCoord"))))
	p.call("glLinkProgram", id)
	var ok int32
	p.call("glGetProgramiv", id, glLinkStatus, uintptr(unsafe.Pointer(&ok)))
	if ok == 0 {
		p.call("glDeleteProgram", id)
		return glProgram{}, fmt.Errorf("shader program did not link")
	}
	uniform := func(name string) int32 {
		return int32(p.call("glGetUniformLocation", id, uintptr(unsafe.Pointer(syscall.StringBytePtr(name)))))
	}
	return glProgram{id: id, texture: uniform("uTexture"), source: uniform("uSource"), mode: uniform("uMode"), strength: uniform("uStrength")}, nil
}

// gpuCRT reports whether the shader applies the CRT profile.
func (p *glPresenter) gpuCRT() bool { return p != nil && p.crt.id != 0 }

// upload replaces the texture with the unfiltered frame.
func (p *glPresenter) upload(f *image.RGBA) {
	size := f.Rect.Size()
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	p.callGL("glBindTexture", glTexture2D, uintptr(p.texture))
	p.callGL("glPixelStorei", glUnpackRowLength, uintptr(f.Stride/4))
	pixels := uintptr(unsafe.Pointer(&f.Pix[0]))
	if p.textureSize != size {
		p.callGL("glTexImage2D", glTexture2D, 0, glRGBA, uintptr(size.X), uintptr(size.Y), 0, glRGBA, glUnsignedByte, pixels)
		p.textureSize = size
	} else {
		p.callGL("glTexSubImage2D", glTexture2D, 0, 0, 0, uintptr(size.X), uintptr(size.Y), glRGBA, glUnsignedByte, pixels)
	}
	runtime.KeepAlive(f.Pix)
	p.callGL("glPixelStorei", glUnpackRowLength, 0)
}

// draw letterboxes the texture into the client area and swaps.
func (p *glPresenter) draw(client, logical image.Point) error {
	if client.X <= 0 || client.Y <= 0 || p.textureSize.X <= 0 {
		return nil
	}
	p.callGL("glViewport", 0, 0, uintptr(client.X), uintptr(client.Y))
	p.callGL("glClearColor", 0, 0, 0, 0)
	p.callGL("glClear", glColorBufferBit)
	dst := aspectRect(client, logical)
	p.callGL("glViewport", uintptr(dst.Min.X), uintptr(client.Y-dst.Max.Y), uintptr(dst.Dx()), uintptr(dst.Dy()))
	program := p.plain
	if p.mode != settings.CRTOff && p.crt.id != 0 {
		program = p.crt
	}
	p.call("glUseProgram", program.id)
	p.call("glActiveTexture", glTexture0)
	p.callGL("glBindTexture", glTexture2D, uintptr(p.texture))
	p.call("glUniform1i", uintptr(program.texture), 0)
	if program.id == p.crt.id {
		source := [2]float32{float32(p.textureSize.X), float32(p.textureSize.Y)}
		strength := float32(crt.ScanlineStrength(p.textureSize.Y, dst.Dy()))
		p.call("glUniform2fv", uintptr(program.source), 1, uintptr(unsafe.Pointer(&source[0])))
		p.call("glUniform1i", uintptr(program.mode), uintptr(p.mode))
		p.call("glUniform1fv", uintptr(program.strength), 1, uintptr(unsafe.Pointer(&strength)))
	}
	p.call("glBindBuffer", glArrayBuffer, 0)
	p.call("glEnableVertexAttribArray", 0)
	p.call("glEnableVertexAttribArray", 1)
	p.call("glVertexAttribPointer", 0, 2, glFloat, 0, 16, uintptr(unsafe.Pointer(&quad[0])))
	p.call("glVertexAttribPointer", 1, 2, glFloat, 0, 16, uintptr(unsafe.Pointer(&quad[2])))
	p.callGL("glDrawArrays", glTriangleStrip, 0, 4)
	// A swap may wait for the flip; the frame's work ends where it starts.
	p.handedOver = time.Now()
	if v, _, e := gdi32.NewProc("SwapBuffers").Call(p.dc); v == 0 {
		return apiError("SwapBuffers", e)
	}
	if e := p.callGL("glGetError"); e != 0 {
		return fmt.Errorf("OpenGL draw error %#x", e)
	}
	return nil
}

func (p *glPresenter) close(hwnd uintptr) {
	if p == nil {
		return
	}
	if p.context != 0 {
		gl("wglMakeCurrent").Call(0, 0)
		gl("wglDeleteContext").Call(p.context)
		p.context = 0
	}
	if p.dc != 0 {
		up("ReleaseDC").Call(hwnd, p.dc)
		p.dc = 0
	}
}
