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

// Each helper also reads the gamepad: the d-pad or the left stick past the
// dead-zone for directions, either face button (A/B) to fire and to start.
func keyDown_left() bool {
	return keyDown(sdl.SCANCODE_LEFT) || app.Gamepad.Left() || app.Gamepad.AxisX() <= -padDeadZone
}
func keyDown_right() bool {
	return keyDown(sdl.SCANCODE_RIGHT) || app.Gamepad.Right() || app.Gamepad.AxisX() >= padDeadZone
}
func keyDown_up() bool {
	return keyDown(sdl.SCANCODE_UP) || app.Gamepad.Up() || app.Gamepad.AxisY() <= -padDeadZone
}
func keyDown_down() bool {
	return keyDown(sdl.SCANCODE_DOWN) || app.Gamepad.Down() || app.Gamepad.AxisY() >= padDeadZone
}
func keyDown_space() bool {
	return keyDown(sdl.SCANCODE_SPACE) || app.Gamepad.Button0() || app.Gamepad.Button1()
}
func keyDown_enter() bool { return keyDown(sdl.SCANCODE_RETURN) || keyDown(sdl.SCANCODE_KP_ENTER) }
