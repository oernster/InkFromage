// Command packfromage holds the data built into the atlas to its published sources
// (REQUIREMENTS.md 4.1) and makes the photographs. The lists it reads are the ones built in,
// kept by hand in internal/infrastructure/packed/data: it changes none of them and says what
// is wrong. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packfromage
//	go run ./cmd/packfromage -only photographs
//	go run ./cmd/packfromage -kept
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/picture"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkfromage/internal/infrastructure/packed"
)

const (
	target = "internal/infrastructure/packed/data"
	kept   = "build/sources"
	// patience is how long everything may take.
	patience = 2 * time.Hour
	// agent is how the command names itself to the sites it asks.
	agent = "InkFromage-research/0.1 (https://paperdev.ink/)"
)

// rules are the pace each site is asked at.
var rules = pace.Rules{Gap: 1500 * time.Millisecond, Limit: time.Minute, Patience: 5 * time.Minute, Rest: time.Minute}

// originals are the limits of what is fetched; the largest document is under 2 MB.
var originals = picture.Limits{Bytes: 48 << 20, Side: 8192}

// packer is what the parts work with.
type packer struct {
	all  packed.All
	wiki shared.Pages
	from shared.Bytes
	// folder is where the photographs and the map go, credits the file that names their makers.
	folder, credits string
	// lands is the folder that holds the source of the map; it is downloaded when there is none.
	lands string
}

// parts are what can be done alone, in the order it is done.
func (p packer) parts() []shared.Part {
	return []shared.Part{
		{Name: "articles", Do: p.articles},
		{Name: "papers", Do: p.papers},
		{Name: "documents", Do: p.documents},
		{Name: "outlines", Do: p.outlines},
		{Name: "photographs", Do: p.photographs},
		{Name: "credits", Do: p.writeCredits},
	}
}

// run does the part called only, every one where that is empty.
func (p packer) run(ctx context.Context, only string) error {
	return shared.Run(ctx, p.parts(), only, func(told string) { fmt.Println(told) })
}

func main() {
	only := flag.String("only", "", "do one part alone")
	still := flag.Bool("kept", false, "ask no site: a source that is not in "+kept+" is a failure")
	lands := flag.String("lands", "", "the folder that holds the source of the outlines, downloaded when none is named; "+kept+" with -kept")
	flag.Parse()
	if *still && *lands == "" {
		*lands = kept
	}
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	ask := shared.Clients{Folder: kept, Still: *still, Paced: pace.New(http.DefaultTransport, rules, pace.SystemClock{}, agent)}
	all, err := packed.Load()
	if err == nil {
		err = packer{
			all: all, wiki: shared.Wiki{Client: ask.For(wikipedia.Kind), API: wikipedia.API},
			from: shared.Asked{Client: ask.For(""), Most: originals.Bytes}, folder: target, credits: "SOURCES.md", lands: *lands,
		}.run(ctx, *only)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
