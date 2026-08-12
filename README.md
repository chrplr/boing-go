# Boing! — Go port

[![Latest release](https://img.shields.io/github/v/release/chrplr/boing-go)](https://github.com/chrplr/boing-go/releases/latest)

**▶ Play it in your browser: <https://chrplr.github.io/boing-go/>**

A Go re-implementation of the Pygame Zero game **Boing!** from *Code the Classics
Volume 1* (Raspberry Pi Press), built on
[go-sdl3](https://github.com/Zyko0/go-sdl3) and the
[pgzgo](https://github.com/chrplr/pgzgo) harness.

All images, sounds and music are embedded, so `go build` produces a single
self-contained binary that needs no asset files at run time.

## Controls

One or two players (Pong-style). Keyboard only.

**Title screen:** press **Up** for one player or **Down** for two, then **Space** / **Enter** to start.

| Action   | Player 1 | Player 2 |
|----------|----------|----------|
| Bat up   | A or Up   | K |
| Bat down | Z or Down | M |

Press **Esc** to quit.

**Playing on a non-US keyboard?** The game reads *physical key positions* (US QWERTY layout), not the printed letters — so on an AZERTY or QWERTZ keyboard a labelled key may sit somewhere else. Find each key on the picture below and press the same spot on your own board.

![Keyboard controls for Boing](keyboard.svg)

## How to play

**It's Pong.** The ball bounces back and forth between two bats. Each player defends their own side: if the ball gets past your bat and off your edge of the screen, the other player scores a point. **First to 10 points wins.**

**Getting started.** On the title screen press **Up** for a one-player game (you against the computer) or **Down** for two players, then **Space** / **Enter** to start.

**Playing.** Move your bat up and down to keep the ball in play. Where the ball strikes the bat matters: hit it near the top or bottom edge and it flies off at a sharper angle, and the ball gets a little faster with every rally — so the longer a point lasts, the harder it is to return.

## Download

Prebuilt, self-contained binaries — no install, no dependencies, assets embedded.
Grab the latest for your platform:

- **Linux** (amd64) — [boing-linux-amd64.tar.gz](https://github.com/chrplr/boing-go/releases/latest/download/boing-linux-amd64.tar.gz)
- **macOS** (Apple Silicon) — [boing-macos-arm64.tar.gz](https://github.com/chrplr/boing-go/releases/latest/download/boing-macos-arm64.tar.gz)
- **Windows** (amd64) — [boing-windows-amd64.zip](https://github.com/chrplr/boing-go/releases/latest/download/boing-windows-amd64.zip)

All versions are on the [releases page](https://github.com/chrplr/boing-go/releases).

## Run

```sh
go run .
```

go-sdl3 bundles the SDL3, SDL3_image and SDL3_mixer libraries and extracts them at
startup, so no system SDL install is needed.

## Provenance & license

Ported to Go from the Python original in *Code the Classics Volume 1*. The game
design and original assets are © their respective authors / Raspberry Pi Press.

The original Python code and assets are in Raspberry Pi Press's [Code the Classics — Volume 1](https://github.com/raspberrypipress/Code-the-Classics-Vol1) repository.

Copyright (C) 2026 Christophe Pallier.

The Go source code of this port is licensed under the [Apache License, Version 2.0](LICENSE)
(`SPDX-License-Identifier: Apache-2.0`). That licence covers the Go source only —
the game design and original assets remain © their respective authors /
Raspberry Pi Press.

See `Python_and_Go_implementation_comparison.md` for a walkthrough of how the port
maps onto the original.
