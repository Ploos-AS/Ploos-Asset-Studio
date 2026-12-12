package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/server"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/storage"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("command failed", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		args = []string{"help"}
	}
	if args[0] == "gumroad" {
		return gumroadCommand(args[1:])
	}
	if args[0] == "drive" {
		return driveCommand(args[1:])
	}
	if args[0] == "wallpaper" {
		return wallpaperCommand(args[1:])
	}
	if args[0] == "import" {
		return importImage(args[1:])
	}
	if len(args) != 1 {
		return errors.New("expected one command")
	}
	switch args[0] {
	case "help", "--help":
		fmt.Println("Usage: ploos-asset-studio <help|version|serve|import|wallpaper|drive|gumroad>")
	case "version", "--version":
		fmt.Println("0.0.0-dev")
	case "serve":
		addr := os.Getenv("PLOOS_ASSET_STUDIO_ADDR")
		if addr == "" {
			addr = "127.0.0.1:8080"
		}
		if err := server.ValidateAddress(addr); err != nil {
			return err
		}
		handler := server.Handler()
		if root := os.Getenv("PLOOS_ASSET_STUDIO_DATA"); root != "" {
			db, err := openRuntimeDatabase(root)
			if err != nil {
				return err
			}
			defer db.Close()
			handler = server.LocalSecurity(server.AssetHandler(storage.NewRepository(db), root), addr, os.Getenv("PLOOS_ASSET_STUDIO_PASSWORD"))
		}
		s := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		done := make(chan error, 1)
		go func() { done <- s.ListenAndServe() }()
		slog.Info("starting local HTTP server", "address", addr)
		select {
		case err := <-done:
			return err
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return s.Shutdown(shutdown)
		}
	default:
		return errors.New("unknown command; use help")
	}
	return nil
}
