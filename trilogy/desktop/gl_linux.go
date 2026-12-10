//go:build linux

package desktop

/*
#cgo CFLAGS: -I${SRCDIR}/../../.tools/sdl2/usr/include/SDL2 -I${SRCDIR}/../../.tools/sdl2/usr/include/x86_64-linux-gnu
#cgo LDFLAGS: -l:libSDL2-2.0.so.0
#include <SDL.h>
#include <stddef.h>
#include <stdio.h>

// OpenGL 2.0 entry points, loaded through SDL so nothing links libGL.
typedef unsigned int GLenum, GLuint, GLbitfield;
typedef int GLint, GLsizei;
typedef unsigned char GLboolean;
typedef float GLfloat;
typedef char GLchar;
#define PF_GL_FUNCS(X) \
 X(void, glViewport, (GLint, GLint, GLsizei, GLsizei)) \
 X(void, glClearColor, (GLfloat, GLfloat, GLfloat, GLfloat)) \
 X(void, glClear, (GLbitfield)) \
 X(void, glGenTextures, (GLsizei, GLuint*)) \
 X(void, glDeleteTextures, (GLsizei, const GLuint*)) \
 X(void, glBindTexture, (GLenum, GLuint)) \
 X(void, glTexParameteri, (GLenum, GLenum, GLint)) \
 X(void, glPixelStorei, (GLenum, GLint)) \
 X(void, glTexImage2D, (GLenum, GLint, GLint, GLsizei, GLsizei, GLint, GLenum, GLenum, const void*)) \
 X(void, glTexSubImage2D, (GLenum, GLint, GLint, GLint, GLsizei, GLsizei, GLenum, GLenum, const void*)) \
 X(void, glDrawArrays, (GLenum, GLint, GLsizei)) \
 X(void, glDisable, (GLenum)) \
 X(GLenum, glGetError, (void)) \
 X(void, glFinish, (void)) \
 X(const unsigned char*, glGetString, (GLenum)) \
 X(GLuint, glCreateShader, (GLenum)) \
 X(void, glShaderSource, (GLuint, GLsizei, const GLchar* const*, const GLint*)) \
 X(void, glCompileShader, (GLuint)) \
 X(void, glGetShaderiv, (GLuint, GLenum, GLint*)) \
 X(void, glGetShaderInfoLog, (GLuint, GLsizei, GLsizei*, GLchar*)) \
 X(void, glDeleteShader, (GLuint)) \
 X(GLuint, glCreateProgram, (void)) \
 X(void, glAttachShader, (GLuint, GLuint)) \
 X(void, glBindAttribLocation, (GLuint, GLuint, const GLchar*)) \
 X(void, glLinkProgram, (GLuint)) \
 X(void, glGetProgramiv, (GLuint, GLenum, GLint*)) \
 X(void, glDeleteProgram, (GLuint)) \
 X(void, glUseProgram, (GLuint)) \
 X(GLint, glGetUniformLocation, (GLuint, const GLchar*)) \
 X(void, glUniform1i, (GLint, GLint)) \
 X(void, glUniform1f, (GLint, GLfloat)) \
 X(void, glUniform2f, (GLint, GLfloat, GLfloat)) \
 X(void, glActiveTexture, (GLenum)) \
 X(void, glBindBuffer, (GLenum, GLuint)) \
 X(void, glEnableVertexAttribArray, (GLuint)) \
 X(void, glVertexAttribPointer, (GLuint, GLint, GLenum, GLboolean, GLsizei, const void*))
#define PF_GL_DECLARE(ret, name, args) static ret (*pf_##name) args;
PF_GL_FUNCS(PF_GL_DECLARE)

typedef struct { GLuint id; GLint texture, source, mode, strength; } pf_gl_program;
static SDL_GLContext pf_gl_context;
static pf_gl_program pf_gl_plain, pf_gl_crt;
static GLuint pf_gl_texture;
static int pf_gl_tw, pf_gl_th;
static char pf_gl_message[512];
static const GLfloat pf_gl_quad[16] = {-1,-1,0,1, 1,-1,1,1, -1,1,0,0, 1,1,1,0};
static const char *pf_gl_vertex =
 "#version 110\n"
 "attribute vec2 aPosition;\nattribute vec2 aTexCoord;\nvarying vec2 vTexCoord;\n"
 "void main() { gl_Position = vec4(aPosition, 0.0, 1.0); vTexCoord = aTexCoord; }\n";
static const char *pf_gl_plain_fragment =
 "varying vec2 vTexCoord;\nuniform sampler2D uTexture;\n"
 "void main() { gl_FragColor = texture2D(uTexture, vTexCoord); }\n";

static GLuint pf_gl_shader(GLenum kind, const char *a, const char *b) {
 const GLchar *text[2] = {a, b};
 GLint ok = 0;
 GLuint id = pf_glCreateShader(kind);
 if (!id) return 0;
 pf_glShaderSource(id, b ? 2 : 1, text, NULL);
 pf_glCompileShader(id);
 pf_glGetShaderiv(id, 0x8b81, &ok);
 if (!ok) {
  pf_glGetShaderInfoLog(id, sizeof pf_gl_message, NULL, pf_gl_message);
  pf_glDeleteShader(id);
  return 0;
 }
 return id;
}
static pf_gl_program pf_gl_link(const char *fragment_head, const char *fragment) {
 pf_gl_program p = {0, -1, -1, -1, -1};
 GLint ok = 0;
 GLuint v = pf_gl_shader(0x8b31, pf_gl_vertex, NULL);
 GLuint f = v ? pf_gl_shader(0x8b30, fragment_head, fragment) : 0;
 if (!f) { if (v) pf_glDeleteShader(v); return p; }
 p.id = pf_glCreateProgram();
 pf_glAttachShader(p.id, v);
 pf_glAttachShader(p.id, f);
 pf_glBindAttribLocation(p.id, 0, "aPosition");
 pf_glBindAttribLocation(p.id, 1, "aTexCoord");
 pf_glLinkProgram(p.id);
 pf_glDeleteShader(v);
 pf_glDeleteShader(f);
 pf_glGetProgramiv(p.id, 0x8b82, &ok);
 if (!ok) {
  snprintf(pf_gl_message, sizeof pf_gl_message, "shader program did not link");
  pf_glDeleteProgram(p.id);
  p.id = 0;
  return p;
 }
 p.texture = pf_glGetUniformLocation(p.id, "uTexture");
 p.source = pf_glGetUniformLocation(p.id, "uSource");
 p.mode = pf_glGetUniformLocation(p.id, "uMode");
 p.strength = pf_glGetUniformLocation(p.id, "uStrength");
 return p;
}

// 0: OpenGL with CRT shader, 1: OpenGL without CRT shader, -1: no OpenGL.
static int pf_gl_open(SDL_Window *window, const char *crt_fragment) {
 pf_gl_message[0] = 0;
 SDL_GL_SetAttribute(SDL_GL_CONTEXT_MAJOR_VERSION, 2);
 SDL_GL_SetAttribute(SDL_GL_CONTEXT_MINOR_VERSION, 0);
 SDL_GL_SetAttribute(SDL_GL_DOUBLEBUFFER, 1);
 pf_gl_context = SDL_GL_CreateContext(window);
 if (!pf_gl_context) { snprintf(pf_gl_message, sizeof pf_gl_message, "%s", SDL_GetError()); return -1; }
#define PF_GL_LOAD(ret, name, args) \
 pf_##name = (ret (*) args)SDL_GL_GetProcAddress(#name); \
 if (!pf_##name) { snprintf(pf_gl_message, sizeof pf_gl_message, "missing %s", #name); goto fail; }
 PF_GL_FUNCS(PF_GL_LOAD)
 // RenderPresent used to wait for vsync; the swap does now.
 if (SDL_GL_SetSwapInterval(1) != 0) SDL_Log("PF6 OpenGL swap interval: %s", SDL_GetError());
 pf_gl_plain = pf_gl_link("#version 110\n", pf_gl_plain_fragment);
 if (!pf_gl_plain.id) goto fail;
 pf_gl_crt = pf_gl_link("#version 110\n", crt_fragment);
 pf_glGenTextures(1, &pf_gl_texture);
 pf_glBindTexture(0x0de1, pf_gl_texture);
 pf_glTexParameteri(0x0de1, 0x2801, 0x2600);
 pf_glTexParameteri(0x0de1, 0x2800, 0x2600);
 pf_glTexParameteri(0x0de1, 0x2802, 0x812f);
 pf_glTexParameteri(0x0de1, 0x2803, 0x812f);
 pf_glDisable(0x0be2); pf_glDisable(0x0b71); pf_glDisable(0x0bd0);
 pf_gl_tw = pf_gl_th = 0;
 if (pf_glGetError() != 0) { snprintf(pf_gl_message, sizeof pf_gl_message, "setup error"); goto fail; }
 return pf_gl_crt.id ? 0 : 1;
fail:
 SDL_GL_DeleteContext(pf_gl_context);
 pf_gl_context = NULL;
 return -1;
}
static void pf_gl_close(void) {
 if (!pf_gl_context) return;
 if (pf_gl_texture) pf_glDeleteTextures(1, &pf_gl_texture);
 if (pf_gl_plain.id) pf_glDeleteProgram(pf_gl_plain.id);
 if (pf_gl_crt.id) pf_glDeleteProgram(pf_gl_crt.id);
 SDL_GL_DeleteContext(pf_gl_context);
 pf_gl_context = NULL;
 pf_gl_texture = 0;
 pf_gl_plain.id = pf_gl_crt.id = 0;
}
static void pf_gl_upload(const void *pixels, int w, int h, int stride) {
 pf_glBindTexture(0x0de1, pf_gl_texture);
 pf_glPixelStorei(0x0cf5, 4);
 pf_glPixelStorei(0x0cf2, stride / 4);
 if (w != pf_gl_tw || h != pf_gl_th) {
  pf_glTexImage2D(0x0de1, 0, 0x1908, w, h, 0, 0x1908, 0x1401, pixels);
  pf_gl_tw = w; pf_gl_th = h;
 } else {
  pf_glTexSubImage2D(0x0de1, 0, 0, 0, w, h, 0x1908, 0x1401, pixels);
 }
 pf_glPixelStorei(0x0cf2, 0);
}
static int pf_gl_draw(SDL_Window *window, int cw, int ch, int x, int y, int w, int h, int mode, float strength) {
 pf_gl_program p = mode && pf_gl_crt.id ? pf_gl_crt : pf_gl_plain;
 pf_glViewport(0, 0, cw, ch);
 pf_glClearColor(0, 0, 0, 1);
 pf_glClear(0x4000);
 pf_glViewport(x, ch - y - h, w, h);
 pf_glUseProgram(p.id);
 pf_glActiveTexture(0x84c0);
 pf_glBindTexture(0x0de1, pf_gl_texture);
 pf_glUniform1i(p.texture, 0);
 if (p.id == pf_gl_crt.id) {
  pf_glUniform2f(p.source, (GLfloat)pf_gl_tw, (GLfloat)pf_gl_th);
  pf_glUniform1i(p.mode, mode);
  pf_glUniform1f(p.strength, strength);
 }
 pf_glBindBuffer(0x8892, 0);
 pf_glEnableVertexAttribArray(0);
 pf_glEnableVertexAttribArray(1);
 pf_glVertexAttribPointer(0, 2, 0x1406, 0, 16, pf_gl_quad);
 pf_glVertexAttribPointer(1, 2, 0x1406, 0, 16, pf_gl_quad + 2);
 pf_glDrawArrays(0x0005, 0, 4);
 return (int)pf_glGetError();
}
// Swap, then finish: the return marks when the frame was taken, at a vertical
// blank when the swap is a vsynced flip. The late latch uses that phase.
static void pf_gl_swap(SDL_Window *window) {
 SDL_GL_SwapWindow(window);
 pf_glFinish();
}
static const char *pf_gl_error(void) { return pf_gl_message; }
*/
import "C"
import (
	"fmt"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/crt"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/diagnostics"
	"image"
	"os"
	"runtime"
	"time"
	"unsafe"
)

