/* What the shared macOS host (trilogy/hosts/macos) needs to know about
   Pinball Fantasies. Each game of the trilogy has its own game.h. */
#ifndef PF_GAME_H
#define PF_GAME_H
#define PF_GAME_NAME "Pinball Fantasies"
/* Source tick rate: the 400-line VGA refresh the DOS game paces itself by. */
#define PF_GAME_HZ 71.0
#define PF_GAME_WINDOW_WIDTH 800
#define PF_GAME_WINDOW_HEIGHT 766
/* Display height of a frame: the 640x240 frontend screens are line doubled. */
#define PF_GAME_LOGICAL_HEIGHT(w,h) ((w)==640 && (h)==240 ? 480 : (h))
/* DOS make code sent for Tab, 0 for none. */
#define PF_GAME_TAB_KEY 0
#endif
