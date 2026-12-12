package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/drive"
	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/drivesync"
)

func driveCommand(args []string) error {
	usage := errors.New("drive [plan] pull|push --map FILE --data DIR [--dry-run] [--release DIGEST --select GROUPS SOURCE]")
	plan := len(args) > 0 && args[0] == "plan"
	if plan {
		args = args[1:]
	}
	if len(args) == 0 || args[0] != "pull" && args[0] != "push" {
		return usage
	}
	f := flag.NewFlagSet("drive", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	mapping := f.String("map", "", "folder mapping")
	data := f.String("data", "", "private workspace")
	dry := f.Bool("dry-run", false, "plan only")
	release := f.String("release", "", "approved digest")
	groups := f.String("select", "", "output groups")
	if f.Parse(args[1:]) != nil || *mapping == "" || *data == "" {
		return usage
	}
	push := args[0] == "push"
	if push && (f.NArg() != 1 || *groups == "" || *release == "") || !push && (f.NArg() != 0 || *groups != "" || *release != "") {
		return usage
	}
	file, err := os.Open(*mapping)
	if err != nil {
		return errors.New("cannot open Drive mapping")
	}
	defer file.Close()
	b, err := io.ReadAll(io.LimitReader(file, 8193))
	if err != nil {
		return errors.New("cannot read Drive mapping")
	}
	m, err := drivesync.Parse(b)
	if err != nil {
		return err
	}
	client, err := drive.New(os.Getenv("PLOOS_DRIVE_ACCESS_TOKEN"))
	if err != nil {
		return err
	}
	s := drivesync.Sync{API: client, Data: *data, Map: m, Dry: plan || *dry, Out: os.Stdout}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if push {
		return s.Push(ctx, f.Arg(0), *release, strings.Split(*groups, ","))
	}
	return s.Pull(ctx)
}
