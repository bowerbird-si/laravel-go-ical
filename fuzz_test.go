package ical_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-ical"
)

func FuzzTextValueAndFolding(f *testing.F) {
	f.Add("")
	f.Add("Simple summary")
	f.Add("Line1\r\nATTENDEE:mailto:evil@example.com")
	f.Add("a\\nb;c,d\x00\x07\x1f\x7f")
	f.Add(strings.Repeat("😀", 30))
	f.Add(strings.Repeat("A", 73) + "€XYZ")

	f.Fuzz(func(t *testing.T, input string) {
		escaped := ical.NewTextValue(input).String()
		if strings.ContainsAny(escaped, "\r\n\x00") {
			t.Fatalf("TextValue produced raw CR/LF/NUL for %q: %q", input, escaped)
		}
		cl, err := ical.NewContentLine("SUMMARY:" + escaped)
		if err != nil {
			t.Fatalf("NewContentLine rejected TextValue output: %v", err)
		}
		folded := cl.String()
		if !strings.HasSuffix(folded, ical.LineSeparator) {
			t.Fatalf("folded line missing CRLF terminator")
		}
		lines := strings.Split(strings.TrimSuffix(folded, ical.LineSeparator), ical.LineSeparator)
		for i, line := range lines {
			if len(line) > ical.MaxLineOctets {
				t.Fatalf("line %d exceeds %d octets: %d", i, ical.MaxLineOctets, len(line))
			}
			if utf8.ValidString(input) && !utf8.ValidString(line) {
				t.Fatalf("valid UTF-8 input split across line %d", i)
			}
		}
	})
}

func FuzzEmailAndURI(f *testing.F) {
	f.Add("user@example.com")
	f.Add("https://example.org/event")
	f.Add("user@example.com\r\nINJECT:1")
	f.Add(`https://example.com/"quote`)

	f.Fuzz(func(t *testing.T, input string) {
		if e, err := ical.NewEmailAddress(input); err == nil {
			if strings.ContainsAny(e.String(), "\r\n\x00\"") {
				t.Fatalf("NewEmailAddress accepted unsafe chars: %q", e.String())
			}
		}
		if u, err := ical.NewURI(input); err == nil {
			if strings.ContainsAny(u.String(), "\r\n\x00\"") {
				t.Fatalf("NewURI accepted unsafe chars: %q", u.String())
			}
		}
	})
}

func FuzzParseDuration(f *testing.F) {
	f.Add("P1D")
	f.Add("-PT15M")
	f.Add("P1MT10H")
	f.Add("PT0S")
	f.Add("bad")

	f.Fuzz(func(t *testing.T, input string) {
		if d, err := ical.ParseDuration(input); err == nil {
			out := ical.NewDurationValue(d).String()
			if out == "" || strings.ContainsAny(out, "\r\n\x00") {
				t.Fatalf("invalid DurationValue output %q for %q", out, input)
			}
		}
	})
}
