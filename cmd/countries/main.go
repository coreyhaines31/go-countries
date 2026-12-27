// Command countries looks up ISO 3166 countries and subdivisions.
//
// Run "countries --help" for usage. The exit status is 0 when found, 1 when
// the input matches nothing, and 2 for bad usage.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/coreyhaines31/go-countries/countries"
)

// usage is printed without a trailing newline, like the Blood version.
const usage = `countries: look up ISO 3166 countries and subdivisions (data: Unicode CLDR)

Usage:
  countries resolve <country>                 the country for a code, name or alias
  countries info <country>                    the country record, its aliases and subdivision count
  countries list                              every country
  countries subdivisions <country>            the country's ISO 3166-2 subdivisions
  countries subdivision <code>                one subdivision by code, such as US-CA
  countries subdivision <country> <name>      one subdivision by name or code within a country

Options:
  --json       print JSON instead of text
  -h, --help   print this help
  --version    print the version and data version

A <country> is an alpha-2, alpha-3 or numeric code or an English name; quote
names with spaces or pass them as several words. Exit status: 0 found,
1 not found, 2 bad usage.`

const version = "0.1.0"

// Exit statuses.
const (
	found      = 0
	notFound   = 1
	usageError = 2
)

func main() {
	args := make([]string, len(os.Args)-1)
	for i, a := range os.Args[1:] {
		args[i] = validUTF8(a)
	}
	os.Exit(run(args, os.Stdout, os.Stderr))
}

// cli holds the output streams and the --json flag for one run.
type cli struct {
	stdout, stderr io.Writer
	json           bool
}

// run runs the tool on args (without the program name) and returns its exit status.
func run(args []string, stdout, stderr io.Writer) int {
	c := &cli{stdout: stdout, stderr: stderr}
	help, showVersion := false, false
	var words []string
	for _, a := range args {
		switch {
		case a == "--json":
			c.json = true
		case a == "-h" || a == "--help":
			help = true
		case a == "--version":
			showVersion = true
		case strings.HasPrefix(a, "-") && len(a) > 1 && !isNumber(a):
			return c.usageError("unknown option: " + a)
		default:
			words = append(words, a)
		}
	}
	if help || (len(words) > 0 && words[0] == "help") {
		return c.emit(usage)
	}
	if showVersion {
		if c.json {
			return c.emit(`{"version":` + quote(version) + `,"data":` + quote(countries.DataVersion) + "}\n")
		}
		return c.emit("countries " + version + " (" + countries.DataVersion + ")\n")
	}
	if len(words) == 0 {
		return c.usageError("missing command")
	}
	cmd, rest := words[0], strings.Join(words[1:], " ")
	switch cmd {
	case "resolve", "info":
		if isBlank(rest) {
			return c.usageError(cmd + " needs a country")
		}
		country, err := countries.Resolve(rest)
		if err != nil {
			return c.lookupError(err)
		}
		if cmd == "info" {
			return c.info(country)
		}
		if c.json {
			return c.emit(countryJSON(country) + "\n")
		}
		return c.emit(countryLine(country) + "\n")

	case "list":
		if len(words) > 1 {
			return c.usageError("list takes no arguments")
		}
		var b strings.Builder
		if c.json {
			b.WriteString("[")
		}
		for i, country := range countries.List() {
			if c.json {
				if i > 0 {
					b.WriteString(",")
				}
				b.WriteString(countryJSON(country))
			} else {
				b.WriteString(countryLine(country) + "\n")
			}
		}
		if c.json {
			b.WriteString("]\n")
		}
		return c.emit(b.String())

	case "subdivisions":
		if isBlank(rest) {
			return c.usageError("subdivisions needs a country")
		}
		country, err := countries.Resolve(rest)
		if err != nil {
			return c.lookupError(err)
		}
		subs, _ := countries.Subdivisions(country.Alpha2)
		var b strings.Builder
		if c.json {
			fmt.Fprintf(&b, `{"country":%s,"count":%d,"subdivisions":[`, quote(country.Alpha2), len(subs))
			for i, s := range subs {
				if i > 0 {
					b.WriteString(",")
				}
				b.WriteString(subdivisionJSON(s))
			}
			b.WriteString("]}\n")
		} else {
			for _, s := range subs {
				b.WriteString(subdivisionLine(s) + "\n")
			}
		}
		return c.emit(b.String())

	case "subdivision":
		if len(words) < 2 {
			return c.usageError("subdivision needs a code, or a country and a name")
		}
		var s countries.Subdivision
		var err error
		if len(words) == 2 {
			s, err = countries.SubdivisionByCode(words[1])
		} else {
			s, err = countries.FindSubdivision(words[1], strings.Join(words[2:], " "))
		}
		if err != nil {
			return c.lookupError(err)
		}
		if c.json {
			return c.emit(subdivisionJSON(s) + "\n")
		}
		return c.emit(subdivisionDetail(s))
	}
	return c.usageError("unknown command: " + cmd)
}

func (c *cli) info(country countries.Country) int {
	names := countries.Aliases(country.Alpha2)
	subs, _ := countries.Subdivisions(country.Alpha2)
	if c.json {
		quoted := make([]string, len(names))
		for i, n := range names {
			quoted[i] = quote(n)
		}
		return c.emit(fmt.Sprintf(`{"alpha2":%s,"alpha3":%s,"numeric":%s,"name":%s,"aliases":[%s],"subdivision_count":%d}`+"\n",
			quote(country.Alpha2), quote(country.Alpha3), quote(country.Numeric), quote(country.Name),
			strings.Join(quoted, ","), len(subs)))
	}
	return c.emit(fmt.Sprintf("alpha2:       %s\nalpha3:       %s\nnumeric:      %s\nname:         %s\naliases:      %s\nsubdivisions: %d\n",
		country.Alpha2, country.Alpha3, country.Numeric, country.Name, strings.Join(names, ", "), len(subs)))
}

