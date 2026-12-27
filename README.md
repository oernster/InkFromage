# InkFromage

![The front page in landscape: the cheese of the day beside the ways into the app](cmd/screenshot/testdata/inkfromage-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](cmd/screenshot/testdata/inkfromage-front-portrait.png).
The others are [a page of the cheeses](cmd/screenshot/testdata/inkfromage-cheeses-landscape.png),
[a cheese's official figures](cmd/screenshot/testdata/inkfromage-cheese-figures-landscape.png),
[three side by side](cmd/screenshot/testdata/inkfromage-compare-landscape.png),
[the longest aged first](cmd/screenshot/testdata/inkfromage-ranked-landscape.png),
[the atlas](cmd/screenshot/testdata/inkfromage-world-landscape.png),
[one country](cmd/screenshot/testdata/inkfromage-country-landscape.png),
[the steps](cmd/screenshot/testdata/inkfromage-steps-landscape.png),
[one step with its measurements](cmd/screenshot/testdata/inkfromage-step-landscape.png),
[the history](cmd/screenshot/testdata/inkfromage-history-landscape.png),
[a legend, marked as one](cmd/screenshot/testdata/inkfromage-moment-legend-landscape.png),
[a microbe](cmd/screenshot/testdata/inkfromage-microbe-landscape.png),
[what is in a cheese](cmd/screenshot/testdata/inkfromage-inside-landscape.png),
[the passport](cmd/screenshot/testdata/inkfromage-passport-landscape.png) and
[a tasting by hand](cmd/screenshot/testdata/inkfromage-tasting-landscape.png). Grey boxes in them
stand where the app shows photographs.*

Explore the world of cheese on the reMarkable Paper Pro.
Its words, figures and photographs are built in, so it needs no network.

> **Commercial licences available.** InkFromage is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the figures, the photographs and
> Wikipedia's words keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes cheese and wants to know where it comes from.

## Who it is not for

- An unmodified tablet.
- Anyone who wants recipes, prices or shops.
- Anyone who needs to know whether a cheese is safe or good for them to eat: it cannot say.
- Anyone who wants handwriting turned into typed text: tastings and notes stay as ink.

## What it does

- **Cheeses:** 493 from 74 countries, each with its country, milk, words from Wikipedia, with a
  photograph where one may be used. Choose them by milk, texture, country or protected name.
- **Official figures:** ageing, weight, size and fat from the published rules of protected
  names, each with its source.
- **What is in it:** water, fat, protein, salt, calcium and energy in 100 g of 114 of the cheeses,
  as the tables of foods of ten countries give them, never mixed into one.
- **Side by side and sorted:** put two or three cheeses next to each other or sort those with a
  figure by it. The order is that of the figure; it is no score for quality.
- **Atlas:** how many of these cheeses each country has, on a map that can be dragged and
  brought closer.
- **How it is made:** the steps from milk to a ripe wheel, each with charts of values measured in
  published experiments.
- **Microbes:** the moulds, bacteria, yeasts and mites that turn milk into flavour.
- **History:** the known past of cheese; a legend is marked as one.
- **Tastings:** record what you ate, when and how good it was, in your own handwriting. Mark the
  cheeses you want to try.
- **Passport:** the countries, cheeses and milks you have tasted, on a map with a stamp for each
  country.
- **A copy of your tastings** as one file on the tablet, handwriting too, that opens in any web
  browser. The app sends it nowhere.
- **Cheese of the day** on the front page.
- **Find** any of them by name, accents or not: "epoi", "hellim" or "danablu".
- **Notes by hand** about any one cheese, step, microbe or moment.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured or Schematic; for your
tastings it is Yours. What no source gives is written "not known". The numbers on the map count the cheeses in
this app; they do not say how much a country makes. About these figures, in the corner menu,
gives the sources and what they leave out.

It asks for no account and uses no AI. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Cheeses, steps, microbes and history | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision |
| Official figures | the registers of protected names of the [European Union](https://ec.europa.eu/agriculture/eambrosia/geographical-indications-register/), the [United Kingdom](https://www.gov.uk/protected-food-drink-names) and Japan |
| Measured values | open papers on cheese, each named on its page |
| What is in a cheese | the tables of foods of ten countries; [SOURCES.md](SOURCES.md) names each |
| Milk and places | [Wikidata](https://www.wikidata.org) where the other sources are silent |
| Photographs | [Wikimedia Commons](https://commons.wikimedia.org); [SOURCES.md](SOURCES.md) names each maker |
| Outlines of countries | [Natural Earth](https://www.naturalearthdata.com) |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

1. Back up your documents first: turning on developer mode erases the tablet.
   [Keep your documents](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#before-you-start-keep-your-documents)
   shows how to back them up and restore them afterwards.
2. Prepare the tablet with
   [SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md):
   developer mode, SSH, then xovi and AppLoad.
3. Clone this repository and run its build and deploy scripts. The shared module
   is fetched beside it automatically the first time.

With Go 1.26 installed and the tablet prepared:

```powershell
git clone https://github.com/oernster/InkFromage.git
```

```powershell
Set-Location InkFromage
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

On macOS and Linux:

```sh
git clone https://github.com/oernster/InkFromage.git
cd InkFromage
./build.sh
./deploy.sh <tablet address>
```

Then start InkFromage from AppLoad. After a reMarkable software update, AppLoad
does not come back until xovi is set up again:
[After a reMarkable software update](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update)
gives the steps.

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Supporting the project

InkFromage is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkFromage" width="120"></a>

## Licence

© Oliver Ernster. InkFromage's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The figures, the words and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
