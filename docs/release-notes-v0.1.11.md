# Pinball Fantasies v0.1.11

- **CRT on the GPU.** The CRT profiles now run on the graphics card everywhere
  (OpenGL on Windows and Linux, Metal on macOS), so they no longer stutter on
  high-refresh monitors. Where no GPU path is available the game uses the plain
  picture and hides the CRT option; your saved choice is kept.
- **Lower input lag.** Every platform now reads input and draws just before the
  screen's next refresh instead of right after the previous one, so the flippers
  answer noticeably faster. `PF12_LATCH=off` (Windows, Linux) or
  `PF_MACOS_LATCH=off` (macOS) restores the old timing.
- **Smooth scrolling on Macs with ProMotion or Adaptive Sync.** In full screen,
  **View → Match Game Refresh Rate (71 Hz)** runs the screen at the game's own
  rate, as the original did on 70 Hz VGA. The option appears only on such screens.
- **Digit keys on Mac.** `1`–`8` do the same as `F1`–`F8`, which Mac keyboards
  use for brightness and volume.
- **Linux and Steam Deck.** The AppImage now uses the system's graphics driver
  when it can, which is what makes the GPU CRT work there.
- **Mac fixes.** No more tearing or sluggish controls with CRT on.
- **Table angle.** `HIGH` is the DOS default and makes the ball feel heavier;
  `LOW` floats more. Physics and nudging match the DOS original.

Every package includes the official 10-minute Party Land demo. To play all four
tables, import your own DOS copy of Pinball Fantasies. Mac packages are ad-hoc
signed.
