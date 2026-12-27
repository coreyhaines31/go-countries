package countries

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func alpha2Of(input string) string {
	c, err := Resolve(input)
	if err != nil {
		return "?"
	}
	return c.Alpha2
}

func TestResolve(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"United States", "USA", "US"},
		{"United States", "United States", "US"},
		{"United States", "United States of America", "US"},
		{"United States", "US", "US"},
		{"United States", "us", "US"},
		{"United States", "840", "US"},
		{"United States", "U.S.A.", "US"},
		{"United Kingdom", "UK", "GB"},
		{"United Kingdom", "GB", "GB"},
		{"United Kingdom", "GBR", "GB"},
		{"United Kingdom", "United Kingdom", "GB"},
		{"United Kingdom", "826", "GB"},
		{"case and whitespace", "  united STATES  ", "US"},
		{"case and whitespace", "\tgbr\n", "GB"},
		{"case and whitespace", "uNiTeD   kInGdOm", "GB"},
		{"numeric", "4", "AF"},
		{"numeric", "04", "AF"},
		{"numeric", "004", "AF"},
		{"numeric", "276", "DE"},
		{"numeric", "-4", "AF"},
		{"names", "Deutschland", "DE"},
		{"names", "Côte d’Ivoire", "CI"},
		{"names", "cote divoire", "CI"},
		{"names", "Ivory Coast", "CI"},
		{"names", "Bosnia & Herzegovina", "BA"},
		{"names", "bosnia and herzegovina", "BA"},
		{"names", "The Bahamas", "BS"},
		{"names", "Bahamas, The", "BS"},
		{"names", "Saint Lucia", "LC"},
		{"names", "St. Lucia", "LC"},
		{"names", "Åland Islands", "AX"},
		{"names", "Österreich", "AT"},
		{"names", "España", "ES"},
		{"names", "Holland", "NL"},
		{"names", "Great Britain", "GB"},
		{"names", "Guinea-Bissau", "GW"},
		{"names", "Türkiye", "TR"},
	}
	for _, tt := range tests {
		if got := alpha2Of(tt.input); got != tt.want {
			t.Errorf("%s: Resolve(%q) = %q, want %q", tt.name, tt.input, got, tt.want)
		}
	}
}

func TestResolveUnknown(t *testing.T) {
	for _, input := range []string{
		"Atlantis", "", "   ", "ZZ", "XK", "999", "1234", "0", "000",
		"United", "Unitd States", "SU", "YU", "Россия", "the", "U S A",
	} {
		_, err := Resolve(input)
		var uc *UnknownCountryError
		if !errors.As(err, &uc) {
			t.Errorf("Resolve(%q) error = %v, want *UnknownCountryError", input, err)
		}
	}
	if _, ok := Find("Atlantis"); ok {
		t.Error(`Find("Atlantis") found a country`)
	}
	if c, ok := Find("Germany"); !ok || c.Alpha2 != "DE" {
		t.Errorf(`Find("Germany") = %v, %v`, c, ok)
	}
}

func TestUnknownCountryKeepsTrimmedInput(t *testing.T) {
	tests := []struct{ input, want string }{
		{"  Narnia ", "Narnia"},
		{"\r\n\tNarnia\f", "Narnia"},
		// Only ASCII space, tab, line feed, carriage return and form feed are trimmed.
		{"\vNarnia", "\vNarnia"},
		{" Narnia　", " Narnia　"},
	}
	for _, tt := range tests {
		_, err := Resolve(tt.input)
		var uc *UnknownCountryError
		if !errors.As(err, &uc) || uc.Input != tt.want {
			t.Errorf("Resolve(%q) error = %#v, want input %q", tt.input, err, tt.want)
		}
	}
	_, err := Resolve(" Narnia ")
	if got, want := err.Error(), `unknown country: "Narnia"`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	// The message shows the input as written, without escaping.
	_, err = Resolve("Nar\"nia\v")
	if got, want := err.Error(), "unknown country: \"Nar\"nia\v\""; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestCountryRecord(t *testing.T) {
	de, err := Resolve("DE")
	if err != nil {
		t.Fatal(err)
	}
	if want := (Country{Alpha2: "DE", Alpha3: "DEU", Numeric: "276", Name: "Germany"}); de != want {
		t.Errorf("Resolve(DE) = %+v, want %+v", de, want)
	}
	af, err := Resolve("AFG")
	if err != nil || af.Numeric != "004" {
		t.Errorf("Resolve(AFG) = %+v, %v; want numeric 004", af, err)
	}
	ci, err := Resolve("CI")
	if err != nil || ci.Name != "Côte d’Ivoire" {
		t.Errorf("Resolve(CI) = %+v, %v", ci, err)
	}
}

func TestList(t *testing.T) {
	all := List()
	if len(all) != 249 || Count() != 249 {
		t.Fatalf("len(List()) = %d, Count() = %d, want 249", len(all), Count())
	}
	if all[0].Alpha2 != "AD" || all[248].Alpha2 != "ZW" {
		t.Errorf("first and last = %s, %s; want AD, ZW", all[0].Alpha2, all[248].Alpha2)
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].Alpha2 >= all[i].Alpha2 {
			t.Errorf("List not ordered at %d: %s >= %s", i, all[i-1].Alpha2, all[i].Alpha2)
		}
	}
	all[0].Name = "changed"
	if List()[0].Name != "Andorra" {
		t.Error("changing the slice List returned changed the table")
	}
}

