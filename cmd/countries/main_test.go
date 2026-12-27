package main

import (
	"errors"
	"strings"
	"testing"
)

// runCLI runs the tool and returns its exit status, stdout and stderr.
func runCLI(args ...string) (int, string, string) {
	var stdout, stderr strings.Builder
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"resolve prints a tab-separated record", []string{"resolve", "United", "States"}, 0,
			"US\tUSA\t840\tUnited States\n", ""},
		{"resolve --json prints a JSON object", []string{"resolve", "USA", "--json"}, 0,
			`{"alpha2":"US","alpha3":"USA","numeric":"840","name":"United States"}` + "\n", ""},
		{"JSON keeps & and non-ASCII as written", []string{"--json", "resolve", "CI"}, 0,
			`{"alpha2":"CI","alpha3":"CIV","numeric":"384","name":"Côte d’Ivoire"}` + "\n", ""},
		{"negative-looking numbers are words", []string{"resolve", "-4"}, 0,
			"AF\tAFG\t004\tAfghanistan\n", ""},
		{"info", []string{"info", "GB"}, 0,
			"alpha2:       GB\nalpha3:       GBR\nnumeric:      826\nname:         United Kingdom\n" +
				"aliases:      Britain, Great Britain, UK, United Kingdom, United Kingdom of Great Britain and Northern Ireland\n" +
				"subdivisions: 221\n", ""},
		{"info --json", []string{"info", "AQ", "--json"}, 0,
			`{"alpha2":"AQ","alpha3":"ATA","numeric":"010","name":"Antarctica","aliases":["Antarctica"],"subdivision_count":0}` + "\n", ""},
		{"subdivisions --json", []string{"subdivisions", "AQ", "--json"}, 0,
			`{"country":"AQ","count":0,"subdivisions":[]}` + "\n", ""},
		{"subdivisions of a country without any", []string{"subdivisions", "Antarctica"}, 0, "", ""},
		{"subdivision by code --json", []string{"subdivision", "US-CA", "--json"}, 0,
			`{"code":"US-CA","name":"California","country":"US","parent":""}` + "\n", ""},
		{"subdivision with a parent", []string{"subdivision", "gb-ken"}, 0,
			"code:    GB-KEN\nname:    Kent\ncountry: GB\nparent:  GB-ENG\n", ""},
		{"subdivision by name", []string{"subdivision", "Canada", "british", "columbia"}, 0,
			"code:    CA-BC\nname:    British Columbia\ncountry: CA\n", ""},
		{"version", []string{"--version"}, 0, "countries 0.1.0 (CLDR 49.1)\n", ""},
		{"version --json", []string{"--version", "--json"}, 0, `{"version":"0.1.0","data":"CLDR 49.1"}` + "\n", ""},

		{"unknown country", []string{"resolve", "Atlantis"}, 1, "", "countries: unknown country: \"Atlantis\"\n"},
		{"unknown country keeps the trimmed input as written", []string{"resolve", " At\"lan\vtis "}, 1, "",
			"countries: unknown country: \"At\"lan\vtis\"\n"},
		{"unknown country --json", []string{"info", "Narnia", "--json"}, 1, `{"error":"unknown_country","input":"Narnia"}` + "\n", ""},
		{"unknown subdivision", []string{"subdivision", "US-ZZ"}, 1, "", "countries: unknown subdivision: \"US-ZZ\"\n"},
		{"subdivisions of an unknown country", []string{"subdivisions", "Narnia"}, 1, "", "countries: unknown country: \"Narnia\"\n"},
		{"subdivision in an unknown country", []string{"subdivision", "ZZ", "CA", "--json"}, 1,
			`{"error":"unknown_country","input":"ZZ"}` + "\n", ""},
		{"retired subdivision", []string{"subdivision", "CN-11"}, 1, "",
			"countries: unknown subdivision: \"CN-11\" (retired; replaced by CN-BJ)\n"},
		{"retired subdivision --json", []string{"subdivision", "US-PR", "--json"}, 1,
			`{"error":"unknown_subdivision","input":"US-PR","replaced_by":"PR"}` + "\n", ""},
		{"ambiguous subdivision", []string{"subdivision", "EE", "Tartu"}, 1, "",
			"countries: \"Tartu\" matches several subdivisions: EE-793 EE-796; use a code\n"},
		{"ambiguous subdivision --json", []string{"subdivision", "EE", "Tartu", "--json"}, 1,
			`{"error":"ambiguous_subdivision","input":"Tartu","codes":"EE-793 EE-796"}` + "\n", ""},
		{"JSON error escapes the input", []string{"resolve", "a\"b\\c\nd\t", "--json"}, 1,
			`{"error":"unknown_country","input":"a\"b\\c\nd"}` + "\n", ""},

		{"no arguments", nil, 2, "", "countries: missing command\nRun `countries --help` for usage.\n"},
		{"unknown command", []string{"frobnicate"}, 2, "", "countries: unknown command: frobnicate\nRun `countries --help` for usage.\n"},
		{"resolve without a country", []string{"resolve"}, 2, "", "countries: resolve needs a country\nRun `countries --help` for usage.\n"},
		{"blank country", []string{"info", " "}, 2, "", "countries: info needs a country\nRun `countries --help` for usage.\n"},
		{"subdivisions without a country", []string{"subdivisions", "--json"}, 2, "",
			"countries: subdivisions needs a country\nRun `countries --help` for usage.\n"},
		{"subdivision without a code", []string{"subdivision"}, 2, "",
			"countries: subdivision needs a code, or a country and a name\nRun `countries --help` for usage.\n"},
		{"list with arguments", []string{"list", "extra"}, 2, "", "countries: list takes no arguments\nRun `countries --help` for usage.\n"},
		{"unknown option", []string{"--nope"}, 2, "", "countries: unknown option: --nope\nRun `countries --help` for usage.\n"},
		{"unknown option before help", []string{"--help", "--"}, 2, "", "countries: unknown option: --\nRun `countries --help` for usage.\n"},
	}
	for _, tt := range tests {
		code, stdout, stderr := runCLI(tt.args...)
		if code != tt.code || stdout != tt.stdout || stderr != tt.stderr {
			t.Errorf("%s: run(%q) = %d, stdout %q, stderr %q; want %d, %q, %q",
				tt.name, tt.args, code, stdout, stderr, tt.code, tt.stdout, tt.stderr)
		}
	}
}

