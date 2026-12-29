# What each licence covers

InkFromage's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkFromage.

The files are in `internal/infrastructure/packed/data`.

## Cheeses, steps, microbes and history

`cheeses.json`, `making.json`, `microbes.json` and `past.json` hold figures and whole
sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** only what the app shows is kept; numbers are written one way and marks of
  reference are left out. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

Some sentences, measured values and pictures are from open papers, most of them in
[PubMed Central](https://pmc.ncbi.nlm.nih.gov), each under the Creative Commons Attribution
licence it was published with. The app names the paper with its licence beside what it gave;
About these figures lists them all.

## Protected names and their figures

- **European Union:** the register eAmbrosia and the documents published in the Official
  Journal, © European Union, under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Figures are picked out of the
  documents and written one way. The app names the document of each.
- **United Kingdom:** contains public sector information licensed under the
  [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/).

## Tables of foods

`foods.json` holds what 100 g of a cheese contains, from the tables of foods of ten countries.
[SOURCES.md](SOURCES.md) names each table with its address.

- **France** (Anses, Ciqual 2025), **Germany** (Max Rubner-Institut, German Nutrient Database 4.0),
  **Denmark** (National Food Institute, Technical University of Denmark, Frida 6.1), **Norway**
  (Norwegian Food Safety Authority, Matvaretabellen, 2026), **Sweden** (Swedish Food Agency, food
  composition database, 2026) and **Australia** (Food Standards Australia New Zealand, Australian
  Food Composition Database, Release 3): under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- **United Kingdom** (McCance and Widdowson's Composition of Foods Integrated Dataset, 2021):
  contains public sector information licensed under the
  [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/).
- **Canada** (Health Canada, Canadian Nutrient File, 2026): contains information licensed under the
  [Open Government Licence, Canada](https://open.canada.ca/en/open-government-licence-canada).
- **Switzerland** (Federal Food Safety and Veterinary Office, Swiss Food Composition Database 7.1):
  under [its own terms](https://naehrwertdaten.ch/en/downloads/), which allow free use, commercial
  use among it, with the source named.
- **United States** (U.S. Department of Agriculture, FoodData Central: Foundation Foods and SR
  Legacy): dedicated to the public domain under
  [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).
- **Changed here:** only the entries of these cheeses and some of their values are kept; the names
  of the foods are in English. The digits are the tables' own; the app rounds some where it shows
  them.

## Photographs

The folder `photographs` holds pictures from
[Wikimedia Commons](https://commons.wikimedia.org) and from open papers, each under its own
licence: CC0, CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence under the picture.
- **Changed here:** each is made smaller.

You may use each under its own licence alone, without the GPL.

## Places

The places of cheeses and the milk of some are from [Wikidata](https://www.wikidata.org), dedicated to the public
domain under [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). The outlines of
countries are from [Natural Earth](https://www.naturalearthdata.com), in the public domain, with
Crimea drawn as part of Ukraine. The
accepted names of microbes are from the NCBI Taxonomy, in the public domain.

InkFromage is not connected with any of these bodies and uses no emblem of theirs, the seals of
protected names among them.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
