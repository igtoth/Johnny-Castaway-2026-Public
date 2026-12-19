package main

import rl "github.com/gen2brain/raylib-go/raylib"

// viewRect is the part of the window the game is drawn into, in window pixels.
// Everything outside it is left black (letterbox bars and other monitors).
var viewRect rl.Rectangle

// setupWindowView sizes and positions the window and sets viewRect.
//
//   - /s (screensaver): one borderless window covering the bounding box of all
//     monitors, so every screen goes black; the game is letterboxed on the
//     monitor the window started on.
//   - otherwise: borderless fullscreen on the current monitor only.
func setupWindowView() {
	cur := rl.GetCurrentMonitor()
	curPos := rl.GetMonitorPosition(cur)
	curW, curH := rl.GetMonitorWidth(cur), rl.GetMonitorHeight(cur)
	if curW <= 0 {
		curW = 1920
	}
	if curH <= 0 {
		curH = 1080
	}

	if currentMode != modeSaver {
		rl.SetWindowSize(curW, curH)
		rl.SetWindowPosition(int(curPos.X), int(curPos.Y))
		viewRect = rl.NewRectangle(0, 0, float32(curW), float32(curH))
		return
	}

	minX, minY := curPos.X, curPos.Y
	maxX, maxY := curPos.X+float32(curW), curPos.Y+float32(curH)
	for m := 0; m < rl.GetMonitorCount(); m++ {
		p := rl.GetMonitorPosition(m)
		w, h := float32(rl.GetMonitorWidth(m)), float32(rl.GetMonitorHeight(m))
		if w <= 0 || h <= 0 {
			continue
		}
		minX, minY = min(minX, p.X), min(minY, p.Y)
		maxX, maxY = max(maxX, p.X+w), max(maxY, p.Y+h)
	}

	rl.SetWindowPosition(int(minX), int(minY))
	rl.SetWindowSize(int(maxX-minX), int(maxY-minY))
	viewRect = rl.NewRectangle(curPos.X-minX, curPos.Y-minY, float32(curW), float32(curH))
}

// gameDest returns where a game-sized texture goes: the largest 4:3 fit inside
// viewRect, centred, so the picture is never stretched.
func gameDest() rl.Rectangle {
	scale := min(viewRect.Width/float32(screenWidth), viewRect.Height/float32(screenHeight))
	w, h := float32(screenWidth)*scale, float32(screenHeight)*scale
	return rl.NewRectangle(
		viewRect.X+(viewRect.Width-w)/2,
		viewRect.Y+(viewRect.Height-h)/2,
		w, h)
}
