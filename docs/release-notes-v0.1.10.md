# Pinball Fantasies v0.1.10

- **RecompLauncher.** The game installs and updates from
  [RecompLauncher](https://recomplauncher.com/game/pinball-fantasies-native) on
  Windows, Linux and macOS. Point the launcher at your DOS folder, or skip it to
  play the bundled demo. Balls, table angle, music, scrolling, resolution, CRT and
  fullscreen can be set on the game's launcher page. Under the launcher, settings
  and high scores live in its data folder; without it nothing changes.
- **Android: shake to nudge.** Shake the phone to nudge the table, with a short
  vibration on each nudge. **Shake on/off** in the in-game menu turns it off.
  The flipper zones are easier to see.
- **Android: signed APK.** Every APK from now on is signed with the same project
  key, so future updates install over the previous version. Coming from v0.1.9
  or earlier, uninstall the old APK once (earlier builds used a throwaway
  development signature).
- **Windows.** Fixed a crash right after importing the game ("StretchDIBits"),
  and the **Import…** button label is no longer cut off. Fatal errors are always
  written to `native.log`.
- **Table angle.** `HIGH` is the DOS default and makes the ball feel heavier;
  `LOW` floats more. Physics and nudging were checked against the DOS original.

New packages: `PinballFantasies-Windows-x64.zip` (the game with a
`recomplauncher.json`; the single `pinballfantasies.exe` is still there),
`PinballFantasies-Linux-x64.tar.xz` for the launcher next to the AppImage, and
the Mac zips are now named `PinballFantasies-macOS-arm64.zip` and
`PinballFantasies-macOS-x64.zip`.

Every package includes the official 10-minute Party Land demo. To play all four
tables, import your own DOS copy of Pinball Fantasies. Mac packages are ad-hoc
signed.
