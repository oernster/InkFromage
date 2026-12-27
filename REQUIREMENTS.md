# InkFromage: Requirements

Written on 2026-12-26 from the user's plan of the same day. The drawings are approved.

## 1. Introduction

### 1.1 Purpose

A cheese lover's companion for the reMarkable Paper Pro. It lets the reader go from a cheese to the
country it comes from, to the way it is made, to the microbes that ripen it and to its past;
it keeps the reader's own tastings, written by hand. Each figure says who gives it. Everything
but the full articles is built in, so it needs no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Two phases. **Both are in scope.** Each phase ends in a release; work on the next one starts
after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Cheeses, Atlas, How it is made, Microbes, History, Tastings, handwritten notes, a cheese of the day |
| 2 | 1.1.0 | The passport (what the tastings add up to), copying the tastings to a file, what is in a cheese (tables of its composition), more measured charts of ripening |

Won't this time:

- Newer data by download: newer data comes with a new version of the app.
- Reading tastings back in from a file.
- Links to WildFolio or InkEpoch: neither has to be there.

Out of scope (decided, not deferred):

- Recipes for making cheese, advice on whether a cheese is safe to eat, health advice.
- Prices, shops, brands put forward as traditional cheeses.
- Scores for flavour. A taste is given in its source's words or not at all.
- Naming a cheese from a photograph.
- A figure worked out from the kind of cheese it is. A source gives it or it is not known.
- Text written or summarised by AI.
- Animation, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the atlas, with a tile of its own on the front page |
| Kind | What stands behind what is showing: Sources (words and figures of a named source), Measured (values from a published experiment) or Schematic (a drawing that explains, not to scale) |
| Cheese | A cheese with a name of its own: a traditional cheese or a style of cheese |
| Related food | A dairy food often listed with cheeses that is not one by its own source, such as khoa |
| Protected name | A name a public register reserves for food made to a set of rules in a set place |
| Register | A public list of protected names: here the European Union's, the United Kingdom's and Japan's |
| Official document | The published rules that belong to a protected name |
| Fat in dry matter | The share of fat in what is left once the water is taken out. It is never the same as the fat in the whole cheese |
| Ageing | The time between making a cheese and eating it |
| Tasting | One occasion on which the reader ate a cheese, recorded by the reader |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- eAmbrosia, the European Union's register: <https://ec.europa.eu/agriculture/eambrosia/geographical-indications-register/>
- Protected food and drink names, United Kingdom: <https://www.gov.uk/protected-food-drink-names>
- FoodData Central: <https://fdc.nal.usda.gov>
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- Natural Earth: <https://www.naturalearthdata.com>
- InkGem: REQUIREMENTS.md, the nearest app in shape
- WildFolio: REQUIREMENTS.md (notebook), InkEpoch: REQUIREMENTS.md (maps)
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)
- The mock-ups at the root, one per layout (`LAYOUT` and `PORTRAIT`): `-FRONT`, `-CHEESES`,
  `-CHOOSE`, `-CHEESE`, `-CHEESE-FIGURES`, `-COMPARE`, `-RANKED`, `-WORLD`, `-COUNTRY`, `-STEPS`,
  `-STEP`, `-MICROBES`, `-MICROBE`, `-HISTORY`, `-MOMENT`, `-TASTINGS`, `-TASTING`; for 1.1.0
  `-CHEESE-MORE`, `-IN-IT`, `-IN-IT-ONE`, `-IN-RANKED`, `-STEP-RANGES`, `-STEP-AGES`, `-PASSPORT`,
  `-PASSPORT-EMPTY`, `-COPY` and `-TASTINGS-MORE`; each ends `-MOCKUP.svg`. They say Rank and Ranked
  where the app says Sort and Sorted: a rank reads as a judgement of quality (FR-033). `-COUNTRY` lacks the key and the way back that
  the app has (FR-046, FR-047)

## 2. Overall description

### 2.1 Product perspective

A ninth AppLoad application beside InkBoard, Inkquirer, CurioVault, InkEpoch, WildFolio,
InkCosmos, InkMatter and InkGem, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one
1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a rotation code on connecting
and on every turn.

The sources, measured on a computer on 2026-12-26:

| Source | What it gives | Measured |
|---|---|---|
| Wikipedia's articles on cheeses | Words, milk, texture, ageing, region | 497 cheeses read. The 493 with at least one sentence that stands alone are taken: 484 cheeses and 9 related foods, from 74 countries; 422 have two sentences or more |
| The registers of the European Union, the United Kingdom and Japan | Protected names with their kind, state and date | 166 of the 493 have names in one of them; 164 have one that is registered |
| Official documents | Ageing, weight, size, fat in dry matter, moisture, salt | 764 figures for 126 of the 493 cheeses. Each was held to its document: 948 phrases stand there letter for letter; 22 are in PDF files the command cannot read and were found with a PDF reader |
| Both together | Figures for the 493 | Ageing 198, fat 175, weight 152. The rest show "not known" |
| Articles on the science of cheese, Wikipedia and open papers | How cheese is made | 20 steps with 54 charts of measured values, each step with at least one |
| The same | Microbes | 34 |
| The same | History | 87 moments: 76 of history, 11 of legend |
| Wikimedia Commons | Photographs | 330 of the 493 cheeses and 20 of the 34 microbes have one that may be used. Each was looked at; a picture of a dish, of a packet or of another cheese is refused |
| Natural Earth 5.1.2 | Country outlines, with Crimea drawn as part of Ukraine | Public domain, pinned by SHA-256 in reMarkablePro-common |
| Eleven tables of foods, from ten countries (1.1.0) | What 100 g holds | 114 of the 493 cheeses have an entry of their own, 365 entries in all; 44 of them have entries in two tables or more. France's has the most entries, 76 |

