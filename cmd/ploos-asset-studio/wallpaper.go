package main

import (
	"errors"
	"flag"
	"io"
	"os"

	"github.com/Ploos-AS/Ploos-Asset-Studio/internal/wallpaper"
)

func wallpaperCommand(args []string) error {
	f := flag.NewFlagSet("wallpaper", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	var o wallpaper.Options
	f.StringVar(&o.Data, "data", "", "private directory")
	f.BoolVar(&o.Dry, "dry-run", false, "validate without writing")
	f.BoolVar(&o.ImportOnly, "import-only", false, "metadata only")
	f.StringVar(&o.Approve, "approve", "", "visual QA digest")
	if f.Parse(args) != nil || f.NArg() != 1 || o.Data == "" || o.ImportOnly && o.Approve != "" {
		return errors.New("usage: wallpaper --data DIR [--dry-run] [--import-only | --approve DIGEST] COLLECTION")
	}
	o.Source = f.Arg(0)
	return wallpaper.Run(o, os.Stdout)
}