func TestInfo(t *testing.T) {
	code, out, _ := runCLI("info", "DE")
	if code != 0 || !strings.Contains(out, "name:         Germany\n") || !strings.Contains(out, "Deutschland") ||
		!strings.Contains(out, "subdivisions: 16\n") {
		t.Errorf("info DE = %d, %q", code, out)
	}
}

func TestSubdivisionsPrintsOneLinePerSubdivision(t *testing.T) {
	code, out, _ := runCLI("subdivisions", "US")
	if code != 0 || strings.Count(out, "\n") != 51 || !strings.HasPrefix(out, "US-AK\tAlaska\n") {
		t.Errorf("subdivisions US = %d, %d lines, starts %q", code, strings.Count(out, "\n"), out[:min(len(out), 20)])
	}
	_, out, _ = runCLI("subdivisions", "GB")
	if !strings.Contains(out, "\nGB-KEN\tKent\tGB-ENG\n") {
		t.Error("subdivisions GB has no line with Kent and its parent")
	}
}

func TestList(t *testing.T) {
	code, out, _ := runCLI("list")
	if code != 0 || strings.Count(out, "\n") != 249 || !strings.HasPrefix(out, "AD\tAND\t020\tAndorra\n") {
		t.Errorf("list = %d, %d lines", code, strings.Count(out, "\n"))
	}
	code, out, _ = runCLI("list", "--json")
	if code != 0 || !strings.HasPrefix(out, `[{"alpha2":"AD","alpha3":"AND","numeric":"020","name":"Andorra"},{"alpha2":"AE"`) ||
		!strings.HasSuffix(out, `"name":"Zimbabwe"}]`+"\n") || strings.Count(out, `"alpha2"`) != 249 {
		t.Errorf("list --json = %d, %q...", code, out[:min(len(out), 80)])
	}
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}, {"resolve", "US", "--help"}, {"--version", "-h"}} {
		code, out, stderr := runCLI(args...)
		if code != 0 || out != usage || stderr != "" {
			t.Errorf("run(%q) = %d, %q, %q; want the usage text", args, code, out, stderr)
		}
	}
	if !strings.Contains(usage, "countries subdivision <code>") || strings.HasSuffix(usage, "\n") {
		t.Error("usage text changed")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("no space left on device") }

func TestStdoutFailureExits1(t *testing.T) {
	var stderr strings.Builder
	if code := run([]string{"list"}, failingWriter{}, &stderr); code != 1 {
		t.Errorf("list with a failing stdout = %d, want 1", code)
	}
	if code := run([]string{"frobnicate"}, failingWriter{}, &stderr); code != 2 {
		t.Errorf("bad usage with a failing stdout = %d, want 2", code)
	}
}

func TestQuote(t *testing.T) {
	tests := []struct{ in, want string }{
		{"a\"b\\c\nd", `"a\"b\\c\nd"`},
		{"\t", `"\u0009"`},
		{"\x1f\x7f", `"\u001f` + "\x7f" + `"`},
		{"Bosnia & Herzegovina <x>", `"Bosnia & Herzegovina <x>"`},
		{"Åland", `"Åland"`},
	}
	for _, tt := range tests {
		if got := quote(tt.in); got != tt.want {
			t.Errorf("quote(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestValidUTF8(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Côte", "Côte"},
		{"\xffUS", "�US"},
		{"X\xe2\x82", "X�"},       // truncated sequence: one replacement
		{"X\xf0\x9f\x98Y", "X�Y"}, // truncated four-byte sequence
		{"X\xed\xa0\x80", "X���"}, // surrogate: one per byte
		{"\xf4\x90\x80\x80", "����"},
		{"\xc0\xafZ", "��Z"},
		{"\x80\xbf", "��"},
	}
	for _, tt := range tests {
		if got := validUTF8(tt.in); got != tt.want {
			t.Errorf("validUTF8(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