Sources in the plan that were turned down are in Appendix A.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkFromage";
  its folder is `/home/root/xovi/exthome/appload/inkfromage`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace`
  directive to the sibling folder; a piece a second app needs moves there rather than being
  copied. The maps, the painter of filled shapes and the journal are the first of these.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from
  named versions of the sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on,
  commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. A share says what
  it is a share of.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | Photographs of cheese read well on the panel | The user, on the tablet | The first build shown on the tablet |
| A-2 | The world with every country filled draws within the 2 seconds of NFR-SPEED-001 | A timing run on the tablet | Before 1.0.0 |
| A-3 | The European register moves to a new address on 18 January 2027 | The files already held are pinned, so nothing in 1.0.0 waits on it | The next making of the data |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is
needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkFromage shall show a front page with one tile for each subject in that release; a tap on a
tile opens its subject.
Acceptance: 1.0.0 shows six tiles.

**FR-002 Kind of page** (Must, phase 1)
InkFromage shall show on every subject's page the word Sources, Measured or Schematic for what
is showing; the pages of tastings say Yours.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkFromage shall name on every subject's page the source of its figures, words and pictures with
their licence; a photograph also names its maker.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkFromage shall show the subject's
sources, their versions and licences, what they leave out and the day the registers were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkFromage shall write "not known" in its place.
Acceptance: a cheese with no ageing given shows "not known", never 0.

**FR-006 Bookmarks** (Must, phase 1)
InkFromage shall list the bookmarks, the latest first, offer "Keep this page" above them and a
cross on each that removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkFromage shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkFromage shall draw whatever is showing again in the
landscape layout for codes 1 and 2 and in the portrait layout for codes 0 and 3, keeping the
cheese, the choices, the part of the map and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new
layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkFromage starts, it shall show the front page. When the reader taps a subject's tile,
InkFromage shall show the page that subject opens on. Until it is closed, the choices made in
Cheeses and the part of the map stay as they were left.
Acceptance: choose goat's milk, go to the front page, open Cheeses: goat's milk is still chosen.

**FR-010 Corner menu** (Must, phase 1)
InkFromage shall offer in the shared corner menu: About these figures, About, Licence, Close
InkFromage and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkFromage shall describe each cheese, step, microbe and moment with whole sentences of its
source, unchanged, taken from a revision or a paper that is recorded.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkFromage shall show the Wikipedia article of what is
showing in the shared reader (its credits at the end) and keep it with its pictures.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkFromage shall say on the page whether
Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, InkFromage shall list the cheeses, countries,
steps and microbes that match: a word of the name starting with them or of another name it goes
by. Accents count for nothing.
Acceptance: "epoi" lists Époisses; "hellim" lists Halloumi; "danablu" lists Danish Blue.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkFromage shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one cheese, step, microbe or moment, InkFromage shall
open the shared notebook for it; everything written is listed from Bookmarks. A page about no
one of them offers no Notes.
Acceptance: a note on Stilton is there after a restart; the list of cheeses has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then InkFromage shall say so on the notebook's page and keep the ink
on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
InkFromage shall show everything in English but the names of cheeses, makers and microbes. If
Wikimedia's record of a map or a drawing in an article says that its words are in another
language, then InkFromage shall leave it out.
Acceptance: the country is Turkey and not Türkiye; no figure's words are in another language.

**FR-019 Cheese of the day** (Must, phase 1)
InkFromage shall show one cheese that has a photograph on the front page. It shall be the same
one all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same cheese on every start; no cheese comes twice before
each has come once.

### 3.2 Phase 1: Cheeses

**FR-020 The cheeses** (Must)
InkFromage shall show the cheeses in the order of their names, each with its photograph, name,
country and milk.
Acceptance: at least 480 cheeses from at least 70 countries.

**FR-021 A cheese with no photograph** (Must; the failure path of FR-020)
If no usable photograph of a cheese is held, then InkFromage shall show its name in the picture's
place with the words "no photograph", in the smallest places "none". It never shows a picture of another cheese.
Acceptance: a test finds either a licensed photograph or those words for every cheese.

**FR-022 Choosing** (Must)
When the reader taps Choose, InkFromage shall offer milk, texture, country, protected name and
the reader's own marks. Within one of them a cheese has to fit any of the choices made; between
them it has to fit all. The number that fit shows before the list is opened.
Acceptance: goat's or sheep's milk with France lists only French cheeses of either milk.

**FR-023 Nothing fits** (Must; the failure path of FR-022)
If no cheese fits, then InkFromage shall say so, keep the choices and offer to clear them.
Acceptance: buffalo's milk with Norway shows the words.

**FR-024 Not known is not a no** (Must)
If a source gives no milk or texture for a cheese, then InkFromage shall leave it out of a list
chosen by that; it shall say under the list how many were left out for that reason.
Acceptance: the count under a list by texture equals the cheeses with none given.

**FR-025 One cheese** (Must)
InkFromage shall show on a cheese's page its photograph, its words, its country and region, milk,
whether the milk is pasteurised, texture, ageing, fat, weight and protected names; the arrows go
to the cheeses before and after it. A related food says that it is one.
Acceptance: Roquefort says sheep's milk, at least 90 days and a protected name since 1996.

**FR-026 Every figure** (Must)
When the reader taps "All its figures", InkFromage shall list every figure held of the cheese,
each beside the source that gives it and the kind or size of the cheese it holds for.
Acceptance: Gorgonzola's large mild, large strong and small strong wheels each show their own weight
and ageing.

**FR-027 Two sources, two figures** (Must)
Where an official document and Wikipedia both give a figure, InkFromage shall show the official one
on the cheese's page and both on the page of all its figures.
Acceptance: Roquefort's ageing shows at least 90 days with 5 months beside it as Wikipedia's.

**FR-028 Ranges stay ranges** (Must)
Where a source gives a range, a least or a most, InkFromage shall say so; it shall write no single
value in its place.
Acceptance: Comté's weight shows 32 to 45 kg; its ageing shows at least 120 days.

**FR-029 A share of what** (Must)
InkFromage shall write "in dry matter" beside every fat that is a share of the dry matter. It shall
never set that beside a fat of the whole cheese in one row or one ranking.
Acceptance: a test finds no row that holds both.

**FR-030 Protected names** (Must)
InkFromage shall show for each protected name its register, its kind, its state, its date and its
file number; it shall say that a missing entry is no proof that a name is free. A name applied
for never reads as one that is registered.
Acceptance: Comté shows PDO in the European Union since 21 June 1996, PDO-FR-0116.

**FR-031 A name that differs** (Must)
Where the protected name is not the cheese's own, InkFromage shall write the protected name in full.
Acceptance: Cheddar shows West Country Farmhouse Cheddar as the name that is protected and never
says that Cheddar is.

**FR-032 Side by side** (Must)
When the reader taps Compare, InkFromage shall show two or three cheeses side by side in rows of one
order: country, milk, pasteurised, texture, ageing, fat in dry matter, weight, protected name.
Acceptance: Stilton, Roquefort and Gorgonzola in both layouts.

**FR-033 Sorted by a figure** (Must)
When the reader taps Sort and chooses ageing, fat in dry matter, weight or salt, InkFromage shall list
the cheeses by the least value their official document gives, each with a bar on a scale. The heading
shall say which end comes first and which figure sets the order; the page shall say that the order is
not a score for quality.
Acceptance: a cheese with no such figure stands in a count at the foot; by ageing the heading reads
"Longest first: the least time each has to age".

**FR-034 Marks** (Must)
InkFromage shall let the reader mark a cheese as one to try. A cheese counts as tasted only when a
tasting of it is recorded.
Acceptance: opening a cheese marks nothing; the mark is there after a restart.

**FR-035 A figure that cannot be right** (Must)
If a figure contradicts another in the same document or stands for the milk rather than the cheese,
then InkFromage shall leave it out.
Acceptance: Roquefort shows no 55 g of fat per 100 g beside its 52% in dry matter; Manchego shows no
fat of 6.5%, which is its milk's.

**FR-036 A figure for a part only** (Must)
Where an official figure holds for one grade or kind alone, InkFromage shall show it only on the
page of all the cheese's figures, with the name of that grade. It never ranks the cheese by it.
Acceptance: Grana Padano is not ranked by the 20 months of its Riserva.

### 3.3 Phase 1: Atlas

**FR-040 The world** (Must)
InkFromage shall draw a map of the world with each country filled by how many of the cheeses held
come from it, with the number on the largest groups; a drag moves it and two
buttons enlarge it in steps.
Acceptance: a tap on Italy opens Italy.

**FR-041 A count is not a harvest** (Must)
InkFromage shall say on the map that the numbers count the cheeses held; they are neither
all the cheeses of a country nor how much it makes.
Acceptance: inspection of the golden images.

**FR-042 One country** (Must)
InkFromage shall show a country's map with a mark for each cheese whose place a source names and
the list of all its cheeses, each of which a tap opens.
Acceptance: Greece's list holds Feta and Halloumi's does not stand there.

**FR-043 No place known** (Must; the failure path of FR-042)
If no source names one place for a cheese, as with a kind made in many places or one of a wide area,
then InkFromage shall list it with no mark on the map; it shall give it no place of its own making. A place that lies outside the cheese's own country gets no mark
either.
Acceptance: a test finds a source for every mark.

**FR-044 About where** (Must)
InkFromage shall say that a mark shows the region or town a cheese is named for or made in and is not
the address of a maker.
Acceptance: inspection of the golden images.

**FR-045 Countries in a list** (Must)
When the reader taps Countries, InkFromage shall list every country with its number of cheeses, so
that nothing can be reached by the map alone.
Acceptance: a test opens every country from the list.

**FR-046 The key to the numbers** (Must)
InkFromage shall say under a country's map, beside a number drawn as on the map, that a number shows
about where a cheese is from. Where cheeses share a number it shall say that those close together
do; where the map can go closer, that Closer may part them; where a cheese listed has no number, that
no one place there was found for it.
Acceptance: Germany on its widest map says all of these; at the closest no key names Closer.

**FR-047 Back to the world** (Must)
Where a country's map can go no wider, InkFromage shall show World map in the place of Wider; a tap
on it shall open the map of the world as it opens, with the line round Europe.
Acceptance: a test goes from the world to Germany, to its widest map and back.

### 3.4 Phase 1: How it is made

**FR-050 The path** (Must)
InkFromage shall show the making of cheese as a path from milk to a ripe cheese, with its branches
(stretching, blue veins, white rinds, washed rinds, eyes, whey); a tap on a step opens it.
Acceptance: each of the topics held has its place on the path or beside it.

**FR-051 One step** (Must)
InkFromage shall show for each step a drawing of its own marked Schematic, its words and cheeses that
show it, each of which a tap opens.
Acceptance: at least 18 steps; eyes leads to Emmental.

**FR-052 Measured beside drawn** (Must)
Where a published experiment gives values for a step, InkFromage shall draw them as a chart marked
Measured, with the cheese, the conditions and the paper; it joins the points and adds none.
Acceptance: the chart of eyes shows 4 ages from 1 to 48 days; no line passes either end.

**FR-053 No chart held** (Must; the failure path of FR-052)
If no measured values are held for a step, then InkFromage shall show the drawing and the words
alone. It shall draw no curve to fill the space.
Acceptance: a test finds a source for every point drawn.

**FR-054 Not a recipe** (Must)
InkFromage shall say in About these figures that these pages explain and do not teach how to make
cheese or judge whether one is safe.
Acceptance: the words are there.

### 3.5 Phase 1: Microbes

**FR-060 The microbes** (Must)
InkFromage shall list the bacteria, yeasts, moulds and mites of cheese by what they do in it.
Acceptance: at least 30, with the cheese mite among them.

**FR-061 One microbe** (Must)
InkFromage shall show a microbe's picture, its words, its group, its older names and cheeses its
source names, each of which a tap opens.
Acceptance: Penicillium roqueforti leads to Roquefort and Stilton.

**FR-062 A microbe with no picture** (Must; the failure path of FR-061)
If no usable picture of a microbe is held, then InkFromage shall draw the shape its kind has in the
picture's place and say under it that it is a drawing, not a picture of this one.
Acceptance: a test finds either a licensed picture or those words for every microbe.

### 3.6 Phase 1: History

**FR-070 Through time** (Must)
InkFromage shall list the moments of cheese's past in order, each with its date as its source writes
it; the reader may choose a part of the world.
Acceptance: "around 3,200 years old" stays as it is and is not turned into a year.

**FR-071 Legend is not history** (Must)
InkFromage shall mark a legend with the word Legend in the list and on its page; those with no date stand
after the rest.
Acceptance: the shepherd of Roquefort is marked; so is Cheshire in Domesday Book, which its own
source says is untrue.

**FR-072 One moment** (Must)
InkFromage shall show a moment's date, place, words and source; it leads to the cheese it is about
where one is held.
Acceptance: Roquefort's monopoly of 1411 leads to Roquefort.

### 3.7 Phase 1: Tastings

**FR-080 A tasting** (Must)
When the reader taps "I tasted this" on a cheese's page, InkFromage shall open a new tasting with
today's date and that cheese; the reader writes on it by hand with the shared pens and may give it
1 to 5.
Acceptance: two tastings of one cheese stay two; a tasting with no number shows "no rating".

**FR-081 A cheese that is not held** (Must)
When the reader taps "Another cheese", InkFromage shall open a tasting with a name the reader enters on
the keys or writes by hand.
Acceptance: the tasting stands in the list under that name or as "a cheese of yours".

**FR-082 The list of tastings** (Must)
InkFromage shall list the tastings, the latest first, each with its date, cheese, rating and the first
of its writing in small; it lists the cheeses to try beside them.
Acceptance: a tasting is there after a restart and after an update of the app.

**FR-083 Changing and deleting** (Must)
InkFromage shall let the reader change a tasting's date and rating. Before it deletes one it shall ask,
naming the cheese and the date.
Acceptance: No leaves everything as it was.

**FR-084 A tasting that cannot be saved** (Must; the failure path of FR-080)
If a tasting cannot be saved, then InkFromage shall say so on its page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-085 No tastings yet** (Must; the failure path of FR-082)
If there is no tasting, then InkFromage shall say how to record one.
Acceptance: a first start shows the words.

### 3.8 Phase 2

Each subject is drawn in both layouts for the user's approval before it is built. FR-002 to
FR-005 and FR-011 to FR-018 hold for each.

**FR-090 Passport** (Must)
When the reader taps Passport under Tastings, InkFromage shall count from the recorded tastings alone
the cheeses, countries and milks tasted, each beside the number the atlas holds; it shall fill the
countries tasted on the map and give each a stamp with the day of its first tasting. A cheese
of two countries or two milks counts for each; a cheese the atlas does not hold counts for none.
Acceptance: deleting the only tasting of a country empties it on the map and takes its stamp away.

**FR-091 The tastings can be copied** (Must)
When the reader taps the button that copies the tastings, InkFromage shall write them as one file in a
folder it names on the page: each with its cheese, date, rating and handwriting. Nothing is sent
anywhere. The button is there only while there is a tasting to copy.
Acceptance: the file opens in a web browser with no network; read back, it gives the same tastings.

**FR-092 What is in it** (Must)
Where a table of foods has an entry for a cheese, InkFromage shall show what 100 g of it holds: water,
fat, saturated fat, protein, carbohydrate, salt, sodium, calcium and energy, a column for each
entry under its table's country and the entry's own name. The digits are the table's. The page
says that an entry is the table's own food, not always the protected cheese.
Acceptance: Roquefort shows 41.9 g of water in France's table and 41.3 g in the United Kingdom's, in
two columns.

**FR-093 More of ripening** (Must)
InkFromage shall chart the sets of measured values not used in 1.0.0, by FR-052's rules, those found
for the six steps that had none among them: milk, rennet, whey cheese, cheddaring, pressing and blue
veins. A value its paper calls not detected or not measured is left out, never drawn as 0. Where a
paper finds no significant difference, the chart's title shall claim none.
Acceptance: each chart names its paper, its cheese and its conditions; each of the six steps has a
chart; the chart of cheddaring says that it counts bacteria, not acid.

**FR-094 Sorted within one table** (Must)
When the reader taps Sort cheeses on the page of what is in a cheese, InkFromage shall list the cheeses
of one table by water, fat, protein, salt or energy, with the words of FR-033. It shall never set the
values of two tables in one list nor sort a fat of the whole cheese with a fat in dry matter.
Acceptance: every value of a list comes from the table it names; the number of cheeses with a figure
stands at the foot.

**FR-095 Nothing tasted yet** (Must; the failure path of FR-090)
If there is no tasting of a cheese the atlas holds, then InkFromage shall show the passport empty and
say how a country gets its stamp.
Acceptance: a first start shows 0 of each number, no country filled and the words.

**FR-096 A copy that cannot be written** (Must; the failure path of FR-091)
If the file cannot be written, then InkFromage shall say so and leave the tastings as they were. If the
handwriting of a tasting cannot be read, then the page shall say how many are without it.
Acceptance: with the folder read-only, the words are shown and every tasting is still there.

**FR-097 A value that is not held** (Must; the failure path of FR-092)
If no table has an entry for a cheese, then InkFromage shall show no way to one. If an entry lacks a
value, then its place shall say "not given"; a trace shall say "a trace". InkFromage shall not
work salt out from sodium.
Acceptance: Roquefort's salt reads "not given" in the United Kingdom's column; Cabrales has no way to
a page of what is in it.

**FR-098 Which entries are taken** (Must)
InkFromage shall take an entry only where its name is the cheese's; it shall leave out those that are
smoked, flavoured, processed or made with less fat or salt than usual. A table that copies its value from
another in its own words gives no column of its own.
Acceptance: a test finds none of those words in the name of an entry, save where the cheese itself is
one by its own source, such as American cheese.

### 3.9 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files; tests over every way a source writes a figure |
| NFR-DIGITS-001 | No value shows more digits than its source gives | A test over every value shown |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme, as InkMatter's |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: lines differ in their dashes, a filled country carries a number or a pattern | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it lists every cheese or that a cheese bought today matches the figures here.
Both are said in About these figures.

### 3.10 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol through the shared module.

### 3.11 Data requirements

- **Cheeses:** its names, countries, places with their source, words, figures as each source
  writes them with their unit and what they hold for; protected names.
- **Steps:** words, the cheeses that show them, measured values with their paper.
- **Microbes:** the accepted name with its older ones, group, words and cheeses.
- **Moments:** the date as printed, a year to sort by, place, words, whether it is a legend.
- **Photographs:** each with its maker, its page and its licence.
- **State kept on the tablet:** tastings, cheeses to try, bookmarks, notes, the pens as last left,
  articles. They stay until the reader deletes them; no update removes them and there is no
  storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Wikipedia | CC BY-SA 4.0 | Figures, sentences and articles, each from a recorded revision |
| Wikidata | CC0 1.0 | Where the places lie; kinds |
| European Union register and Official Journal | CC BY 4.0 | Protected names; figures of the official documents |
| United Kingdom register | Open Government Licence v3.0 | Protected names |
| Japan's register | Public Data License 1.0 | Protected names |
| Papers in PubMed Central | CC BY, paper by paper | Measured values, sentences and pictures |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Natural Earth | Public domain | Country outlines |
| FoodData Central, United States: Foundation Foods and SR Legacy | CC0 1.0 | Composition |
| Ciqual, France; Frida, Denmark; Australian Food Composition Database; Matvaretabellen, Norway; Bundeslebensmittelschlüssel, Germany; Livsmedelsverket, Sweden | CC BY 4.0 | Composition |
| CoFID, United Kingdom | Open Government Licence v3.0 | Composition |
| Canadian Nutrient File | Open Government Licence, Canada | Composition |
| Swiss Food Composition Database | Its own terms: free use, commercial use among it, with the source named | Composition |

InkFromage is not connected with any of them and uses no emblem of theirs, the seals of protected
names among them.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. A cheese is under
the name English readers know it by, with its own name beside it. Find ignores accents.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a figure read as if it held for every
cheese of that name; FR-026 to FR-029 answer it. The next is a tasting lost; NFR-DATA-001 and FR-084
answer that.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Cream, mustard, burgundy and olive | Pure colours on white | Muted shades read as grey on this panel |
| Portrait first | Both layouts, following the tablet | As the other apps |
| Five destinations, one of them Discover | Six tiles on a front page with the cheese of the day | As the other apps |
| History as a later addition | In 1.0.0 | 87 moments are already sourced |
| Original descriptions | Sentences of the sources, unchanged | No text written by AI |
| Tastings typed, the pen if there is one | Written by hand, a typed name as the extra | The pen is what the tablet is for |
| Content packs, downloaded and installed | Built into the app | As InkMatter: nothing can be half installed |
| USDA through its API | Its published files beside nine other countries' tables | No key; each country measures its own cheeses in its own way |
| Filters by rind, family and region | Milk, texture, country, protected name, own marks | The sources give a rind for too few to choose by |
| Lines between related cheeses with a reason | Cheeses named by a step or a microbe lead to each other | A reason would have to be written by us |
| The registers of Switzerland, Georgia, India, Norway and Brazil | Not used | No licence that lets their lists be passed on was found |
| Charts of acidity in the vat while cheddaring, of moisture by the weight of the press and of firmness by warmth | Not drawn | No free measured values were found |

## Appendix B: Open questions

None for 1.0.0.

## Appendix C: Traceability

The test that fails when the requirement breaks. Paths are under `internal` unless they start
with `cmd` or `tests`; the golden images are those of `cmd/screenshot`:
`TestTheScreensMatchTheirGoldens`.

| Requirement | Test |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheSubjects`, `TestTheTileOfTheWorld`; `ui/app`: `TestTheCheesesOpen`, `TestTheHistoryOpen`, `TestThePathOpensItsSteps`, `TestTheMicrobesOpen`, `TestTheTastingsOpen`, `TestTheWorldOpen`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestTheFrontPageFits` |
| FR-002 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestEachSubjectsPage`, `TestAMomentOfAnotherSort`, `TestTheTastingsAreYours` |
| FR-003 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestEachSubjectsPage`, `TestAChartCreditedInItsNote`, `TestWhatStandsBehindTheSteps`; `domain/cited` of the shared module: `TestSources` |
| FR-004 | `cmd/packfromage`: `TestAGoodListPasses`, `TestTheFontsHaveEveryLetter`; `application`: `TestEveryCheese`, `TestAboutTheseFigures`, `TestWhatStandsBehindTheSteps`, `TestAroundTheMicrobes`, `TestTheTastingsAreYours`; `infrastructure/packed`: `TestTheListsAreClean`; `infrastructure/sources`: `TestTheCreditsNameEverySource` |
| FR-005 | `application`: `TestEveryCheese`, `TestHowNamesAreProtected`, `TestAroundTheHistory`, `TestAStepOfAnotherShape`, `TestAroundTheMicrobes`; `domain/cheeses`: `TestHowAFigureIsTold`; `tests/fit`: `TestEveryCheeseFits` |
| FR-006 | `application`: `TestNamesAndNotes`, `TestKeepingThem`, `TestBookmarks`, `TestAroundTheHistory`, `TestAroundTheMicrobes`, `TestAKeptMapIsMended`; `ui/app`: `TestBookmarks` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved`; `ui/app`: `TestBookmarks` |
| FR-008 | `application`: `TestWhereTheReaderIs`; `ui/app`: `TestTheCheesesOpen`, `TestTheCheesesAreChosen`, `TestOnACheese`, `TestSideBySide`, `TestTheHistoryOpen`, `TestThePathOpensItsSteps`, `TestTheMicrobesOpen`, `TestTheTastingsOpen`, `TestTheWorldOpen`; `tests/fit`: `TestTastingsFit` |
| FR-009 | `application`: `TestTheChoicesStay`, `TestOpensOnTheFrontPage`, `TestAMomentThatIsGone`, `TestAMicrobeThatIsGone`; `ui/app`: `TestBookmarks` |
| FR-010 | `ui/app`: `TestTheMenu`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-011 | `cmd/packfromage`: `TestAGoodListPasses`, `TestTheFontsHaveEveryLetter`; `infrastructure/packed`: `TestTheListsAreClean`, `TestTheStepsStandAlone`; `infrastructure/sources`: `TestEverythingBuiltInIsChecked`; the same of the shared module: `TestASentenceIsHeldToItsRevision` |
| FR-012 | `application`: `TestPagesWithNoArticle`; `ui/app`: `TestOnACheese` |
| FR-013 | `ui/app`: `TestOnACheese` |
| FR-014 | `application`: `TestFindingACheese`, `TestFindingAStep`, `TestFindingACountry`; `ui/app`: `TestFinding` |
| FR-015 | `application`: `TestNothingFound`, `TestAroundTheHistory`, `TestAroundTheMicrobes`; `ui/app`: `TestFinding` |
| FR-016 | `application`: `TestNamesAndNotes`, `TestFindingAStep` |
| FR-017 | the golden images |
| FR-018 | the golden images |
| FR-019 | `application`: `TestTheCheeseOfTheDay`, `TestEachHasItsDay`, `TestWhatIsToldOfTheDay`; `ui/app`: `TestTheDayOpensItsCheese`; `ui/layout`: `TestTheFrontPageIsThatOfTheDrawing`; `tests/fit`: `TestEveryCheeseOfTheDayFits` |
| FR-020 | `application`: `TestTheList`; `domain/cheeses`: `TestTheOrder`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `infrastructure/sources` of the shared module: `TestAPhotographIsMadeOfItsCopy`; `ui/app`: `TestTheCheesesOpen`; `tests/fit`: `TestTheListsFit` |
| FR-021 | `cmd/packfromage`: `TestAGoodListPasses`; `application`: `TestEveryCheese`, `TestTheList`; `infrastructure/packed`: `TestTheListsAreClean`, `TestWhatIsBuiltIn`; `infrastructure/sources` of the shared module: `TestAPhotographIsMadeOfItsCopy`; `tests/fit`: `TestTheListsFit` |
| FR-022 | `application`: `TestChoosing`, `TestChoosingByNameAndMark`, `TestTheCountriesOffered`; `domain/cheeses`: `TestSets`; `ui/app`: `TestTheCheesesAreChosen` |
| FR-023 | `application`: `TestNothingFits`; `ui/app`: `TestTheCheesesAreChosen`; `tests/fit`: `TestTheListsFit` |
| FR-024 | `application`: `TestNotKnownIsNotANo`; `tests/fit`: `TestTheListsFit` |
| FR-025 | `application`: `TestRoquefort`, `TestSeeAlso`, `TestTheArrows`; `tests/fit`: `TestEveryCheeseFits` |
| FR-026 | `cmd/packfromage`: `TestAGoodListPasses`; `application`: `TestGorgonzola`; `domain/cheeses`: `TestAnOfficialFigure`, `TestMoreThanAndLessThan`; `infrastructure/sources`: `TestEverythingBuiltInIsChecked`; the same of the shared module: `TestAPhraseIsHeldToItsDocument`; `ui/app`: `TestOnACheese`; `tests/fit`: `TestEveryCheeseFits` |
| FR-027 | `application`: `TestRoquefort`, `TestSideBySide`; `domain/cheeses`: `TestAnOfficialFigure`, `TestWhoseFigureItIs`, `TestMoreThanAndLessThan`; `tests/fit`: `TestEveryCheeseFits` |
| FR-028 | `application`: `TestComte`; `domain/cheeses`: `TestHowAFigureIsTold`; `tests/fit`: `TestEveryCheeseFits` |
| FR-029 | `application`: `TestRoquefort`, `TestEveryCheese`, `TestTheFatIsThatInDryMatter`, `TestWhatSharesAGraph`, `TestEachRankingFromEitherEnd`; `tests/fit`: `TestEveryCheeseFits` |
| FR-030 | `application`: `TestComte`, `TestHowNamesAreProtected`; `domain/cheeses`: `TestTheRegisters`; `tests/fit`: `TestEveryCheeseFits` |
| FR-031 | `application`: `TestAProtectedNameThatDiffers`, `TestHowNamesAreProtected`; `domain/cheeses`: `TestWhoseFigureItIs`, `TestTheRegisters`; `tests/fit`: `TestEveryCheeseFits` |
| FR-032 | `application`: `TestSideBySide`, `TestChangingThoseSideBySide`; `ui/app`: `TestOnACheese`, `TestSideBySide`; `tests/fit`: `TestSideBySideFits`, `TestTheLongestSideBySideFit`, `TestThePickingFits` |
| FR-033 | `application`: `TestTheRankingOpens`, `TestEachRankingFromEitherEnd`, `TestWhatIsNotRanked`; `domain/cheeses`: `TestWhatRanks`, `TestWhoseFigureItIs`; `ui/app`: `TestOnACheese`, `TestTheRanking`; `tests/fit`: `TestTheRankingsFit` |
| FR-034 | `application`: `TestWantingToTry`, `TestCheesesToTry`, `TestToTry`; `ui/app`: `TestOnACheese` |
| FR-035 | `application`: `TestRoquefort`, `TestTheFatOfMilk` |
| FR-036 | `application`: `TestGorgonzola`, `TestTheRankingOpens`; `domain/cheeses`: `TestAnOfficialFigure`, `TestWhatRanks`, `TestWhoseFigureItIs` |
| FR-040 | `application`: `TestTheWorld`, `TestMovingTheMap`, `TestAPartUnderTheWorld`; `infrastructure/packed`: `TestTheListsAreClean`, `TestTheCountriesHaveTheirCommonNames`; `ui/app`: `TestATapOnACountryOpensIt`, `TestTheMapMoves`; `ui/theme`: `TestTheTintsOfTheCountries`; `TestWhatLiesAtAPlace`, `TestTheOutlinesReadBack`, `TestCrimeaIsPartOfUkraine` and `TestANumberStandsInTheMiddle` in reMarkablePro-common; `tests/fit`: `TestTheWorldFits` |
| FR-041 | `application`: `TestACountIsNotAHarvest`; `tests/fit`: `TestTheWorldFits` |
| FR-042 | `application`: `TestACountry`, `TestEveryMarkHasASource`, `TestTappingACountrysMap`, `TestMovingACountrysMap`; `domain/places`: `TestTheMainPartOfALand`; `ui/app`: `TestACountrysPage`, `TestAMarkOfSeveral`; `tests/fit`: `TestEveryCountryFits` |
| FR-043 | `application`: `TestEveryMarkHasASource`, `TestNoPlaceKnown`; `tests/fit`: `TestEveryCountryFits` |
| FR-044 | `tests/fit`: `TestEveryCountryFits` |
| FR-045 | `application`: `TestTheCountriesInAList`; `ui/app`: `TestACountrysPage`; `tests/fit`: `TestEveryCountryFits` |
| FR-046 | `application`: `TestTheKeyToTheNumbers`; `tests/fit`: `TestEveryCountryFits` |
| FR-047 | `application`: `TestBackToTheWorld`; `ui/app`: `TestWiderThanACountry`; `tests/fit`: `TestTheMapStopsAtItsEnds` |
| FR-050 | `application`: `TestThePath`; `ui/app`: `TestThePathOpensItsSteps`; `tests/fit`: `TestMakingFit` |
| FR-051 | `application`: `TestEveryStep`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestAStepLeadsOn`; `tests/fit`: `TestMakingFit` |
| FR-052 | `application`: `TestAChartCreditedInItsNote`, `TestTheChartOfTheEyes`, `TestWhatSharesAGraph`, `TestAStepOfAnotherShape`; `domain/making`: `TestWhatIsPrinted`; `infrastructure/packed`: `TestTheStepsStandAlone`; `ui/app`: `TestAStepLeadsOn`; `tests/fit`: `TestMakingFit` |
| FR-053 | `application`: `TestEveryPointHasItsSource`; `tests/fit`: `TestMakingFit` |
| FR-054 | `application`: `TestWhatStandsBehindTheSteps` |
| FR-060 | `application`: `TestTheMicrobesByGroup`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheMicrobesOpen`; `ui/layout`: `TestPagesOfShelves`; `tests/fit`: `TestTheMicrobesFit` |
| FR-061 | `application`: `TestOneMicrobe`; `ui/app`: `TestWhereAMicrobeLeads`; `tests/fit`: `TestEveryMicrobeFits` |
| FR-062 | `application`: `TestAMicrobesPicture`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `tests/fit`: `TestEveryMicrobeFits` |
| FR-070 | `application`: `TestTheHistoryByPart`, `TestTheListAboutAMoment`; `infrastructure/packed`: `TestWhatIsBuiltIn`; `ui/app`: `TestTheHistoryOpen`; `tests/fit`: `TestTheHistoryFits` |
| FR-071 | `application`: `TestALegend` |
| FR-072 | `application`: `TestOneMoment`, `TestAMomentOfAnotherSort`; `ui/app`: `TestWhereAMomentLeads`; `ui/atlas` of the shared module: `TestReachesOnTheLine`; `tests/fit`: `TestEveryMomentFits` |
| FR-080 | `application`: `TestTasting`, `TestChangingATasting`, `TestTheWayToATasting`; `ui/app`: `TestTastingFromACheese`, `TestRecordingATasting`; `tests/fit`: `TestTheWayToATastingFits`, `TestEveryTastingFits` |
| FR-081 | `application`: `TestTheListOfTastings`, `TestTheWayToATasting`; `ui/app`: `TestTastingFromACheese`, `TestRecordingAnotherCheese`; `tests/fit`: `TestTheWayToATastingFits` |
| FR-082 | `application`: `TestTheListOfTastings`, `TestCountingTastings`, `TestToTry`; `ui/app`: `TestRecordingATasting`, `TestACheeseToTryOpens`; `tests/fit`: `TestTastingsFit` |
| FR-083 | `application`: `TestChangingATasting`, `TestDeletingATasting`; `ui/app`: `TestRecordingATasting`, `TestDeletingATasting`; `tests/fit`: `TestEveryTastingFits` |
| FR-084 | `application`: `TestTasting`, `TestATastingThatCannotBeKept`; `infrastructure/recorded`: `TestWhatIsRecordedIsKept`; `ui/app`: `TestATastingThatIsNotKept` |
| FR-085 | `application`: `TestNoTastings`; `tests/fit`: `TestTastingsFit` |
| FR-090 | `application`: `TestThePassport`, `TestStampsOfOneDay`, `TestThePassportsMap`, `TestTastingFromThePassport`; `ui/app`: `TestThePassportOpens`, `TestTheStampsTurn`; `tests/fit`: `TestThePassportFits` |
| FR-091 | `application`: `TestCopyingTheTastings`, `TestACopyIsNotKept`; `infrastructure/recorded`: `TestACopyOfTheTastings`; `ui/app`: `TestCopyingFromTheList`; `infrastructure/webcopy` of the shared module: `TestACopyStandsAlone`; `tests/fit`: `TestTheCopyFits` |
| FR-092 | `application`: `TestWhatIsInACheese`, `TestTheSharesOfEveryFood`; `domain/foods`: `TestAnAmount`; `ui/app`: `TestTheFoods`; `tests/fit`: `TestWhatIsInACheeseFits` |
| FR-093 | `application`: `TestEveryStep`, `TestEveryPointHasItsSource`, `TestAMeanWithItsRange`; `domain/making`: `TestWhatIsPrinted`; `tests/fit`: `TestMakingFit` |
| FR-094 | `application`: `TestRankedWithinOneTable`, `TestOneTableAlone`; `ui/app`: `TestTheFoods`; `tests/fit`: `TestTheRankingsOfTheTablesFit` |
| FR-095 | `application`: `TestAnEmptyPassport`; `ui/app`: `TestAnEmptyPassportLeadsToATasting`; `tests/fit`: `TestAnEmptyPassportFits` |
| FR-096 | `application`: `TestACopyThatFails`; `ui/app`: `TestCopyingFromTheList`; `tests/fit`: `TestTheCopyFits` |
| FR-097 | `application`: `TestWhatIsInACheese`, `TestFoodsOfFewWords` |
| FR-098 | `infrastructure/packed`: `TestTheFoodTables` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `infrastructure/packed`: `TestEveryCountryHasAnOutline` |
| NFR-DIGITS-001 | `domain/cheeses`: `TestHowAFigureIsTold` |
| NFR-COLOUR-001 | `ui/theme`: `TestOnlyPureHuesAndGreys` |
| NFR-COLOUR-002 | `ui/theme`: `TestTheTintsOfTheCountries` |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| NFR-LEGIBLE-001 | the golden images |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage` |
| NFR-LOG-001 | the `runtimelog` tests, in reMarkablePro-common |