// lookupError reports a failed lookup, on stderr or as JSON on stdout, and
// returns the not-found exit status.
func (c *cli) lookupError(err error) int {
	var (
		uc  *countries.UnknownCountryError
		us  *countries.UnknownSubdivisionError
		amb *countries.AmbiguousSubdivisionError
	)
	if c.json {
		switch {
		case errors.As(err, &uc):
			c.emit(`{"error":"unknown_country","input":` + quote(uc.Input) + "}\n")
		case errors.As(err, &us):
			out := `{"error":"unknown_subdivision","input":` + quote(us.Input)
			if us.ReplacedBy != "" {
				out += `,"replaced_by":` + quote(us.ReplacedBy)
			}
			c.emit(out + "}\n")
		case errors.As(err, &amb):
			c.emit(`{"error":"ambiguous_subdivision","input":` + quote(amb.Input) + `,"codes":` + quote(amb.Codes) + "}\n")
		}
	} else {
		fmt.Fprintf(c.stderr, "countries: %v\n", err)
	}
	return notFound
}

func (c *cli) usageError(msg string) int {
	fmt.Fprintf(c.stderr, "countries: %s\nRun `countries --help` for usage.\n", msg)
	return usageError
}

// emit writes s to stdout and returns 0, or 1 if stdout fails.
func (c *cli) emit(s string) int {
	if _, err := io.WriteString(c.stdout, s); err != nil {
		return notFound
	}
	return found
}

func countryLine(c countries.Country) string {
	return c.Alpha2 + "\t" + c.Alpha3 + "\t" + c.Numeric + "\t" + c.Name
}

func countryJSON(c countries.Country) string {
	return `{"alpha2":` + quote(c.Alpha2) + `,"alpha3":` + quote(c.Alpha3) +
		`,"numeric":` + quote(c.Numeric) + `,"name":` + quote(c.Name) + "}"
}

func subdivisionLine(s countries.Subdivision) string {
	if s.Parent == "" {
		return s.Code + "\t" + s.Name
	}
	return s.Code + "\t" + s.Name + "\t" + s.Parent
}

func subdivisionDetail(s countries.Subdivision) string {
	out := "code:    " + s.Code + "\nname:    " + s.Name + "\ncountry: " + s.Country + "\n"
	if s.Parent != "" {
		out += "parent:  " + s.Parent + "\n"
	}
	return out
}

func subdivisionJSON(s countries.Subdivision) string {
	return `{"code":` + quote(s.Code) + `,"name":` + quote(s.Name) +
		`,"country":` + quote(s.Country) + `,"parent":` + quote(s.Parent) + "}"
}

// isBlank reports whether s has nothing but spaces, tabs, line feeds,
// carriage returns and form feeds.
func isBlank(s string) bool {
	return strings.Trim(s, " \t\n\r\f") == ""
}

// isNumber reports whether s is "-" followed by one or more digits, so that
// negative-looking numbers are words, not options.
func isNumber(s string) bool {
	if len(s) < 2 {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// quote returns s as a JSON string literal. Unlike encoding/json it leaves
// "&", "<", ">" and non-ASCII text as written, and writes every control
// character other than a line feed as \u00XX.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\n':
			b.WriteString(`\n`)
		case c < 0x20:
			b.WriteString(`\u00`)
			b.WriteString(strconv.FormatUint(uint64(c)>>4, 16))
			b.WriteString(strconv.FormatUint(uint64(c)&15, 16))
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// validUTF8 replaces each maximal ill-formed subsequence in s with U+FFFD,
// as the Blood runtime does for command-line arguments.
func validUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r != utf8.RuneError || n > 1 {
			b.WriteString(s[i : i+n])
			i += n
			continue
		}
		b.WriteRune(utf8.RuneError)
		i += illFormedLen(s[i:])
	}
	return b.String()
}

// illFormedLen returns the length of the maximal ill-formed prefix of s: the
// longest prefix that starts a well-formed UTF-8 sequence but does not
// complete one, or 1 (Unicode 15, section 3.9, "U+FFFD Substitution of
// Maximal Subparts").
func illFormedLen(s string) int {
	lead := s[0]
	var need int
	lo, hi := byte(0x80), byte(0xBF) // allowed range for the second byte
	switch {
	case lead >= 0xC2 && lead <= 0xDF:
		need = 1
	case lead == 0xE0:
		need, lo = 2, 0xA0
	case lead == 0xED:
		need, hi = 2, 0x9F
	case lead >= 0xE1 && lead <= 0xEF:
		need = 2
	case lead == 0xF0:
		need, lo = 3, 0x90
	case lead == 0xF4:
		need, hi = 3, 0x8F
	case lead >= 0xF1 && lead <= 0xF3:
		need = 3
	default:
		return 1
	}
	n := 1
	for ; n <= need && n < len(s); n++ {
		c := s[n]
		if n == 1 && (c < lo || c > hi) || n > 1 && (c < 0x80 || c > 0xBF) {
			break
		}
	}
	return n
}
