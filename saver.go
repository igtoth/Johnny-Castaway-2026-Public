package main

import (
	"os"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	saverGrace         = 750 * time.Millisecond // ignore the input burst Windows sends at launch
	saverMouseSlop     = 20                     // pixels of accumulated movement that count as "moved"
	saverMouseWheelMin = 0.0
)

var (
	currentMode runMode
	saverStart  time.Time
	saverMoved  float32
)

// checkSaverInput quits the program on any key, mouse button, wheel or real
// mouse movement. It must be called once per frame, and does nothing unless
// we were launched with /s.
func checkSaverInput() {
	if currentMode != modeSaver {
		return
	}
	key := rl.GetKeyPressed()
	char := rl.GetCharPressed()
	delta := rl.GetMouseDelta()
	if time.Since(saverStart) < saverGrace {
		return
	}

	quit := key != 0 || char != 0 || rl.GetMouseWheelMove() != saverMouseWheelMin
	for b := rl.MouseButton(0); b < 7 && !quit; b++ {
		quit = rl.IsMouseButtonPressed(b)
	}
	if !quit {
		dx, dy := delta.X, delta.Y
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		saverMoved += dx + dy
		quit = saverMoved > saverMouseSlop
	}
	if quit {
		quitApp()
	}
}

// quitApp releases audio/temp files and the window, then exits.
func quitApp() {
	unloadSfx()
	rl.CloseAudioDevice()
	rl.CloseWindow()
	os.Exit(0)
}