// OpenGL presentation for the SDL host: the unfiltered frame is a small
// texture and the shared fragment shader applies the CRT profile on the GPU.
// The swap waits for vsync as SDL_RenderPresent did. PF6_RENDERER=sdl, or any
// OpenGL failure, keeps the SDL renderer, and the CRT option is hidden.
type glState struct {
	crt  bool // the CRT program compiled
	mode CRT
	// Late latch: the swap's return is the blank's phase when the swap waited
	// for one at the display's refresh period; otherwise the loop keeps the
	// swap as its only wait.
	latch   latchPlanner
	refresh time.Duration // the display mode's refresh period
	phase   time.Time     // last swap that returned at a blank
}

var crtFragment = C.CString(crt.FragmentShader)

// openGL is called on a window created with SDL_WINDOW_OPENGL.
func openGL(window *C.SDL_Window) (*glState, error) {
	if os.Getenv("PF6_RENDERER") == "sdl" {
		return nil, fmt.Errorf("disabled by PF6_RENDERER=sdl")
	}
	switch C.pf_gl_open(window, crtFragment) {
	case 0:
		return newGLState(window, true), nil
	case 1:
		diagnostics.Printf("PF6 OpenGL CRT shader unavailable: %s\n", C.GoString(C.pf_gl_error()))
		return newGLState(window, false), nil
	}
	return nil, fmt.Errorf("%s", C.GoString(C.pf_gl_error()))
}

