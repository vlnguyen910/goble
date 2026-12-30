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
	"github.com/vlnguyen910/goble/internal/logging"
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
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	logPath := filepath.Join(cacheDir, appName, appName+".log")
	logs, err := logging.Open(logPath)
	if err != nil {
		return err
	}
	defer logs.Close()
	log := logs.App
	log.Info("starting", "log_file", logPath)

	secrets, err := keychain.Detect(filepath.Join(dir, appName, "secrets.enc"), keychain.MachineIDPath)
	if err != nil {
		return err
	}
	store := storage.New(filepath.Join(dir, appName, "connections.json"), secrets)
	queries := storage.NewQueryStore(filepath.Join(dir, appName, "queries.json"))
	sessions := app.NewSessions(log)
	defer func() {
		if err := sessions.DisconnectAll(); err != nil {
			log.Warn("disconnect on exit", "err", err)
		}
	}()

	// Wails v3.0.0 ignores application.Options.MarshalError, so every service needs its own.
	opts := application.ServiceOptions{MarshalError: app.MarshalError(log)}
	wapp := application.New(application.Options{
		Name: appName,
		Services: []application.Service{
			application.NewServiceWithOptions(app.NewConnectionService(store, queries, sessions), opts),
			application.NewServiceWithOptions(app.NewDatabaseService(sessions), opts),
			application.NewServiceWithOptions(app.NewQueryService(store, queries, sessions), opts),
		},
		Logger: logs.Wails,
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

	if err := wapp.Run(); err != nil {
		log.Error("app exited", "err", err)
		return err
	}
	return nil
}
