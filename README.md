# go-countries

Go library and CLI for ISO 3166 countries and subdivisions: normalize names and codes, list states and provinces.

This is the Go version of [blood-countries](https://github.com/coreyhaines31/blood-countries), with the same data and behavior. There is also a Rust version, [rust-countries](https://github.com/coreyhaines31/rust-countries).

`go-countries` turns whatever a user typed ("USA", "United States", "us", "840", "Deutschland") into one ISO 3166-1 country, and lists or looks up the ISO 3166-2 subdivisions (states, provinces, regions) of a country. It is a package other Go code imports, plus a small `countries` command. Everything runs offline from tables embedded in the binary: no network calls, accounts, or analytics.

## Build

You need Go 1.24 or newer. There are no dependencies outside the Go standard library.

```sh
go test ./...
go build -o countries ./cmd/countries
```

Or install the command with `go install github.com/coreyhaines31/go-countries/cmd/countries@latest`.

The module has two packages: `countries/` is the library (import path `github.com/coreyhaines31/go-countries/countries`) and `cmd/countries/` is the command.

## Library

```sh
go get github.com/coreyhaines31/go-countries
```

```go
import "github.com/coreyhaines31/go-countries/countries"

us, err := countries.Resolve("United States of America") // err is a *countries.UnknownCountryError
// us.Alpha2 == "US", us.Alpha3 == "USA", us.Numeric == "840", us.Name == "United States"

gb, _ := countries.Resolve(" uk ")      // gb.Alpha2 == "GB"
_, ok := countries.Find("Atlantis")     // ok == false instead of an error

ca, err := countries.SubdivisionByCode("US-CA") // err is a *countries.UnknownSubdivisionError
// ca.Name == "California", ca.Country == "US", ca.Parent == ""

qc, err := countries.FindSubdivision("Canada", "Quebec") // by name, suffix "QC" or code "CA-QC"
subs, err := countries.Subdivisions("CA")                // len(subs) == 13
```

| Function | Returns |
|---|---|
| `Resolve(input) (Country, error)` | the country for a code, name, or alias; fails with `*UnknownCountryError` |
| `Find(input) (Country, bool)` | the same, reporting whether it matched |
| `List() []Country`, `Count() int` | all 249 countries, ordered by alpha-2 code |
| `Aliases(alpha2) []string` | the names `Resolve` accepts for a country |
| `Subdivisions(country) ([]Subdivision, error)` | a country's subdivisions, ordered by code; fails with `*UnknownCountryError` |
| `SubdivisionByCode(code) (Subdivision, error)` | one subdivision by ISO 3166-2 code; fails with `*UnknownSubdivisionError` |
| `FindSubdivision(country, query) (Subdivision, error)` | one subdivision by name or code within a country; fails with `*UnknownCountryError`, `*UnknownSubdivisionError` or `*AmbiguousSubdivisionError` |
| `Normalize(text) string` | the matching key described below |
| `DataVersion` | `"CLDR 49.1"` |

A `Country` has `Alpha2`, `Alpha3`, `Numeric` (three digits with leading zeros) and `Name` (the English short name). A `Subdivision` has `Code` ("US-CA"), `Country` ("US"), `Name`, and `Parent`, the code of the subdivision it sits inside ("GB-KEN" has parent "GB-ENG") or "" for a top-level one. Every error carries the trimmed `Input`; use `errors.As` to get it. `UnknownSubdivisionError.ReplacedBy` names the replacement for a retired code (CN-11 is now CN-BJ, US-PR is now the country PR), and `AmbiguousSubdivisionError.Codes` lists the matches, separated by spaces, when one country has two subdivisions with the same name.

### How input is matched

`Resolve` never guesses. It answers only for an exact code or an exact name after normalization, and fails otherwise ("Unitd States" and "United" both fail).

1. The input is normalized: surrounding whitespace is dropped and ASCII letters are lowercased. Latin letters with accents from U+00C0 to U+017F fold to ASCII ("Côte d’Ivoire" matches "cote divoire", "ß" matches "ss", "Ø" matches "o"). Periods and apostrophes, straight or curly, are removed ("U.S.A." is "usa"). "&" reads as "and", and other punctuation such as hyphens, commas, and parentheses separates words. Runs of spaces collapse, and a leading "the" is dropped ("The Bahamas" matches "Bahamas"). Other scripts, such as Greek or Cyrillic, are kept unchanged and are not case-folded.
2. One to three digits match the numeric code, so "4", "04" and "004" are Afghanistan.
3. Two or three letters match the alpha-2 or alpha-3 code.
4. Anything else, and codes that match nothing (such as "UK"), are looked up in the name table: the CLDR English name and its CLDR short and variant forms, "Saint" for every "St.", and a short list of extra names written for this project (such as "United States of America", "Great Britain", "Holland", and endonyms like "Deutschland", "España", "Österreich"). The extras are in `EXTRA_NAMES` in `tools/gen_data.py`.

Subdivision codes are matched case-insensitively after trimming. Subdivision names in `FindSubdivision` are matched with the same normalization.

## CLI

```sh
countries resolve "United States"      # US	USA	840	United States
countries resolve USA --json           # {"alpha2":"US","alpha3":"USA","numeric":"840","name":"United States"}
countries info DE                      # record, aliases, and subdivision count
countries subdivisions US              # US-AK	Alaska ... (51 lines)
countries subdivision US-CA            # code, name, country, parent
countries subdivision Canada Quebec    # by name within a country
countries list --json                  # all 249 countries as a JSON array
countries --help
```

Text output is tab-separated, one record per line; `--json` prints one JSON value. Multi-word names can be quoted or passed as separate words. The exit status is 0 when found, 1 when the input matches nothing (a message goes to stderr, or `{"error":"unknown_country","input":"..."}` to stdout with `--json`), and 2 for bad usage such as an unknown command or option.

`sh tools/smoke.sh` builds the command and checks these examples.

## Data source and license

The tables in `countries/data/` are generated from **Unicode CLDR 49.1** (tag `release-49-1`, December 2026), which is distributed under the **Unicode License v3**, a permissive license that allows redistribution. `countries/data/DATA-LICENSE` keeps the license text and records which CLDR files are used. No ISO 3166 standard text is copied; the codes and English names come from CLDR.

- Countries: CLDR's regular two-letter regions with alpha-3 and numeric codes from `supplementalData.xml`, and English names from `main/en.xml`. CLDR regions that have no ISO 3166-1 assignment of their own are left out: Ascension (AC), Clipperton (CP), Sark (CQ), Diego Garcia (DG), Ceuta and Melilla (EA), Canary Islands (IC), Tristan da Cunha (TA), and Kosovo (XK, a user-assigned code). That leaves 249 countries.
- Subdivisions: the 5,027 regular codes in CLDR's `validity/subdivision.xml`, with English names from `subdivisions/en.xml` and parents from `supplemental/subdivisions.xml`. Retired codes and their replacements come from `supplementalMetadata.xml`.

The tables are plain tab-separated files (`countries.tsv`, `names.tsv`, `fold.tsv`, `subdivisions.tsv`, `subdivision_aliases.tsv`) embedded with `go:embed`; a test checks that the embedded copy matches the files. They hold the same records as the blood-countries tables.

To regenerate the tables (maintainers only; builds and tests never use the network):

```sh
sh tools/fetch-cldr.sh /tmp/cldr
python3 -I tools/gen_data.py /tmp/cldr
```

The generator, the extra names, and the accent-folding table are part of this project and are MIT licensed.

## Coverage and limits of v1

- **Subdivision coverage:** 200 of the 249 countries have subdivisions, 5,027 in all, including the US (50 states plus DC), Canada (13), Australia (8), Germany (16), the United Kingdom (221: England, Scotland, Wales, Northern Ireland and the council areas under them), France (116), Italy (126), Spain (69), Mexico (32), India (36), Brazil (27), China (34), and Japan (47). The 49 with none are mostly small territories, such as Hong Kong, Puerto Rico, the Faroe Islands, Gibraltar, and Antarctica; CLDR lists US territories like Puerto Rico and Guam as countries of their own, not as US subdivisions.
- Subdivisions are returned for every level CLDR has, so a country with nested levels (the UK, France, Spain, Italy) mixes regions and the provinces or counties inside them. Use `Parent` to tell them apart.
- Only English names, plus a few Latin-script endonyms. There are no official long names ("Federal Republic of Germany" is accepted as an alias but not returned as a field), no translations, and no fuzzy matching.
- Non-Latin input is compared as written, without case folding or Unicode normalization.
- Historic country codes (such as SU or YU) are not accepted.
- The data is a snapshot of CLDR 49.1 embedded in the binary; it changes only when the tables are regenerated.

## License

MIT, Copyright (c) 2026 Corey Haines; see `LICENSE`. The bundled CLDR data keeps its Unicode License v3; see `countries/data/DATA-LICENSE`.

## Other Go base libraries

- [go-currency](https://github.com/coreyhaines31/go-currency): looks up ISO 4217 currencies and their minor units, and rounds and formats an amount for a locale
- [go-language-tags](https://github.com/coreyhaines31/go-language-tags): parses and canonicalizes BCP 47 language tags and reports the language and script
- [go-units](https://github.com/coreyhaines31/go-units): converts and formats length, mass, volume, temperature, and data sizes
- [go-holidays](https://github.com/coreyhaines31/go-holidays): checks public holidays and business days for a country and adds a number of business days
- [go-recurrence](https://github.com/coreyhaines31/go-recurrence): parses an iCalendar RRULE and lists the dates it produces
- [go-file-types](https://github.com/coreyhaines31/go-file-types): identifies a file from its leading bytes and extension and returns the MIME type
- [go-slugs](https://github.com/coreyhaines31/go-slugs): turns a title into a URL slug, including accents and non-Latin scripts
- [go-cron](https://github.com/coreyhaines31/go-cron): parses a cron expression and returns the next run times
- [go-test-data](https://github.com/coreyhaines31/go-test-data): generates fake names, emails, addresses, and dates from a seed
