//go:build linux

package desktop

/*
#cgo CFLAGS: -I${SRCDIR}/../../.tools/sdl2/usr/include/SDL2 -I${SRCDIR}/../../.tools/sdl2/usr/include/x86_64-linux-gnu
#cgo LDFLAGS: -l:libSDL2-2.0.so.0
#include <SDL.h>
static int pf6_controller_init(void) {
 SDL_SetHint(SDL_HINT_JOYSTICK_ALLOW_BACKGROUND_EVENTS,"1");
 return SDL_InitSubSystem(SDL_INIT_GAMECONTROLLER);
}
static int pf6_controller_family(SDL_GameController *controller) {
 if(!controller) return 0;
 switch(SDL_GameControllerGetType(controller)) {
 case SDL_CONTROLLER_TYPE_XBOX360:case SDL_CONTROLLER_TYPE_XBOXONE:return 1;
 case SDL_CONTROLLER_TYPE_PS3:case SDL_CONTROLLER_TYPE_PS4:return 2;
#if SDL_VERSION_ATLEAST(2,0,14)
 case SDL_CONTROLLER_TYPE_PS5:return 2;
#endif
 case SDL_CONTROLLER_TYPE_NINTENDO_SWITCH_PRO:return 3;
 default:return 0;
 }
}
static int pf6_key(SDL_Scancode k) {
 switch(k) {
 case SDL_SCANCODE_ESCAPE:return 1;case SDL_SCANCODE_RETURN:return 28;case SDL_SCANCODE_SPACE:return 57;
 case SDL_SCANCODE_F1:return 59;case SDL_SCANCODE_F2:return 60;case SDL_SCANCODE_F3:return 61;case SDL_SCANCODE_F4:return 62;
 case SDL_SCANCODE_F5:return 63;case SDL_SCANCODE_F6:return 64;case SDL_SCANCODE_F7:return 65;case SDL_SCANCODE_F8:return 66;case SDL_SCANCODE_F9:return 67;case SDL_SCANCODE_F10:return 68;case SDL_SCANCODE_UP:return 72;case SDL_SCANCODE_DOWN:return 80;case SDL_SCANCODE_LEFT:return 75;case SDL_SCANCODE_RIGHT:return 77;
 case SDL_SCANCODE_KP_MULTIPLY:return 55;case SDL_SCANCODE_TAB:return 15;
 case SDL_SCANCODE_CAPSLOCK:return 0x3A;case SDL_SCANCODE_LSHIFT:return 0x2A;case SDL_SCANCODE_RSHIFT:return 0x36;case SDL_SCANCODE_LCTRL:case SDL_SCANCODE_RCTRL:return 0x1D;
 }
 const char *letters="qwertyuiopasdfghjklzxcvbnm";
 const int scans[]={16,17,18,19,20,21,22,23,24,25,30,31,32,33,34,35,36,37,38,44,45,46,47,48,49,50};
 for(int i=0;i<26;i++) if(k==SDL_SCANCODE_A+letters[i]-'a') return scans[i];
 // Other make codes must resume pause and answer quit prompts too.
 return 127;
}
static int pf6_controller(SDL_GameController **controller, int *buttons) {
 if (*controller) return 0;
 for (int i=0;i<SDL_NumJoysticks();i++) {
  if (!SDL_IsGameController(i)) continue;
  *controller=SDL_GameControllerOpen(i);
  if (!*controller) continue;
  *buttons=0;
  for(int b=0;b<15;b++) if(SDL_GameControllerGetButton(*controller,(SDL_GameControllerButton)b)) *buttons |= 1<<b;
  if(SDL_GameControllerGetAxis(*controller,SDL_CONTROLLER_AXIS_TRIGGERLEFT)>12000) *buttons |= 1<<15;
  if(SDL_GameControllerGetAxis(*controller,SDL_CONTROLLER_AXIS_TRIGGERRIGHT)>12000) *buttons |= 1<<16;
  return 12;
 }
 return 0;
}
static int pf6_event(SDL_GameController **controller, int *key, int *alt, int *repeat, int *mouseY) {
 if (pf6_controller(controller,key)) return 12;
 SDL_Event e;
 while(SDL_PollEvent(&e)) {
  if(e.type==SDL_CONTROLLERDEVICEADDED) {if(pf6_controller(controller,key)) return 12;continue;}
  if(*controller) {
   SDL_JoystickID id=SDL_JoystickInstanceID(SDL_GameControllerGetJoystick(*controller));
   if((e.type==SDL_CONTROLLERDEVICEREMOVED || e.type==SDL_CONTROLLERDEVICEREMAPPED) && e.cdevice.which==id) {
    SDL_GameControllerClose(*controller);*controller=NULL;return 11;
   }
   if((e.type==SDL_CONTROLLERBUTTONDOWN || e.type==SDL_CONTROLLERBUTTONUP) && e.cbutton.which==id) {
    *key=e.cbutton.button;*mouseY=e.cbutton.state==SDL_PRESSED;return 9;
   }
   if(e.type==SDL_CONTROLLERAXISMOTION && e.caxis.which==id) {
    *key=e.caxis.axis;*mouseY=e.caxis.value;return 10;
   }
  }
  if(e.type==SDL_MOUSEMOTION) { *key=e.motion.xrel; *mouseY=e.motion.yrel; return 6; }
  if(e.type==SDL_MOUSEBUTTONDOWN && e.button.button==SDL_BUTTON_LEFT) return 7;
  if(e.type==SDL_WINDOWEVENT && e.window.event==SDL_WINDOWEVENT_FOCUS_GAINED) return 8;
  if(e.type==SDL_QUIT) return 1;
  if(e.type==SDL_WINDOWEVENT && e.window.event==SDL_WINDOWEVENT_FOCUS_LOST) return 5;
  if(e.type==SDL_KEYDOWN) {*key=pf6_key(e.key.keysym.scancode);*alt=(e.key.keysym.mod & KMOD_ALT)!=0;*repeat=e.key.repeat;return 2;}
  if(e.type==SDL_KEYUP && e.key.keysym.scancode==SDL_SCANCODE_RETURN) return 4;
  if(e.type==SDL_KEYUP && e.key.keysym.scancode==SDL_SCANCODE_DOWN) return 3;
 }
 return 0;
}
static int pf6_held(void) {const Uint8 *k=SDL_GetKeyboardState(NULL);return ((k[SDL_SCANCODE_LSHIFT]||k[SDL_SCANCODE_LCTRL]||k[SDL_SCANCODE_LALT])?1:0)|((k[SDL_SCANCODE_RSHIFT]||k[SDL_SCANCODE_RCTRL]||k[SDL_SCANCODE_RALT])?2:0)|(k[SDL_SCANCODE_DOWN]?4:0)|(k[SDL_SCANCODE_SPACE]?8:0);}

*/
import "C"
import (
	"fmt"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/diagnostics"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"image"
	"runtime"
	"unsafe"
)

