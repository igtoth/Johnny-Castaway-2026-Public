package main

import (
	"os"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 640
	screenHeight = 480
)

var (
	fadeInVal   = float32(255.0)
)

func main() {
	currentMode = parseMode(os.Args[1:])
	switch currentMode {
	case modePreview:
		// The Settings preview pane stays blank; running the full-screen
		// app there would cover the desktop.
		return
	case modeConfig:
		showMessage("Johnny Castaway", "There are no settings for this screensaver.")
		return
	case modeBrowser:
		assetBrowser()
		return
	case modeTTM:
		singleTTM()
		return
	case modeSaver:
		saverStart = time.Now()
	}
	runStory()
}

func setupApp() {
	// Borderless fullscreen - covers entire screen without changing resolution
	rl.SetConfigFlags(rl.FlagWindowUndecorated | rl.FlagWindowTopmost | rl.FlagMsaa4xHint)
	rl.InitWindow(screenWidth, screenHeight, "Johnny Castaway")

	setupWindowView()
	rl.DisableCursor()
	rl.HideCursor()

	rl.InitAudioDevice()
	loadSfx()

	rl.SetTargetFPS(30)

	parseResourceFiles("assets/RESOURCE.MAP")

	doFadeIn()
	graphicsInit()
}

func doFadeIn() {
	fadeInVal = 255.0

	for !rl.WindowShouldClose() {
		checkSaverInput()

		rl.BeginDrawing()

		rl.ClearBackground(rl.Blank)

		alpha := 1.0 - fadeInVal/255.0
		rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.Fade(rl.Black, alpha))
		fadeInVal -= 10

		if fadeInVal <= 0 {
			return
		}

		rl.EndDrawing()
	}
}

func runStory() {
	setupApp()
	defer rl.CloseWindow()
	defer rl.CloseAudioDevice()
	defer graphicsEnd()
	defer unloadSfx()

	storyPlay()
}

func singleTTM() {
	setupApp()
	defer rl.CloseWindow()
	defer graphicsEnd()
	for {
		adsPlaySingleTtm("MJFIRE.TTM")
	}
}