func TestAliases(t *testing.T) {
	got := Aliases("GB")
	want := []string{"Britain", "Great Britain", "UK", "United Kingdom", "United Kingdom of Great Britain and Northern Ireland"}
	if !slices.Equal(got, want) {
		t.Errorf("Aliases(GB) = %q, want %q", got, want)
	}
	if got := Aliases("ZZ"); got == nil || len(got) != 0 {
		t.Errorf("Aliases(ZZ) = %#v, want empty", got)
	}
	// Aliases takes an alpha-2 code exactly as stored.
	if got := Aliases("gb"); len(got) != 0 {
		t.Errorf("Aliases(gb) = %q, want empty", got)
	}
}

func TestSubdivisions(t *testing.T) {
	us, err := Subdivisions("US")
	if err != nil {
		t.Fatal(err)
	}
	if len(us) != 51 || us[0].Code != "US-AK" {
		t.Fatalf("Subdivisions(US) has %d, first %v; want 51, US-AK", len(us), us[0])
	}
	dc := false
	for _, s := range us {
		if s.Country != "US" || !strings.HasPrefix(s.Code, "US-") {
			t.Errorf("Subdivisions(US) has %+v", s)
		}
		dc = dc || s.Code == "US-DC"
	}
	if !dc {
		t.Error("Subdivisions(US) is missing US-DC")
	}

	counts := map[string]int{
		"Canada": 13, "AU": 8, "Germany": 16, "UK": 221, "FR": 116, "IT": 126,
		"ES": 69, "MX": 32, "IN": 36, "BR": 27, "CN": 34, "JP": 47, "AQ": 0, "Puerto Rico": 0,
	}
	for country, want := range counts {
		subs, err := Subdivisions(country)
		if err != nil || len(subs) != want {
			t.Errorf("Subdivisions(%q) has %d, %v; want %d", country, len(subs), err, want)
		}
	}
	ca, _ := Subdivisions("Canada")
	if ca[0].Code != "CA-AB" {
		t.Errorf("first Canadian subdivision = %s, want CA-AB", ca[0].Code)
	}
	if aq, _ := Subdivisions("AQ"); aq == nil {
		t.Error("Subdivisions(AQ) = nil, want an empty slice")
	}

	_, err = Subdivisions("Atlantis")
	var uc *UnknownCountryError
	if !errors.As(err, &uc) || uc.Input != "Atlantis" {
		t.Errorf("Subdivisions(Atlantis) error = %v", err)
	}
}

func TestSubdivisionByCode(t *testing.T) {
	tests := []struct {
		code string
		want Subdivision
	}{
		{"US-CA", Subdivision{Code: "US-CA", Name: "California", Country: "US"}},
		{" us-ny ", Subdivision{Code: "US-NY", Name: "New York", Country: "US"}},
		{"DE-BY", Subdivision{Code: "DE-BY", Name: "Bavaria", Country: "DE"}},
		{"GB-ENG", Subdivision{Code: "GB-ENG", Name: "England", Country: "GB"}},
		{"GB-KEN", Subdivision{Code: "GB-KEN", Name: "Kent", Country: "GB", Parent: "GB-ENG"}},
	}
	for _, tt := range tests {
		got, err := SubdivisionByCode(tt.code)
		if err != nil || got != tt.want {
			t.Errorf("SubdivisionByCode(%q) = %+v, %v; want %+v", tt.code, got, err, tt.want)
		}
	}
}