type hostWindow struct {
	window             *C.SDL_Window
	renderer           *C.SDL_Renderer
	texture            *C.SDL_Texture
	gl                 *glState // nil: SDL renderer
	size               image.Point
	textureSize        image.Point
	presentation       WindowPresentation
	mouseActive        bool
	controller         *C.SDL_GameController
	controllerReady    bool
	controllerMetadata bool
	turn               hostabi.Turn
}

func openHost(first *image.RGBA) (_ *hostWindow, err error) {
	fail := func() error { return fmt.Errorf("SDL2: %s", C.GoString(C.SDL_GetError())) }
	if C.SDL_Init(C.SDL_INIT_VIDEO) != 0 {
		return nil, fail()
	}
	defer func() {
		if err != nil {
			C.SDL_QuitSubSystem(C.SDL_INIT_VIDEO)
		}
	}()
	setHint := func(name, value string) {
		n, v := C.CString(name), C.CString(value)
		C.SDL_SetHint(n, v)
		C.SDL_free(unsafe.Pointer(n))
		C.SDL_free(unsafe.Pointer(v))
	}
	setHint("SDL_MOUSE_RELATIVE_SCALING", "0")
	// Scaled pixels stay nearest-neighbour on every renderer.
	setHint("SDL_RENDER_SCALE_QUALITY", "0")
	title := C.CString(Title)
	defer C.SDL_free(unsafe.Pointer(title))
	w, h := C.int(first.Rect.Dx()), C.int(first.Rect.Dy())
	initial := hostWindowSize()
	flags := C.Uint32(C.SDL_WINDOW_SHOWN | C.SDL_WINDOW_RESIZABLE)
	// One physical window: OpenGL-capable when the system allows it.
	var window *C.SDL_Window
	for _, extra := range []C.Uint32{C.SDL_WINDOW_OPENGL, 0} {
		if window = C.SDL_CreateWindow(title, C.SDL_WINDOWPOS_CENTERED, C.SDL_WINDOWPOS_CENTERED, C.int(initial.X), C.int(initial.Y), flags|extra); window != nil {
			break
		}
		diagnostics.Println("PF6 window unavailable:", C.GoString(C.SDL_GetError()))
	}
	if window == nil {
		return nil, fail()
	}
	defer func() {
		if err != nil {
			C.SDL_DestroyWindow(window)
		}
	}()
	hst := &hostWindow{window: window}
	if C.SDL_GetWindowFlags(window)&C.SDL_WINDOW_OPENGL != 0 {
		if g, e := openGL(window); e != nil {
			diagnostics.Println("PF6 OpenGL presenter unavailable:", e)
		} else {
			hst.gl = g
			diagnostics.Printf("PF6 presenter: OpenGL, CRT shader=%t\n", g.crt)
		}
	}
	if hst.gl == nil {
		// A vsynced GPU renderer removes tearing and CPU scaling. RenderPresent then
		// waits for the display, and the loop shows the newest completed tick; ticks
		// keep their own deadlines, so the simulation does not change. Without a
		// usable driver the software renderer still works, unsynchronized.
		renderer := C.SDL_CreateRenderer(window, -1, C.SDL_RENDERER_ACCELERATED|C.SDL_RENDERER_PRESENTVSYNC)
		if renderer == nil {
			diagnostics.Println("PF6 accelerated vsync renderer unavailable:", C.GoString(C.SDL_GetError()))
			renderer = C.SDL_CreateRenderer(window, -1, C.SDL_RENDERER_SOFTWARE)
		}
		if renderer == nil {
			return nil, fail()
		}
		var info C.SDL_RendererInfo
		if C.SDL_GetRendererInfo(renderer, &info) == 0 {
			diagnostics.Printf("PF6 renderer %s vsync=%t\n", C.GoString(info.name), info.flags&C.SDL_RENDERER_PRESENTVSYNC != 0)
		}
		defer func() {
			if err != nil {
				C.SDL_DestroyRenderer(renderer)
			}
		}()
		if C.SDL_RenderSetLogicalSize(renderer, w, h) != 0 {
			return nil, fail()
		}
		hst.renderer = renderer
	}
	// Continue receiving release events while unfocused. The logical adapter
	// suppresses all actions until focus returns and controls are pressed again.
	hst.controllerReady = C.pf6_controller_init() == 0
	if !hst.controllerReady {
		diagnostics.Printf("SDL controller unavailable: %s\n", C.GoString(C.SDL_GetError()))
	}
	hst.presentation.backend = sdlWindow{window}
	diagnostics.Println("PF6 window opened; SDL driver:", C.GoString(C.SDL_GetCurrentVideoDriver()))
	return hst, nil
}
func (h *hostWindow) Close() {
	if h.controller != nil {
		C.SDL_GameControllerClose(h.controller)
	}
	if h.controllerReady {
		C.SDL_QuitSubSystem(C.SDL_INIT_GAMECONTROLLER)
	}
	if h.texture != nil {
		C.SDL_DestroyTexture(h.texture)
	}
	h.gl.close()
	if h.renderer != nil {
		C.SDL_DestroyRenderer(h.renderer)
	}
	C.SDL_DestroyWindow(h.window)
	C.SDL_QuitSubSystem(C.SDL_INIT_VIDEO)
}
func (h *hostWindow) Present(frame *image.RGBA) error {
	return h.presentFrame(frame, frame.Rect.Size())
}

