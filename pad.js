// One gamepad, read once per frame. Only its identity and button numbers are
// handled here; what a button does in each screen is the engine's business.
'use strict';
function makePad(send, used) {
  // The browser's standard buttons as the engine's (SDL) numbers; 6 and 7 are the triggers.
  const BUTTONS = [0, 1, 2, 3, 9, 10, , , 4, 6, 7, 8, 11, 12, 13, 14, 5];
  const ON = 8000 / 32767, OFF = 5000 / 32767; // a quarter pull flips, as in the apps
  let active = null, down = new Set();
  const present = () => navigator.getGamepads ? [...navigator.getGamepads()].filter(p => p && p.connected && p.mapping === 'standard') : [];
  function family(id) {
    id = id.toLowerCase();
    if (/054c|dualshock|dualsense|playstation/.test(id)) return 2;
    if (/045e|xbox/.test(id)) return 1;
    return /057e|joy-con|nintendo|switch/.test(id) ? 3 : 0;
  }
  const held = (pad, i) => i === 6 || i === 7 ? pad.buttons[i].value >= (down.has(i) ? OFF : ON) : pad.buttons[i].pressed;
  return {
    reset() { active = null; down.clear(); }, // a new game knows no gamepad
    poll() {
      const pads = present(), pad = pads.find(p => p.index === active) || pads[0];
      if (!pad) {
        if (active !== null) { active = null; down.clear(); send(3, 0, 0); used(false); }
        return;
      }
      if (pad.index !== active) {
        if (active !== null) send(3, 0, 0);
        active = pad.index;
        down.clear();
        // Buttons already held are history, not presses.
        let mask = 0;
        pad.buttons.forEach((_, i) => {
          if (i > 16 || !held(pad, i)) return;
          down.add(i);
          mask |= 1 << (i === 6 ? 15 : i === 7 ? 16 : BUTTONS[i]);
        });
        send(2, mask, 0);
        send(4, family(pad.id), 0);
        used(true);
      }
      for (let i = 0; i < Math.min(17, pad.buttons.length); i++) {
        const now = held(pad, i);
        if (now === down.has(i)) continue;
        if (now) { down.add(i); used(true); } else down.delete(i);
        if (i === 6 || i === 7) send(1, i - 2, now ? 32767 : 0);
        else send(0, BUTTONS[i], now ? 1 : 0);
      }
    },
  };
}