func TestSubdivisionByCodeRejectsBadAndRetiredCodes(t *testing.T) {
	tests := []struct{ code, input, replacedBy, msg string }{
		{"US-ZZ", "US-ZZ", "", `unknown subdivision: "US-ZZ"`},
		{"California", "California", "", `unknown subdivision: "California"`},
		{"", "", "", `unknown subdivision: ""`},
		{" cn-11 ", "cn-11", "CN-BJ", `unknown subdivision: "cn-11" (retired; replaced by CN-BJ)`},
		{"US-PR", "US-PR", "PR", `unknown subdivision: "US-PR" (retired; replaced by PR)`},
		// Only ASCII letters are case-folded: U+017F (long s) uppercases to S in Unicode.
		{"uſ-ca", "uſ-ca", "", `unknown subdivision: "uſ-ca"`},
	}
	for _, tt := range tests {
		_, err := SubdivisionByCode(tt.code)
		var us *UnknownSubdivisionError
		if !errors.As(err, &us) || us.Input != tt.input || us.ReplacedBy != tt.replacedBy || err.Error() != tt.msg {
			t.Errorf("SubdivisionByCode(%q) error = %#v (%v)", tt.code, err, err)
		}
	}
}

func TestFindSubdivision(t *testing.T) {
	tests := []struct{ country, query, want string }{
		{"United States", "california", "US-CA"},
		{"US", "CA", "US-CA"},
		{"us", "us-tx", "US-TX"},
		{"US", " ny ", "US-NY"},
		{"Canada", "Québec", "CA-QC"},
		{"Canada", "quebec", "CA-QC"},
		{"Canada", "british columbia", "CA-BC"},
		{"Deutschland", "Baden-Württemberg", "DE-BW"},
		{"EE", "793", "EE-793"},
	}
	for _, tt := range tests {
		got, err := FindSubdivision(tt.country, tt.query)
		if err != nil || got.Code != tt.want {
			t.Errorf("FindSubdivision(%q, %q) = %+v, %v; want %s", tt.country, tt.query, got, err, tt.want)
		}
	}
	if s, _ := FindSubdivision("us", "us-tx"); s.Name != "Texas" {
		t.Errorf("FindSubdivision(us, us-tx).Name = %q", s.Name)
	}
}

func TestFindSubdivisionErrors(t *testing.T) {
	_, err := FindSubdivision("US", "Ontario")
	var us *UnknownSubdivisionError
	if !errors.As(err, &us) || us.Input != "Ontario" {
		t.Errorf("FindSubdivision(US, Ontario) error = %v", err)
	}
	// A full code is only matched within the given country.
	if _, err := FindSubdivision("US", "CA-QC"); !errors.As(err, &us) {
		t.Errorf("FindSubdivision(US, CA-QC) error = %v", err)
	}
	// A retired code is not reported as retired here.
	if _, err := FindSubdivision("CN", "11"); !errors.As(err, &us) || us.ReplacedBy != "" {
		t.Errorf("FindSubdivision(CN, 11) error = %v", err)
	}
	if _, err := FindSubdivision("US", "  "); !errors.As(err, &us) || us.Input != "" {
		t.Errorf("FindSubdivision(US, blank) error = %v", err)
	}

	_, err = FindSubdivision(" Atlantis ", "California")
	var uc *UnknownCountryError
	if !errors.As(err, &uc) || uc.Input != "Atlantis" {
		t.Errorf("FindSubdivision(Atlantis, California) error = %v", err)
	}

	_, err = FindSubdivision("Estonia", " Viljandi ")
	var amb *AmbiguousSubdivisionError
	if !errors.As(err, &amb) || amb.Input != "Viljandi" || amb.Codes != "EE-84 EE-897 EE-899" {
		t.Fatalf("FindSubdivision(Estonia, Viljandi) error = %#v", err)
	}
	if got, want := err.Error(), `"Viljandi" matches several subdivisions: EE-84 EE-897 EE-899; use a code`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct{ in, want string }{
		{"  Côte  d'Ivoire ", "cote divoire"},
		{"Côte d’Ivoire", "cote divoire"},
		{"U.S.A.", "usa"},
		{"Straße", "strasse"},
		{"Trinidad & Tobago", "trinidad and tobago"},
		{"The Gambia", "gambia"},
		{"the the gambia", "the gambia"},
		{"The", "the"},
		{"Guinea-Bissau", "guinea bissau"},
		{"Guinea–Bissau", "guinea bissau"},
		{"Россия", "Россия"},
		{"ÆØÅ æøå Œ ĳ ſ", "aeoa aeoa oe ij s"},
		{"2×3", "2 3"},
		{"a b　c", "a b　c"},
		{"Cocos (Keeling) Islands", "cocos keeling islands"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := Normalize(tt.in); got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
