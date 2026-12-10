# trilogy

The parts of the Pinball Fantasies port that do not depend on the game,
shared with the ports of the other games of the trilogy. Each game
provides its own logic; everything around it lives here.

- `hostabi`: the C ABI between the native hosts (`hosts/`) and a game
  engine (`abi.h`), and the Go side of it. A game's engine package calls
  `hostabi.Register` with a function that loads its `Core`, and builds
  with `-buildmode=c-archive` or `c-shared`.

This is a separate Go module so that other repositories can import it:

    go get github.com/voobrazimoe/pinball-fantasies-native/trilogy@<commit>

It must not import anything of the Fantasies port.