// presentCRT hands the profile to the OpenGL shader when there is one.
func (h *hostWindow) presentCRT(mode CRT) bool {
	if h.gl == nil || !h.gl.crt {
		return false
	}
	h.gl.mode = mode
	return true
}
func (h *hostWindow) drawableSize() image.Point {
	if h.gl != nil {
		return h.glDrawableSize()
	}
	var w, height C.int
	C.SDL_GetRendererOutputSize(h.renderer, &w, &height)
	return image.Pt(int(w), int(height))
}
func (h *hostWindow) presentFrame(frame *image.RGBA, sourceSize image.Point) error {
	if h.gl != nil {
		return h.presentGL(frame, sourceSize)
	}
	fail := func() error { return fmt.Errorf("SDL2: %s", C.GoString(C.SDL_GetError())) }
	if h.size != sourceSize {
		logical := turned(logicalSize(sourceSize), h.turn)
		if C.SDL_RenderSetLogicalSize(h.renderer, C.int(logical.X), C.int(logical.Y)) != 0 {
			return fail()
		}
		h.size = sourceSize
		diagnostics.Printf("PF11.2 presentation %dx%d window ID=%d fullscreen=%t\n", h.size.X, h.size.Y, uint32(C.SDL_GetWindowID(h.window)), h.presentation.IsFullscreen())
	}
	if size := frame.Rect.Size(); h.texture == nil || h.textureSize != size {
		if h.texture != nil {
			C.SDL_DestroyTexture(h.texture)
		}
		h.texture = C.SDL_CreateTexture(h.renderer, C.SDL_PIXELFORMAT_RGBA32, C.SDL_TEXTUREACCESS_STREAMING, C.int(size.X), C.int(size.Y))
		if h.texture == nil {
			return fail()
		}
		h.textureSize = size
	}
	if C.SDL_UpdateTexture(h.texture, nil, unsafe.Pointer(&frame.Pix[0]), C.int(frame.Stride)) != 0 {
		return fail()
	}
	runtime.KeepAlive(frame)
	if C.SDL_RenderClear(h.renderer) != 0 || h.copyTurned() != 0 {
		return fail()
	}
	C.SDL_RenderPresent(h.renderer)
	return nil
}

