package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "yt-dlp GUI",
		Width:  480,
		Height: 640,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		MinWidth:         420,
		MinHeight:        560,
		DisableResize:    false,
		Frameless:        false,
		BackgroundColour: nil,
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
