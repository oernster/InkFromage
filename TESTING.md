# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is checked
first and stops it; the rest run at the same time, each told in this order. Any
failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor or where a
   statement was run by no test; it names each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain`, `internal/application` | 100% | reachable with no network, no device and no clock |
| `internal/infrastructure` | none | its tests read all that is built in; the disk's own faults are the shared module's |
| `internal/ui` | none | the drawing is proved by the golden images and `tests/fit`, which other packages hold |

## What each suite proves

`internal/domain`: figures keep their digits, their units and what they are a share of; a part's
or a kind's figure and an upper limit never sort a cheese; a value of a table of foods keeps the
table's digits; every place that is marked lies in a
country of its cheese; a moment stands on the line of time where its date puts it.

`internal/application`: every page's words for every subject; the choices of the list with how
many each leaves; the comparison and the sorted lists from either end; every point of every chart
with its source; the cheese of the day, each of them once before any comes again; the
tastings through every change, kept or refused; the passport counted from them; the copy, written or
not; bookmarks from an older or a damaged file.

`internal/infrastructure`: what is built in reads back whole, holds no scraps of its sources'
markup and points at nothing the atlas has not; damaged data is refused. Tastings, their ink and
the cheeses to try come back after a restart. The copy of the tastings asks for nothing outside
itself and gives the same tastings when read back.

`internal/ui/layout`: the front page's tiles stand where the drawings have them, apart from each
other; reaches on the line of time never lie on one another.

`internal/ui/paint`: a country's number stands on the largest of its lands.

`internal/ui/theme`: every colour is a pure hue, black, white or a grey; no two parts of a
drawing share one.

`internal/ui/app` runs the real loop on a fake screen that taps, drags, writes, turns and
closes: every way from one page to another, the tastings on the pad and what is said when
something cannot be kept or fetched. What the loop does for every atlas is tested in
reMarkablePro-common.

`tests/fit` draws every cheese, country, step with each of its charts, microbe and moment in
both layouts, with a tasting of each cheese: nothing may be cut or lie on anything else, the font
must hold every letter and every button must be large enough for a finger.

`cmd/screenshot` compares 33 screens in both layouts with their golden images. Plain
shapes stand in for the photographs.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. Articles and pictures in them
are made up.

How the colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept.

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the pages on the tablet

`tests/speed` times each kind of page. It holds no checks, so read the times against the 2 seconds of NFR-SPEED-001. Close every other app first.
The tablet slows its processor to save power, so one page can take nearly three times as
long from one draw to the next: run it several times and read the slowest.

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/application/...
```

```powershell
go test -run TestBookmarks ./internal/ui/app/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
