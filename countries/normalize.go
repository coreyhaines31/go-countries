package countries

import "strings"

// Normalize returns the matching key for a country or subdivision name.
//
// ASCII letters are lowercased. Letters from U+00C0 to U+017F (Latin-1 and
// Latin Extended-A) fold to ASCII, so "Côte d'Ivoire" matches "cote divoire"
// and "ß" matches "ss". Periods and apostrophes are dropped ("U.S.A." is
// "usa"), "&" reads as "and", and other punctuation and whitespace separate
// words. Runs of spaces collapse, and a leading "the" is dropped. Other
// characters, such as Greek or Cyrillic letters, are kept unchanged.
func Normalize(text string) string {
	var raw strings.Builder
	for _, c := range text {
		switch {
		case c >= 'A' && c <= 'Z':
			raw.WriteRune(c + 'a' - 'A')
		case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
			raw.WriteRune(c)
		case c == '&':
			raw.WriteString(" and ")
		case c == '.', c == '\'', c == '‘', c == '’', c == 'ʼ':
			// dropped
		case c < 0xC0, c >= 0x2010 && c <= 0x2015:
			raw.WriteByte(' ')
		case c < 0x180:
			raw.WriteString(foldTable[c-0xC0])
		default:
			raw.WriteRune(c)
		}
	}
	var out strings.Builder
	for _, w := range strings.Split(raw.String(), " ") {
		if w != "" {
			if out.Len() > 0 {
				out.WriteByte(' ')
			}
			out.WriteString(w)
		}
	}
	return strings.TrimPrefix(out.String(), "the ")
}

// trim removes surrounding spaces, tabs, line feeds, carriage returns and
// form feeds.
func trim(s string) string {
	return strings.Trim(s, " \t\n\r\f")
}

// asciiUpper uppercases ASCII letters and leaves every other byte unchanged.
func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - ('a' - 'A')
		}
	}
	return string(b)
}
