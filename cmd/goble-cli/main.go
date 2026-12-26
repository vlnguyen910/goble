package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	_ "github.com/vlnguyen910/goble/internal/adapter/mysql"
	_ "github.com/vlnguyen910/goble/internal/adapter/postgres"
	_ "github.com/vlnguyen910/goble/internal/adapter/sqlite"
	"github.com/vlnguyen910/goble/internal/cli"
	"github.com/vlnguyen910/goble/internal/keychain"
	"github.com/vlnguyen910/goble/internal/storage"
)

const appName = "goble"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:])
	stop()

	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", appName, err)
		if errors.Is(err, cli.ErrUsage) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("find config dir: %w", err)
	}
	secrets, err := keychain.Detect(filepath.Join(dir, appName, "secrets.enc"), keychain.MachineIDPath)
	if err != nil {
		return err
	}
	app := &cli.App{
		Store: storage.New(filepath.Join(dir, appName, "connections.json"), secrets),
		In:    os.Stdin,
		Out:   os.Stdout,
	}
	return app.Run(ctx, args)
}
