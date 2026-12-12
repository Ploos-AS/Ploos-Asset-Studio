package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/gumroad"
)

func gumroadCommand(args []string) error {
	usage := errors.New("gumroad ACTION --data DIR --profile FILE [--dry-run | --confirm DIGEST] SOURCE")
	if len(args) == 0 {
		return usage
	}
	f := flag.NewFlagSet("gumroad", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	cmd := gumroad.Command{Action: args[0], Out: os.Stdout}
	path := f.String("profile", "", "private distribution profile")
	f.StringVar(&cmd.Base, "data", "", "private data directory")
	f.StringVar(&cmd.Confirm, "confirm", "", "action confirmation digest")
	f.BoolVar(&cmd.Dry, "dry-run", false, "read only")
	if f.Parse(args[1:]) != nil || f.NArg() != 1 || *path == "" || cmd.Base == "" || cmd.Dry && cmd.Confirm != "" {
		return usage
	}
	cmd.Source = f.Arg(0)
	file, err := os.Open(*path)
	if err != nil {
		return errors.New("cannot open distribution profile")
	}
	defer file.Close()
	b, err := io.ReadAll(io.LimitReader(file, 65537))
	if err != nil {
		return errors.New("cannot read distribution profile")
	}
	cmd.Config, err = gumroad.Parse(b)
	if err != nil {
		return err
	}
	if cmd.Action != "artifacts" && cmd.Action != "handoff" {
		cmd.Provider, err = gumroad.NewREST(os.Getenv("PLOOS_GUMROAD_ACCESS_TOKEN"))
		if err != nil {
			return err
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	return cmd.Run(ctx)
}
