# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.
What was chosen, what it costs and why is in [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`); `TestATastingThatIsNotKept` in `internal/ui/app` |
| I-10 | A figure stands with what it is a share of and with its source; a part's or a kind's figure never passes for the whole cheese's | `TestTheFatIsThatInDryMatter`, `TestWhatRanks`, `TestEveryPointHasItsSource` |
| I-11 | What no source gives reads "not known"; it is never 0 and never worked out | the tests of `internal/domain/cheeses` and of each subject in `internal/application` |
| I-12 | The values of two tables of foods never stand in one sorted list; a value one leaves out reads "not given" | `TestRankedWithinOneTable`, `TestWhatIsInACheese` |

## 2. Layers

```
internal/domain/
  cheeses                   a cheese, its protected names and its figures with whose each is;
                            what it may be sorted by
  foods                     what 100 g of a cheese holds, by a country's table, digit for digit
  places                    the countries and where a cheese is marked
  making                    the steps from milk to a ripe wheel and what was measured of each
  microbes, past            the microbes of cheese; the moments of its history
  tastings                  what the reader records of a cheese
internal/application        what the app does: Desk (the page of each subject and every word
                            it shows) over the shared atlas's desk; files for each subject
internal/infrastructure/
  packed                    the data and photographs built in and the reading of them
  sources                   the official documents and papers the data is checked against, what is
                            quoted of them and the credits
  recorded                  where the tastings, their writing and the cheeses to try are kept; the
                            copy of the tastings as a web page
internal/ui/
  theme                     what each pure hue is used for, beside the shared hues
  layout                    where everything sits in each layout
  paint                     the atlas's own pages, on the shared atlas's painter
  app                       those pages in the shared run loop: what each tap does
  shot                      one of each screen in both layouts
cmd/inkfromage              the composition root
cmd/packfromage             holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-image.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists of cheeses, steps, microbes, moments and foods are kept by hand in `packed/data`.
`cmd/packfromage` holds every sentence and every official figure in them to its source, at the
version recorded beside it; it makes the photographs and SOURCES.md. It does not
read the tables of foods again: `foods.json` was made from them once and only the tests of `packed`
hold it. The app reads what is built in once, at its start; `packed.Load` refuses data that points at something the atlas does not hold.

### 3.2 A subject

Each of the six has files of its own name in every layer: `cheeses`, `world` (the Atlas on
screen), `making`, `microbes`, `history` and `tastings`. The cheeses side by side, the
sorted lists (`ranked` in the code) and what is in a cheese are pages of the cheeses with files of
their own, `compare`, `ranked` and `inside`; the tastings have `passport` and `tastings_copy`. What joins them is
`application/topics.go`, `application/page.go`, `application/see.go` (the ways from one subject
into another), `layout/layout.go`, `paint/acts.go`, `paint/front.go` and `app/app.go`.

### 3.3 Two kinds of figure

Official figures are read from the document of a protected name; the others are what
Wikipedia's articles say. `Cheese.Told` gives the official one first and says whose it is.
Sorting takes the cheese's own document alone (`Cheese.Ranks`): never a part's figure, a
kind's or an upper limit.

### 3.4 A tasting

A tasting is written on the shared pad. Its strip with the date and the rating is the app's
own, drawn over the pad's frame and answered through `Pad.Own`. The date and the rating are
in one file, the ink in another, joined by the tasting's number.

The passport is counted afresh from the tastings each time it is drawn; nothing of it is kept. The
copy is one web page that needs nothing but itself, written by the shared `infrastructure/webcopy`,
with the tastings in it a second time as data.

### 3.5 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. A subject's acts are numbered in a block of its own (`paint/acts.go`), by which a
tap finds its way to the subject.

### 3.6 What is kept

| File | Holds |
|---|---|
| `~/.config/inkfromage/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/inkfromage/notes/` | one file for each thing written about |
| `~/.config/inkfromage/tastings.json`, `to-try.json` | each tasting with its cheese, date and rating; the cheeses marked to try |
| `~/.config/inkfromage/tastings/` | the ink of each tasting, one file each |
| `~/inkfromage-tastings.html` | the copy of the tastings, once the reader asks for one |
| `~/.cache/inkfromage/articles/` | one file an article, with an index |
| `~/.cache/inkfromage/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `application/journal`, `ui/writing` | what is recorded by date; the pad with the tasting's strip |
| `infrastructure/webcopy` | the copy of the tastings |
| `domain/countries`, `infrastructure/countries`, `domain/geography`, `ui/plot` | the maps: the outlines of the countries, their projection and fast filling |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop`, `ui/atlas/shots` | all that every atlas has: bookmarks, notes, moves, the head and foot of a page, the lists, the search, every figure of a thing, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/atlaskit`, `archtest` | golden images, the fake screen, an atlas under test, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| The frame of the app | the shared atlas's | a copy of it | one fix reaches every atlas |
| The page kept in a bookmark | a struct with a part for each subject | a page type for each | a bookmark is plain JSON; a subject adds fields to its own part alone |
| How many cheeses a country has | a tint of three steps with the number on the map | a tint alone | nothing is told by colour alone |
| A cheese without a usable photograph | the words "no photograph" | a picture of one like it | a picture of another cheese is a wrong statement |
| The charts of the steps | a painter of this app's own | the one of InkGem or InkMatter | theirs draw curves from formulas; these are points printed in papers, with nothing between them claimed |
| Places close together on a map | one numbered mark that lists its cheeses | marks over each other | each mark is large enough for a finger |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
