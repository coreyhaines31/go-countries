package countries

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestEmbeddedDataMatchesFiles checks that the tables compiled into the
// package are the data files in countries/data, byte for byte.
func TestEmbeddedDataMatchesFiles(t *testing.T) {
	files, err := filepath.Glob("data/*.tsv")
	if err != nil || len(files) != 5 {
		t.Fatalf("data/*.tsv = %v, %v; want 5 files", files, err)
	}
	for _, f := range files {
		disk, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		embedded, err := dataFS.ReadFile(filepath.ToSlash(f))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(disk, embedded) {
			t.Errorf("embedded %s differs from the file on disk", f)
		}
	}
}

func TestDataTables(t *testing.T) {
	if len(countryTable) != 249 || len(nameTable) != 335 || len(subdivisionTable) != 5027 || len(subdivisionAlias) != 136 {
		t.Fatalf("tables have %d countries, %d names, %d subdivisions, %d aliases; want 249, 335, 5027, 136",
			len(countryTable), len(nameTable), len(subdivisionTable), len(subdivisionAlias))
	}
	if len(countrySubdivRows) != 200 {
		t.Errorf("%d countries have subdivisions, want 200", len(countrySubdivRows))
	}
	for i, n := range nameTable {
		if i > 0 && nameTable[i-1].key >= n.key {
			t.Errorf("names.tsv not ordered by key at %q", n.key)
		}
		if got := Normalize(n.text); got != n.key {
			t.Errorf("names.tsv key %q, but Normalize(%q) = %q", n.key, n.text, got)
		}
		if _, ok := countryIndex[n.alpha2]; !ok {
			t.Errorf("names.tsv %q names unknown country %s", n.text, n.alpha2)
		}
	}
	for i, s := range subdivisionTable {
		if i > 0 && subdivisionTable[i-1].Code >= s.Code {
			t.Errorf("subdivisions.tsv not ordered by code at %s", s.Code)
		}
		if _, ok := countryIndex[s.Country]; !ok || s.Code[:3] != s.Country+"-" {
			t.Errorf("subdivision %s has country %s", s.Code, s.Country)
		}
		if _, ok := subdivisionIndex[s.Parent]; s.Parent != "" && !ok {
			t.Errorf("subdivision %s has unknown parent %s", s.Code, s.Parent)
		}
	}
	for code, repl := range subdivisionAlias {
		if _, ok := subdivisionIndex[code]; ok {
			t.Errorf("retired code %s is also a current code", code)
		}
		for _, r := range bytes.Fields([]byte(repl)) {
			_, isSub := subdivisionIndex[string(r)]
			_, isCountry := countryIndex[string(r)]
			if !isSub && !(isCountry && len(r) == 2) {
				t.Errorf("retired code %s has replacement %s that resolves to nothing", code, r)
			}
		}
	}
}