func newGLState(window *C.SDL_Window, crt bool) *glState {
	g := &glState{crt: crt, latch: newLatchPlanner()}
	var mode C.SDL_DisplayMode
	if C.SDL_GetCurrentDisplayMode(C.SDL_GetWindowDisplayIndex(window), &mode) == 0 && mode.refresh_rate > 0 {
		g.refresh = time.Second / time.Duration(mode.refresh_rate)
	}
	diagnostics.Printf("PF6 latch=%t refresh=%.2fms guard=%s\n", !g.latch.off, ms(g.refresh), g.latch.guard)
	return g
}

func (g *glState) close() {
	if g != nil {
		C.pf_gl_close()
	}
}

func (h *hostWindow) glDrawableSize() image.Point {
	var w, height C.int
	C.SDL_GL_GetDrawableSize(h.window, &w, &height)
	return image.Pt(int(w), int(height))
}

func (h *hostWindow) presentGL(frame *image.RGBA, sourceSize image.Point) error {
	if h.size != sourceSize {
		h.size = sourceSize
		diagnostics.Printf("PF11.2 presentation %dx%d window ID=%d fullscreen=%t\n", h.size.X, h.size.Y, uint32(C.SDL_GetWindowID(h.window)), h.presentation.IsFullscreen())
	}
	size := frame.Rect.Size()
	if size.X <= 0 || size.Y <= 0 {
		return nil
	}
	C.pf_gl_upload(unsafe.Pointer(&frame.Pix[0]), C.int(size.X), C.int(size.Y), C.int(frame.Stride))
	runtime.KeepAlive(frame)
	client := h.glDrawableSize()
	dst := aspectRect(client, logicalSize(sourceSize))
	mode := 0
	if h.gl.crt {
		mode = int(h.gl.mode)
	}
	strength := crt.ScanlineStrength(size.Y, dst.Dy())
	if e := C.pf_gl_draw(h.window, C.int(client.X), C.int(client.Y), C.int(dst.Min.X), C.int(dst.Min.Y), C.int(dst.Dx()), C.int(dst.Dy()), C.int(mode), C.float(strength)); e != 0 {
		return fmt.Errorf("OpenGL draw error %#x", int(e))
	}
	g := h.gl
	start := time.Now()
	if !g.latch.woke.IsZero() {
		g.latch.done(start.Sub(g.latch.woke))
		g.latch.woke = time.Time{}
	}
	C.pf_gl_swap(h.window)
	end := time.Now()
	if end.Sub(start) >= time.Millisecond {
		g.latch.vblank(end)
		g.phase = end
	}
	return nil
}

// glLatched reports whether the swap phase is known and matches the display.
func (g *glState) glLatched() bool {
	if g.latch.off || g.refresh == 0 || g.latch.period == 0 || time.Since(g.phase) > 100*time.Millisecond {
		return false
	}
	d := g.latch.period - g.refresh
	return d > -g.refresh/20 && d < g.refresh/20
}

// waitLatch sleeps until just before the next blank: see latchPlanner.
func (h *hostWindow) waitLatch() bool {
	g := h.gl
	if g == nil || !g.glLatched() {
		return false
	}
	p := g.latch.period
	next := g.phase.Add(p)
	for time.Until(next) < g.latch.lead() {
		next = next.Add(p)
	}
	sleepUntil(next.Add(-g.latch.lead()))
	g.latch.woke = time.Now()
	if g.latch.count%600 == 1 {
		diagnostics.Printf("PF6 latch period=%.2fms work=%.2fms lead=%.2fms\n", ms(g.latch.period), ms(g.latch.work), ms(g.latch.lead()))
	}
	return true
}
