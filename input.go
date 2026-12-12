// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

import "github.com/Zyko0/go-sdl3/sdl"

// keyDown reports whether a key is held, via the harness keyboard snapshot.
func keyDown(sc sdl.Scancode) bool { return app.Keyboard.Held(sc) }

// padDeadZone is how far the left stick must be pushed to count as a
// direction (the same value as the Volume 2 ports' joystick dead-zone).
const padDeadZone = 0.6

// The gamepad (one controller, for player 1): the d-pad, or the left stick
// past the dead-zone, read as up/down; either face button (A/B) as a button.
func padUp() bool     { return app.Gamepad.Up() || app.Gamepad.AxisY() <= -padDeadZone }
func padDown() bool   { return app.Gamepad.Down() || app.Gamepad.AxisY() >= padDeadZone }
func padButton() bool { return app.Gamepad.Button0() || app.Gamepad.Button1() }

// p1Controls: Z or Down moves down, A or Up moves up; or the gamepad.
func p1Controls() float64 {
	switch {
	case keyDown(sdl.SCANCODE_Z) || keyDown(sdl.SCANCODE_DOWN) || padDown():
		return PlayerSpeed
	case keyDown(sdl.SCANCODE_A) || keyDown(sdl.SCANCODE_UP) || padUp():
		return -PlayerSpeed
	}
	return 0
}

// p2Controls: M moves down, K moves up.
func p2Controls() float64 {
	switch {
	case keyDown(sdl.SCANCODE_M):
		return PlayerSpeed
	case keyDown(sdl.SCANCODE_K):
		return -PlayerSpeed
	}
	return 0
}
