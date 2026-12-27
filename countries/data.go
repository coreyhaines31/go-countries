package countries

import (
	"embed"
	"fmt"
	"strconv"
	"strings"
)

// DataVersion is the CLDR release the tables come from.
const DataVersion = "CLDR 49.1"

//go:embed data/*.tsv
var dataFS embed.FS

// nameKey is a normalized name and the country it names.
type nameKey struct {
	key, alpha2, text string
}

var (
	countryTable      []Country            // ordered by alpha-2 code
	countryIndex      map[string]int       // alpha-2, alpha-3 and numeric code to countryTable index
	nameTable         []nameKey            // ordered by key
	nameIndex         map[string]string    // key to alpha-2 code
	foldTable         [0x180 - 0xC0]string // ASCII folds for U+00C0 to U+017F
	subdivisionTable  []Subdivision        // ordered by code
	subdivisionIndex  map[string]int       // code to subdivisionTable index
	subdivisionAlias  map[string]string    // retired code to its replacements
	countrySubdivRows map[string][]int     // alpha-2 code to subdivisionTable indexes
)

func init() {
	for _, r := range readTSV("countries.tsv", 4) {
		countryTable = append(countryTable, Country{Alpha2: r[0], Alpha3: r[1], Numeric: r[2], Name: r[3]})
	}
	countryIndex = make(map[string]int, 3*len(countryTable))
	for i, c := range countryTable {
		countryIndex[c.Alpha2] = i
		countryIndex[c.Alpha3] = i
		countryIndex[c.Numeric] = i
	}

	nameIndex = make(map[string]string)
	for _, r := range readTSV("names.tsv", 3) {
		nameTable = append(nameTable, nameKey{key: r[0], alpha2: r[1], text: r[2]})
		nameIndex[r[0]] = r[1]
	}

	rows := readTSV("fold.tsv", 2)
	if len(rows) != len(foldTable) {
		panic(fmt.Sprintf("countries: fold.tsv has %d rows, want %d", len(rows), len(foldTable)))
	}
	for i, r := range rows {
		cp, err := strconv.ParseUint(r[0], 16, 32)
		if err != nil || cp != uint64(0xC0+i) {
			panic(fmt.Sprintf("countries: fold.tsv row %d has code point %q", i+1, r[0]))
		}
		foldTable[i] = r[1]
	}

	subdivisionIndex = make(map[string]int)
	countrySubdivRows = make(map[string][]int)
	for i, r := range readTSV("subdivisions.tsv", 4) {
		s := Subdivision{Code: r[0], Country: r[1], Name: r[2], Parent: r[3]}
		subdivisionTable = append(subdivisionTable, s)
		subdivisionIndex[s.Code] = i
		countrySubdivRows[s.Country] = append(countrySubdivRows[s.Country], i)
	}

	subdivisionAlias = make(map[string]string)
	for _, r := range readTSV("subdivision_aliases.tsv", 2) {
		subdivisionAlias[r[0]] = r[1]
	}
}

// readTSV returns the rows of an embedded data file after its header line.
// Every row must have exactly cols fields.
func readTSV(name string, cols int) [][]string {
	b, err := dataFS.ReadFile("data/" + name)
	if err != nil {
		panic("countries: " + err.Error())
	}
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	rows := make([][]string, 0, len(lines)-1)
	for i, line := range lines[1:] {
		f := strings.Split(line, "\t")
		if len(f) != cols {
			panic(fmt.Sprintf("countries: %s line %d has %d fields, want %d", name, i+2, len(f), cols))
		}
		rows = append(rows, f)
	}
	return rows
}