// copyTurned fills the logical area, which has the turned shape. SDL turns
// the target rectangle about its middle.
func (h *hostWindow) copyTurned() C.int {
	if h.turn == hostabi.TurnNone {
		return C.SDL_RenderCopy(h.renderer, h.texture, nil, nil)
	}
	angle := C.double(90)
	if h.turn == hostabi.TurnLeft {
		angle = -90
	}
	size := logicalSize(h.size)
	target := C.SDL_FRect{
		x: C.float(size.Y-size.X) / 2, y: C.float(size.X-size.Y) / 2,
		w: C.float(size.X), h: C.float(size.Y),
	}
	return C.SDL_RenderCopyExF(h.renderer, h.texture, nil, &target, angle, nil, C.SDL_FLIP_NONE)
}

// RenderPresent or the OpenGL swap already waits for vsync. With OpenGL and a
// known blank phase the loop also waits for the late latch point.
func (h *hostWindow) WaitBeforePresent() bool { return h.waitLatch() }
func (h *hostWindow) WaitAfterPresent() bool  { return false }

func (h *hostWindow) Event() hostEvent {
	if h.controllerMetadata {
		h.controllerMetadata = false
		return hostEvent{kind: 13, key: int(C.pf6_controller_family(h.controller))}
	}
	for {
		var key, alt, repeat, mouseY C.int
		kind := int(C.pf6_event(&h.controller, &key, &alt, &repeat, &mouseY))
		if kind == 12 {
			h.controllerMetadata = true
		}
		if (kind == 6 || kind == 7) && !h.mouseActive {
			continue
		}
		return hostEvent{kind: kind, key: int(key), mouseY: int(mouseY), alt: alt != 0, repeat: repeat != 0}
	}
}
func (h *hostWindow) Held() int {
	if C.SDL_GetWindowFlags(h.window)&C.SDL_WINDOW_INPUT_FOCUS == 0 {
		return 0
	}
	return int(C.pf6_held())
}

func (h *hostWindow) FullscreenTrace(clears, starts uint64, device *AudioDevice) {
	diagnostics.Printf("PF11.2 fullscreen=%t logical=%dx%d window ID=%d\n", h.presentation.IsFullscreen(), h.size.X, h.size.Y, uint32(C.SDL_GetWindowID(h.window)))
	if device != nil {
		diagnostics.Printf("PF11.2 fullscreen audio lifecycle clears=%d/%d starts=%d/%d producer unchanged=true\n", clears, device.LifecycleClears, starts, device.Starts)
	}
}

func (h *hostWindow) Pump()                     {}
func (h *hostWindow) SetModalTick(func() error) {}

func (h *hostWindow) ToggleFullscreen(device *AudioDevice) error {
	var clears, starts uint64
	if device != nil {
		clears, starts = device.LifecycleClears, device.Starts
	}
	if err := h.presentation.ToggleFullscreen(); err != nil {
		return err
	}
	h.FullscreenTrace(clears, starts, device)
	return nil
}

func (h *hostWindow) SetSourceTick(func() error) {}

// SDL relative mode removes pointer bounds and logical-renderer scaling.
func (h *hostWindow) MouseActive(active bool) {
	enabled := C.SDL_bool(C.SDL_FALSE)
	if active && C.SDL_GetWindowFlags(h.window)&C.SDL_WINDOW_INPUT_FOCUS != 0 {
		enabled = C.SDL_TRUE
	}
	h.mouseActive = enabled == C.SDL_TRUE
	if C.SDL_GetRelativeMouseMode() != enabled {
		C.SDL_SetRelativeMouseMode(enabled)
	}
}

// Controls translates host held state into logical source controls.
func (h *hostWindow) Controls() Controls {
	bits := h.Held()
	return Controls{Left: bits&1 != 0, Right: bits&2 != 0, Down: bits&4 != 0, Tilt: bits&8 != 0}
}
