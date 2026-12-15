package ical_test

import (
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-ical"
)

func TestCRLFAndPropertyInjectionBlocked(t *testing.T) {
	t.Run("raw content line rejects CR LF and NUL", func(t *testing.T) {
		for _, payload := range []string{
			"SUMMARY:ok\r\nATTENDEE:mailto:evil@example.com",
			"SUMMARY:ok\nATTENDEE:mailto:evil@example.com",
			"SUMMARY:ok\rATTENDEE:mailto:evil@example.com",
			"SUMMARY:ok\x00evil",
		} {
			if _, err := ical.NewContentLine(payload); !errors.Is(err, ical.ErrInvalidContentLine) {
				t.Errorf("NewContentLine(%q) = %v, want ErrInvalidContentLine", payload, err)
			}
		}
	})

	t.Run("component property and parameter names reject delimiters and CRLF", func(t *testing.T) {
		for _, badName := range []string{
			"",
			"VEVENT\r\nBEGIN:VTODO",
			"SUMMARY:INJECTED",
			"SUMMARY;PARAM=1",
			"PARAM=VALUE",
			"BAD NAME",
			"BAD\x00NAME",
		} {
			if _, err := ical.NewComponent(badName, nil, nil); !errors.Is(err, ical.ErrInvalidIdentifier) {
				t.Errorf("NewComponent(%q) = %v, want ErrInvalidIdentifier", badName, err)
			}
			if _, err := ical.NewProperty(badName, ical.NewTextValue("v")); !errors.Is(err, ical.ErrInvalidIdentifier) {
				t.Errorf("NewProperty(%q) = %v, want ErrInvalidIdentifier", badName, err)
			}
			if _, err := ical.NewParameter(badName, ical.NewTextValue("v")); !errors.Is(err, ical.ErrInvalidIdentifier) {
				t.Errorf("NewParameter(%q) = %v, want ErrInvalidIdentifier", badName, err)
			}
		}
	})

	t.Run("text fields neutralize CRLF injection attempts", func(t *testing.T) {
		ts := ical.NewTimestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("uid\r\nATTENDEE:mailto:evil@example.com"))).
			Touch(ts).
			SetSummary("Meeting\r\nATTENDEE:mailto:evil@example.com").
			SetDescription("Line 1\r\nBEGIN:VALARM\r\nACTION:EMAIL\r\nEND:VALARM")

		rendered, err := ical.RenderCalendar(ical.NewCalendar(ev))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(rendered, ical.LineSeparator) {
			if strings.HasPrefix(line, "ATTENDEE:") || strings.HasPrefix(line, "BEGIN:VALARM") {
				t.Fatalf("CRLF injection succeeded; found injected line %q in:\n%s", line, rendered)
			}
		}
	})

	t.Run("raw value rejects control characters", func(t *testing.T) {
		for _, bad := range []string{"FREQ=DAILY\r\nATTENDEE:mailto:x@example.com", "FREQ=DAILY\nCOUNT=1", "FREQ=DAILY\x00"} {
			if _, err := ical.NewRawValue(bad); !errors.Is(err, ical.ErrInvalidContentLine) {
				t.Errorf("NewRawValue(%q) = %v, want ErrInvalidContentLine", bad, err)
			}
		}
	})

	t.Run("strict RFC 5545 parameter quoting blocks delimiter injection", func(t *testing.T) {
		cases := []struct {
			name string
			val  string
			want string
		}{
			{"safe value unquoted", "Test Display Name", "CN=Test Display Name"},
			{"comma triggers quoting without backslash", "Doe, Jane", `CN="Doe, Jane"`},
			{"semicolon triggers quoting", "Team;Ops", `CN="Team;Ops"`},
			{"colon triggers quoting", "Room: A", `CN="Room: A"`},
			{"double quotes stripped", `Jane "Boss" Doe`, "CN=Jane Boss Doe"},
			{"double quote plus colon sanitized and quoted", `Jane "X";ROLE=CHAIR:evil`, `CN="Jane X;ROLE=CHAIR:evil"`},
			{"controls stripped", "Alice\r\nATTENDEE:mailto:evil@example.com", `CN="AliceATTENDEE:mailto:evil@example.com"`},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				p, err := ical.NewParameter("CN", ical.NewTextValue(tc.val))
				if err != nil {
					t.Fatal(err)
				}
				if got := p.String(); got != tc.want {
					t.Fatalf("Parameter(%q) = %q, want %q", tc.val, got, tc.want)
				}
			})
		}
	})

	t.Run("attendee RSVP false omits RSVP parameter", func(t *testing.T) {
		att := ical.NewAttendee(mustEmail(t, "user@example.com")).
			SetResponseNeededFromAttendee(false)
		if att.IsRSVPEnabled() {
			t.Fatal("expected IsRSVPEnabled() == false when set to false")
		}
		prop, err := ical.NewAttendeeFactory().CreateProperty(att)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := prop.String(), "ATTENDEE:mailto:user@example.com"; got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestUTF8SafeFoldingBoundaries(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
	}{
		{
			name: "3-byte euro crosses 75-octet boundary",
			line: strings.Repeat("A", 73) + "€XYZ",
			want: strings.Repeat("A", 73) + "\r\n €XYZ\r\n",
		},
		{
			name: "2-byte umlaut crosses 75-octet boundary",
			line: strings.Repeat("A", 74) + "üXYZ",
			want: strings.Repeat("A", 74) + "\r\n üXYZ\r\n",
		},
		{
			name: "4-byte emoji crosses 75-octet boundary",
			line: strings.Repeat("A", 72) + "😀XYZ",
			want: strings.Repeat("A", 72) + "\r\n 😀XYZ\r\n",
		},
		{
			name: "multi-line emoji stream never splits runes or exceeds 75 octets",
			line: "SUMMARY:" + strings.Repeat("😀", 40),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cl, err := ical.NewContentLine(tc.line)
			if err != nil {
				t.Fatal(err)
			}
			got := cl.String()
			if tc.want != "" && got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			trimmed := strings.TrimSuffix(got, ical.LineSeparator)
			parts := strings.Split(trimmed, ical.LineSeparator)
			var unfolded strings.Builder
			for i, p := range parts {
				if len(p) > ical.MaxLineOctets {
					t.Errorf("folded line %d exceeds %d octets: %d (%q)", i, ical.MaxLineOctets, len(p), p)
				}
				if !utf8.ValidString(p) {
					t.Errorf("folded line %d is not valid UTF-8: %x", i, p)
				}
				if i == 0 {
					unfolded.WriteString(p)
				} else {
					if !strings.HasPrefix(p, " ") {
						t.Errorf("continuation line %d missing leading space: %q", i, p)
					}
					unfolded.WriteString(strings.TrimPrefix(p, " "))
				}
			}
			if unfolded.String() != tc.line {
				t.Errorf("unfolded = %q, want %q", unfolded.String(), tc.line)
			}
		})
	}
}

