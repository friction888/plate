// Plate: a to-do board for what waits on you, gathered from your projects, music, photos, sites and home.
package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

// The go:embed line packs the frontend folder into the binary, so Plate is one file.
//
//go:embed all:frontend
var assets embed.FS

func fsSub(dir string) (fs.FS, error) { return fs.Sub(assets, dir) }

// version is the release tag; the release build sets it with -ldflags "-X main.version=v1.0.0".
var version = "dev"

// Version tells the page which Plate this is, for Settings → About.
func (a *App) Version() string { return version }

func main() {
	if err := startAudioServer(); err != nil {
		log.Println("no audio player:", err) // Plate still works, it just can't play mixdowns
	}
	app := NewApp()
	page, _ := fsSub("frontend")
	err := wails.Run(&options.App{
		Title:            "Plate",
		Width:            1400,
		Height:           900,
		WindowStartState: options.Maximised,                       // fills the screen, panel and title bar stay
		BackgroundColour: &options.RGBA{R: 0, G: 0, B: 0, A: 255}, // dark from the first frame, no white flash
		AssetServer:      &assetserver.Options{Assets: page},
		Bind:             []any{app},
		OnStartup:        app.startup,
		// One Plate at a time: starting it again from the menu brings this window forward.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "se.pierrebjorklund.plate." + app.lockID(), // per data folder: a test copy can run beside yours
			OnSecondInstanceLaunch: func(options.SecondInstanceData) { app.onSecondInstance() },
		},
		// Wails turns GPU drawing off on Linux unless asked; without it every animation stutters.
		Linux: &linux.Options{WebviewGpuPolicy: linux.WebviewGpuPolicyAlways},
	})
	if err != nil {
		log.Fatal(err)
	}
}
