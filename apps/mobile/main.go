package main

import (
	"embed"
	"log"

	_ "time/tzdata"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	svc := NewMedHabitService()
	app := application.New(application.Options{
		Name:        "MedHabit",
		Description: "Pengingat dan catatan obat pribadi",
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	svc.setDataDir(resolveDataDir())

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "MedHabit",
		Width:            430,
		Height:           920,
		MinWidth:         360,
		MinHeight:        640,
		BackgroundColour: application.NewRGB(246, 245, 241),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