func TestTimeZoneEdgeCases(t *testing.T) {
	if _, err := ical.NewTimeZoneFromLocation(nil, time.Now(), time.Now()); !errors.Is(err, ical.ErrInvalidTimeZone) {
		t.Fatalf("expected ErrInvalidTimeZone for nil location, got %v", err)
	}
	begin := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := ical.NewTimeZoneFromLocation(time.UTC, begin, end); !errors.Is(err, ical.ErrInvalidTimeZone) {
		t.Fatalf("expected ErrInvalidTimeZone for end < begin, got %v", err)
	}

	// UTC produces a single initial transition matching PHP DateTimeZone::getTransitions.
	tzUTC, err := ical.NewTimeZoneFromLocation(time.UTC, end, begin)
	if err != nil {
		t.Fatal(err)
	}
	if len(tzUTC.Transitions()) != 1 {
		t.Fatalf("expected 1 UTC transition, got %d", len(tzUTC.Transitions()))
	}
	if tzUTC.Transitions()[0].OffsetTo() != 0 || tzUTC.Transitions()[0].TimeZoneName() != "UTC" {
		t.Fatalf("unexpected UTC transition: %+v", tzUTC.Transitions()[0])
	}

	// Southern hemisphere DST (Australia/Sydney).
	sydney, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		t.Fatalf("LoadLocation(Australia/Sydney): %v", err)
	}
	tzSyd, err := ical.NewTimeZoneFromLocation(
		sydney,
		time.Date(2026, 1, 1, 0, 0, 0, 0, sydney),
		time.Date(2027, 1, 1, 0, 0, 0, 0, sydney),
	)
	if err != nil {
		t.Fatal(err)
	}
	trs := tzSyd.Transitions()
	if len(trs) != 3 {
		t.Fatalf("expected 3 Sydney transitions in 2026, got %d: %+v", len(trs), trs)
	}
	if trs[0].Type() != ical.TimeZoneTransitionTypeDaylight ||
		trs[1].Type() != ical.TimeZoneTransitionTypeStandard ||
		trs[2].Type() != ical.TimeZoneTransitionTypeDaylight {
		t.Fatalf("unexpected Sydney transition types: %+v", trs)
	}
}
