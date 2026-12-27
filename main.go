package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	_ "github.com/vlnguyen910/goble/internal/adapter/mysql"
	_ "github.com/vlnguyen910/goble/internal/adapter/postgres"
	_ "github.com/vlnguyen910/goble/internal/adapter/sqlite"
	"github.com/vlnguyen910/goble/internal/app"
	"github.com/vlnguyen910/goble/internal/keychain"
	"github.com/vlnguyen910/goble/internal/storage"
)

const appName = "goble"

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	secrets, err := keychain.Detect(filepath.Join(dir, appName, "secrets.enc"), keychain.MachineIDPath)
	if err != nil {
		return err
	}
	store := storage.New(filepath.Join(dir, appName, "connections.json"), secrets)
	queries := storage.NewQueryStore(filepath.Join(dir, appName, "queries.json"))
	sessions := app.NewSessions(store)
	defer sessions.DisconnectAll()

	wapp := application.New(application.Options{
		Name: appName,
		Services: []application.Service{
			application.NewService(app.NewConnectionService(store, queries, sessions)),
			application.NewService(app.NewDatabaseService(sessions)),
			application.NewService(app.NewQueryService(store, queries, sessions)),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	wapp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  appName,
		Width:  1200,
		Height: 760,
		URL:    "/",
	})

	return wapp.Run()
}
