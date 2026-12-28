// Command learn-desktop is the Learning Tracker desktop app (F4, Wails v2).
//
// Build and install (cgo + webkit2gtk-4.1):
//
//	go install -tags desktop,production,webkit2_41 ./cmd/learn-desktop
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"

	"github.com/fdbiondi/learning-tracker/internal/config"
	"github.com/fdbiondi/learning-tracker/internal/core"
	"github.com/fdbiondi/learning-tracker/internal/desktop"
	"github.com/fdbiondi/learning-tracker/internal/importer"
)

func main() {
	vault := flag.String("vault", "", "ruta del vault (pisa config y "+config.EnvVault+")")
	flag.Parse()
	if err := run(*vault); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(vault string) error {
	cfg, err := config.Load(vault)
	if err != nil {
		return err
	}
	if _, err := os.Stat(cfg.CoursesPath()); err != nil {
		return fmt.Errorf("no existe la carpeta de cursos %s (ver `learn config`)", cfg.CoursesPath())
	}
	assets, err := fs.Sub(desktop.Frontend, "frontend")
	if err != nil {
		return err
	}
	app := desktop.New(desktop.Options{Store: core.Store{Dir: cfg.CoursesPath()}, VaultPath: cfg.VaultPath, Fetch: importer.New(cfg.YouTube()), Failed: importer.DefaultFailLog()})
	return wails.Run(&options.App{
		Title:            "Learning",
		Width:            1440,
		Height:           900,
		MinWidth:         1024,
		MinHeight:        640,
		BackgroundColour: &options.RGBA{R: 0xf4, G: 0xf4, B: 0xf1, A: 0xff},
		AssetServer:      &assetserver.Options{Assets: assets},
		Bind:             []any{app},
		Linux:            &linux.Options{ProgramName: "learn-desktop"},
	})
}
