// Package gamepad turns polled controller state (XInput, Sony HID reports)
// into the standard button events of hostabi gamepad input.
package gamepad

// Standard (SDL GameController) button indices. Labels refer to Xbox/Steam
// Deck positions.
const (
	A = iota
	B
	X
	Y
	Back
	Guide
	Start
	LeftStick
	RightStick
	LeftShoulder
	RightShoulder
	Up
	Down
	Left
	Right
)
