// Package countries resolves ISO 3166-1 countries from codes and names, and
// lists and looks up their ISO 3166-2 subdivisions.
//
// Everything runs offline from Unicode CLDR 49.1 tables embedded in the
// package; see DataVersion.
package countries

import "strings"

// Country is one ISO 3166-1 country or territory.
type Country struct {
	// Alpha2 is the two-letter code, such as "US".
	Alpha2 string `json:"alpha2"`
	// Alpha3 is the three-letter code, such as "USA".
	Alpha3 string `json:"alpha3"`
	// Numeric is the three-digit numeric code with leading zeros, such as "840" or "004".
	Numeric string `json:"numeric"`
	// Name is the English short name from CLDR, such as "United States".
	Name string `json:"name"`
}

// Subdivision is one ISO 3166-2 subdivision, such as a state, province, or region.
type Subdivision struct {
	// Code is the full code, such as "US-CA".
	Code string `json:"code"`
	// Name is the English name from CLDR, such as "California".
	Name string `json:"name"`
	// Country is the country's alpha-2 code, such as "US".
	Country string `json:"country"`
	// Parent is the code of the subdivision this one sits inside, or "" for a top-level one.
	Parent string `json:"parent"`
}

// UnknownCountryError reports that no country matches the input.
type UnknownCountryError struct {
	// Input is the input with surrounding whitespace removed.
	Input string
}

func (e *UnknownCountryError) Error() string {
	return `unknown country: "` + e.Input + `"`
}

// UnknownSubdivisionError reports that no subdivision matches the input.
type UnknownSubdivisionError struct {
	// Input is the input with surrounding whitespace removed.
	Input string
	// ReplacedBy lists the codes that replaced a retired code, separated by
	// spaces, or is "".
	ReplacedBy string
}

func (e *UnknownSubdivisionError) Error() string {
	if e.ReplacedBy == "" {
		return `unknown subdivision: "` + e.Input + `"`
	}
	return `unknown subdivision: "` + e.Input + `" (retired; replaced by ` + e.ReplacedBy + ")"
}

// AmbiguousSubdivisionError reports that more than one subdivision of the
// country has the queried name.
type AmbiguousSubdivisionError struct {
	// Input is the input with surrounding whitespace removed.
	Input string
	// Codes lists the matching codes, separated by spaces.
	Codes string
}

func (e *AmbiguousSubdivisionError) Error() string {
	return `"` + e.Input + `" matches several subdivisions: ` + e.Codes + "; use a code"
}

// Count returns the number of countries in the table.
func Count() int {
	return len(countryTable)
}

// List returns every country, ordered by alpha-2 code.
func List() []Country {
	return append([]Country(nil), countryTable...)
}

// Resolve returns the country for an alpha-2, alpha-3 or numeric code, or an
// English name or alias. It never guesses: the input must be an exact code or
// an exact name after Normalize. It fails with *UnknownCountryError.
func Resolve(input string) (Country, error) {
	key := Normalize(input)
	if key != "" {
		if isDigits(key) && len(key) <= 3 {
			if i, ok := countryIndex[strings.Repeat("0", 3-len(key))+key]; ok {
				return countryTable[i], nil
			}
		} else if isLetters(key) && (len(key) == 2 || len(key) == 3) {
			if i, ok := countryIndex[asciiUpper(key)]; ok {
				return countryTable[i], nil
			}
		}
		if code, ok := nameIndex[key]; ok {
			return countryTable[countryIndex[code]], nil
		}
	}
	return Country{}, &UnknownCountryError{Input: trim(input)}
}

// Find is like Resolve, but reports whether a country matched instead of
// returning an error.
func Find(input string) (Country, bool) {
	c, err := Resolve(input)
	return c, err == nil
}

// Aliases returns the English names and aliases Resolve accepts for a
// country, given its alpha-2 code, ordered by their normalized form.
func Aliases(alpha2 string) []string {
	out := []string{}
	for _, n := range nameTable {
		if n.alpha2 == alpha2 {
			out = append(out, n.text)
		}
	}
	return out
}

// Subdivisions returns the subdivisions of a country, ordered by code.
// country is anything Resolve accepts. A country without subdivisions in the
// data gives an empty slice. It fails with *UnknownCountryError.
func Subdivisions(country string) ([]Subdivision, error) {
	c, err := Resolve(country)
	if err != nil {
		return nil, err
	}
	rows := countrySubdivRows[c.Alpha2]
	out := make([]Subdivision, len(rows))
	for i, r := range rows {
		out[i] = subdivisionTable[r]
	}
	return out, nil
}

// SubdivisionByCode returns the subdivision with an ISO 3166-2 code such as
// "US-CA". ASCII case and surrounding whitespace are ignored. It fails with
// *UnknownSubdivisionError; for a retired code, its ReplacedBy names the
// codes that replaced it.
func SubdivisionByCode(code string) (Subdivision, error) {
	want := asciiUpper(trim(code))
	if i, ok := subdivisionIndex[want]; ok {
		return subdivisionTable[i], nil
	}
	return Subdivision{}, &UnknownSubdivisionError{Input: trim(code), ReplacedBy: subdivisionAlias[want]}
}

// FindSubdivision finds a subdivision of country by its code suffix ("CA"),
// full code ("US-CA") or English name ("California"). country is anything
// Resolve accepts, and names match after Normalize. It fails with
// *UnknownCountryError, *UnknownSubdivisionError or
// *AmbiguousSubdivisionError.
func FindSubdivision(country, query string) (Subdivision, error) {
	c, err := Resolve(country)
	if err != nil {
		return Subdivision{}, err
	}
	full := asciiUpper(trim(query))
	if !strings.HasPrefix(full, c.Alpha2+"-") {
		full = c.Alpha2 + "-" + full
	}
	key := Normalize(query)
	var hits []string
	var hit Subdivision
	for _, r := range countrySubdivRows[c.Alpha2] {
		s := subdivisionTable[r]
		if s.Code == full {
			return s, nil
		}
		if key != "" && Normalize(s.Name) == key {
			hits = append(hits, s.Code)
			hit = s
		}
	}
	switch len(hits) {
	case 0:
		return Subdivision{}, &UnknownSubdivisionError{Input: trim(query)}
	case 1:
		return hit, nil
	default:
		return Subdivision{}, &AmbiguousSubdivisionError{Input: trim(query), Codes: strings.Join(hits, " ")}
	}
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isLetters(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'a' || s[i] > 'z' {
			return false
		}
	}
	return true
}
