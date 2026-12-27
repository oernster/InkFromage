// Command inkfromage is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"image"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"inkfromage"
	"inkfromage/internal/application"
	"inkfromage/internal/infrastructure/packed"
	"inkfromage/internal/infrastructure/recorded"
	"inkfromage/internal/ui/app"
	"inkfromage/internal/ui/layout"
	"inkfromage/internal/ui/paint"
)

const (
	appName   = "inkfromage"
	stateFile = "state.json"
	// copyFile is the copy of the reader's tastings, in the home folder where it is easily found.
	copyFile = "inkfromage-tastings.html"
	// stateFormat versions the state file.
	stateFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-008).
	session, ok := launch.Start(appName, inkfromage.Version, image.Pt(layout.Portrait.Width, layout.Portrait.Height))
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkfromage.Manifest, Logo: inkfromage.Logo, Subtitle: application.Subtitle, Version: inkfromage.Version,
		Licence: inkfromage.Licence, Address: inkfromage.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}

	all, err := packed.Load()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	pictures := atlas.Pictures{Read: packed.Picture, Log: log}

	home, err := os.UserHomeDir()
	if err != nil { // the copy is then written where the app runs, which its page says
		log.Printf("the home folder: %v", err)
	}
	own := recorded.In(session.Config, log)
	own.Copier = recorded.CopyTo(filepath.Join(home, copyFile), theme.Ink)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Tablet: loop.Tablet{
			Stock: shelf.Open(session.Cache, inkfromage.Agent(), log), Has: atlas.Has(fonts), Log: log, Screen: session.Screen,
			After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
		},
		Desk: application.Open(application.Sources(all), own, statefile.New[worded.State[application.Page]](filepath.Join(session.Config, stateFile), stateFormat),
			session.Notebooks(), log),
		Painters: loop.Painters[app.Painter]{
			Landscape: paint.New(layout.Landscape, fonts, info.About).Showing(pictures), Portrait: paint.New(layout.Portrait, fonts, info.About).Showing(pictures),
		},
	}).Run(ctx)
	return 0
}
