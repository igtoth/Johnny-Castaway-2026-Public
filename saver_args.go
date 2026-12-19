package main

import "strings"

// runMode is how the program was launched.
type runMode int

const (
	modeApp     runMode = iota // plain desktop app (no arguments)
	modeSaver                  // /s  - run as the screensaver
	modePreview                // /p  - Screen Saver Settings preview pane
	modeConfig                 // /c  - Settings button
	modeBrowser                // "browser" - resource browser (debug)
	modeTTM                    // "ttm"     - single TTM player (debug)
)

// parseMode understands the Windows screensaver command line: /s, /p <hwnd>,
// /c[:<hwnd>] in any case, with '/' or '-', and "/p:123" or "/p 123" forms.
// A .scr double-clicked with no argument behaves like /c, but here no argument
// keeps the desktop-app behaviour.
func parseMode(args []string) runMode {
	if len(args) == 0 {
		return modeApp
	}
	a := strings.ToLower(strings.TrimSpace(args[0]))
	switch a {
	case "browser":
		return modeBrowser
	case "ttm":
		return modeTTM
	}
	a = strings.TrimLeft(a, "/-")
	if i := strings.IndexByte(a, ':'); i >= 0 {
		a = a[:i]
	}
	switch a {
	case "s":
		return modeSaver
	case "p":
		return modePreview
	case "c":
		return modeConfig
	}
	return modeApp
}
