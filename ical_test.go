package ical_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-ical"
)

func mustEmail(t *testing.T, addr string) ical.EmailAddress {
	t.Helper()
	e, err := ical.NewEmailAddress(addr)
	if err != nil {
		t.Fatalf("NewEmailAddress(%q): %v", addr, err)
	}
	return e
}

func mustURI(t *testing.T, raw string) ical.URI {
	t.Helper()
	u, err := ical.NewURI(raw)
	if err != nil {
		t.Fatalf("NewURI(%q): %v", raw, err)
	}
	return u
}

func mustDuration(t *testing.T, spec string) ical.Duration {
	t.Helper()
	d, err := ical.ParseDuration(spec)
	if err != nil {
		t.Fatalf("ParseDuration(%q): %v", spec, err)
	}
	return d
}

func crlf(lines ...string) string {
	return strings.Join(lines, ical.LineSeparator) + ical.LineSeparator
}

func TestVersionSet(t *testing.T) {
	if ical.Version == "" {
		t.Fatal("Version should not be empty")
	}
}

func TestTextValueEscaping(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "rfc5545 example",
			in:   "Project XYZ Final Review\nConference Room - 3B\nCome Prepared.",
			want: `Project XYZ Final Review\nConference Room - 3B\nCome Prepared.`,
		},
		{name: "no escaping", in: "LOREM", want: "LOREM"},
		{name: "backslash", in: `text contains backslash: \`, want: `text contains backslash: \\`},
		{name: "double quotes unescaped", in: `This is a "test".`, want: `This is a "test".`},
		{name: "semicolon and comma", in: "text with , and ; will also be escaped", want: `text with \, and \; will also be escaped`},
		{name: "newline", in: "Text with new\n line", want: `Text with new\n line`},
		{name: "crlf normalized", in: "line1\r\nline2", want: `line1\nline2`},
		{name: "colon unescaped", in: "Text containing: colon are not escaped", want: "Text containing: colon are not escaped"},
		{name: "literal backslash-n preserved like php", in: `a\nb`, want: `a\nb`},
		{name: "double backslash-n matches php", in: `a\\nb`, want: `a\\\nb`},
		{
			name: "control characters stripped",
			in:   "All the controls \x00\x01\x02\x03\x04\x05\x06\x07\x08\x09\x0a\x0b\x0c\x0d\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f\x7f are escaped",
			want: `All the controls \n are escaped`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ical.NewTextValue(tc.in).String()
			if got != tc.want {
				t.Fatalf("TextValue(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestDurationValueNormalization(t *testing.T) {
	cases := []struct {
		spec string
		want string
	}{
		{"P30D", "P30D"},
		{"-P30D", "-P30D"},
		{"PT10H20M30S", "PT10H20M30S"},
		{"-PT15M", "-PT15M"},
		{"P1MT10H", "P31DT10H"},
		{"PT0M", "PT0S"},
		{"P1W", "P7D"},
		{"P1Y", "P365D"},
		{"P1M", "P31D"},
		{"-P1M", "-P31D"},
		{"PT25H", "P1DT1H"},
		{"PT90M", "PT1H30M"},
		{"PT3661S", "PT1H1M1S"},
	}
	for _, tc := range cases {
		t.Run(tc.spec, func(t *testing.T) {
			d := mustDuration(t, tc.spec)
			got := ical.NewDurationValue(d).String()
			if got != tc.want {
				t.Fatalf("DurationValue(%q) = %q, want %q", tc.spec, got, tc.want)
			}
		})
	}

	if got := ical.NewDurationValue(ical.DurationFromTime(-15 * time.Minute)).String(); got != "-PT15M" {
		t.Fatalf("DurationFromTime(-15m) = %q, want -PT15M", got)
	}
	// Verify durations exceeding 292 years do not overflow int64 nanoseconds.
	longDur := mustDuration(t, "P400Y")
	if got, want := ical.NewDurationValue(longDur).String(), "P146097D"; got != want {
		t.Fatalf("DurationValue(P400Y) = %q, want %q", got, want)
	}
	if _, err := ical.ParseDuration("bad"); !errors.Is(err, ical.ErrInvalidDuration) {
		t.Fatalf("expected ErrInvalidDuration, got %v", err)
	}
	if _, err := ical.ParseDuration("PT"); !errors.Is(err, ical.ErrInvalidDuration) {
		t.Fatalf("expected ErrInvalidDuration for bare PT, got %v", err)
	}
}

func TestPrimitiveValues(t *testing.T) {
	if got := ical.NewBooleanValue(true).String(); got != "TRUE" {
		t.Fatalf("BooleanValue(true) = %q", got)
	}
	if got := ical.NewBooleanValue(false).String(); got != "FALSE" {
		t.Fatalf("BooleanValue(false) = %q", got)
	}
	if got := ical.NewIntegerValue(123).String(); got != "123" {
		t.Fatalf("IntegerValue(123) = %q", got)
	}
	list := ical.NewListValue(
		ical.NewTextValue("Lorem"),
		ical.NewTextValue("Ips,um"),
		ical.NewTextValue("semi;colon:"),
	)
	if got, want := list.String(), `Lorem,Ips\,um,semi\;colon:`; got != want {
		t.Fatalf("ListValue = %q, want %q", got, want)
	}
	if got := ical.NewListValue().String(); got != "" {
		t.Fatalf("empty ListValue = %q", got)
	}
}

func TestUTCOffsetValue(t *testing.T) {
	cases := []struct {
		sec  int
		want string
	}{
		{0, "+0000"},
		{3600, "+0100"},
		{4800, "+0120"},
		{43200, "+1200"},
		{-3600, "-0100"},
		{-4800, "-0120"},
		{-43200, "-1200"},
	}
	for _, tc := range cases {
		if got := ical.UTCOffsetFromSeconds(tc.sec).String(); got != tc.want {
			t.Fatalf("UTCOffsetFromSeconds(%d) = %q, want %q", tc.sec, got, tc.want)
		}
	}
}

func TestContentLineFolding(t *testing.T) {
	short, err := ical.NewContentLine("BEGIN:EVENT")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := short.String(), "BEGIN:EVENT\r\n"; got != want {
		t.Fatalf("short line = %q, want %q", got, want)
	}

	long, err := ical.NewContentLine("SOMEPROPERTY:somesuperduperlongvaluethatneedstoobefoldedbecauseitistoolongtobedisplayedinasingleline")
	if err != nil {
		t.Fatal(err)
	}
	wantLong := crlf(
		"SOMEPROPERTY:somesuperduperlongvaluethatneedstoobefoldedbecauseitistoolongt",
		" obedisplayedinasingleline",
	)
	if got := long.String(); got != wantLong {
		t.Fatalf("long line =\n%q\nwant:\n%q", got, wantLong)
	}
}

func TestEmailAndURIValidation(t *testing.T) {
	e := mustEmail(t, "example@example.com")
	if got := e.ToURI().String(); got != "mailto:example@example.com" {
		t.Fatalf("ToURI() = %q", got)
	}
	for _, bad := range []string{"", "example@example@example.com", "not-an-email", "a@b", "a@example.com\r\nB:c", `a"b@example.com`} {
		if _, err := ical.NewEmailAddress(bad); !errors.Is(err, ical.ErrInvalidEmail) {
			t.Errorf("NewEmailAddress(%q) = %v, want ErrInvalidEmail", bad, err)
		}
	}

	for _, good := range []string{
		"http://example.com/document.txt",
		"https://example.org/calendarevent",
		"example://directory-entry",
		"mailto:test@example.com",
		"ldap://example.com:6666/o=ABC%20Industries,c=US???(cn=Jim%20Dolittle)",
	} {
		if _, err := ical.NewURI(good); err != nil {
			t.Errorf("NewURI(%q) unexpected error: %v", good, err)
		}
	}
	for _, bad := range []string{"", "example.com", "http://", "https://example.com/a\r\nb", `https://example.com/a"b`, "https://example.com/a b"} {
		if _, err := ical.NewURI(bad); !errors.Is(err, ical.ErrInvalidURI) {
			t.Errorf("NewURI(%q) = %v, want ErrInvalidURI", bad, err)
		}
	}
}

func TestGeographicPositionValidationAndFormatting(t *testing.T) {
	for _, bad := range [][2]float64{
		{-91, 0}, {91, 0}, {0, -181}, {0, 181},
		{math.NaN(), 0}, {0, math.Inf(1)}, {math.Inf(-1), 0},
	} {
		if _, err := ical.NewGeographicPosition(bad[0], bad[1]); !errors.Is(err, ical.ErrInvalidCoordinate) {
			t.Errorf("NewGeographicPosition(%v,%v) = %v, want ErrInvalidCoordinate", bad[0], bad[1], err)
		}
	}

	pos, err := ical.NewGeographicPosition(51.333333333333, 7.05)
	if err != nil {
		t.Fatal(err)
	}
	if got := ical.NewGeoValue(pos).String(); got != "51.333333;7.050000" {
		t.Fatalf("GeoValue = %q", got)
	}
	if got := ical.NewAppleLocationGeoValue(pos).String(); got != "geo:51.333333,7.050000" {
		t.Fatalf("AppleLocationGeoValue = %q", got)
	}

	negZero, err := ical.NewGeographicPosition(math.Copysign(0, -1), 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := ical.NewGeoValue(negZero).String(); got != "0.000000;0.000000" {
		t.Fatalf("GeoValue(-0,0) = %q, want 0.000000;0.000000", got)
	}
}

func TestCalendarFactoryRendering(t *testing.T) {
	t.Run("empty calendar", func(t *testing.T) {
		cal := ical.NewCalendar()
		got, err := ical.RenderCalendar(cal)
		if err != nil {
			t.Fatal(err)
		}
		want := crlf(
			"BEGIN:VCALENDAR",
			"PRODID:-//eluceo/ical//2.0/EN",
			"VERSION:2.0",
			"CALSCALE:GREGORIAN",
			"END:VCALENDAR",
		)
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("calendar metadata and events", func(t *testing.T) {
		ts := ical.NewTimestamp(time.Date(2019, 11, 10, 11, 22, 33, 0, time.UTC))
		e1 := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("event1"))).Touch(ts)
		e2 := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("event2"))).Touch(ts)
		ttl := mustDuration(t, "P1D")
		cal := ical.NewCalendar(e1, e2).
			SetProductIdentifier("-//test/ical//2.0/EN").
			SetCalName("Team Calendar").
			SetCalDescription("Team availability calendar").
			SetPublishedTTL(&ttl)

		got, err := ical.RenderCalendar(cal)
		if err != nil {
			t.Fatal(err)
		}
		want := crlf(
			"BEGIN:VCALENDAR",
			"PRODID:-//test/ical//2.0/EN",
			"VERSION:2.0",
			"CALSCALE:GREGORIAN",
			"X-WR-CALNAME:Team Calendar",
			"X-WR-CALDESC:Team availability calendar",
			"X-PUBLISHED-TTL:P1D",
			"BEGIN:VEVENT",
			"UID:event1",
			"DTSTAMP:20191110T112233Z",
			"END:VEVENT",
			"BEGIN:VEVENT",
			"UID:event2",
			"DTSTAMP:20191110T112233Z",
			"END:VEVENT",
			"END:VCALENDAR",
		)
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("events generator", func(t *testing.T) {
		day := time.Date(2020, 1, 1, 15, 0, 0, 0, time.UTC)
		ts := ical.NewTimestamp(day)
		gen := ical.NewEventsGenerator(func(yield func(*ical.Event) bool) {
			for i := range 3 {
				d := day.AddDate(0, 0, i)
				ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("event-" + string(rune('0'+i))))).
					Touch(ts).
					SetSummary("Event " + string(rune('0'+i))).
					SetOccurrence(ical.NewSingleDay(ical.NewDate(d))).
					SetMsBusyStatus(ical.MsBusyStatusBusy)
				if !yield(ev) {
					return
				}
			}
		})
		cal := ical.NewCalendarWithEvents(gen)
		if err := cal.TryAddEvent(ical.NewEvent()); !errors.Is(err, ical.ErrEventsGeneratorImmutable) {
			t.Fatalf("expected ErrEventsGeneratorImmutable, got %v", err)
		}
		got, err := ical.RenderCalendar(cal)
		if err != nil {
			t.Fatal(err)
		}
		want := crlf(
			"BEGIN:VCALENDAR",
			"PRODID:-//eluceo/ical//2.0/EN",
			"VERSION:2.0",
			"CALSCALE:GREGORIAN",
			"BEGIN:VEVENT",
			"UID:event-0",
			"DTSTAMP:20200101T150000Z",
			"SUMMARY:Event 0",
			"DTSTART;VALUE=DATE:20200101",
			"X-MICROSOFT-CDO-BUSYSTATUS:BUSY",
			"X-MICROSOFT-CDO-INTENDEDSTATUS:BUSY",
			"END:VEVENT",
			"BEGIN:VEVENT",
			"UID:event-1",
			"DTSTAMP:20200101T150000Z",
			"SUMMARY:Event 1",
			"DTSTART;VALUE=DATE:20200102",
			"X-MICROSOFT-CDO-BUSYSTATUS:BUSY",
			"X-MICROSOFT-CDO-INTENDEDSTATUS:BUSY",
			"END:VEVENT",
			"BEGIN:VEVENT",
			"UID:event-2",
			"DTSTAMP:20200101T150000Z",
			"SUMMARY:Event 2",
			"DTSTART;VALUE=DATE:20200103",
			"X-MICROSOFT-CDO-BUSYSTATUS:BUSY",
			"X-MICROSOFT-CDO-INTENDEDSTATUS:BUSY",
			"END:VEVENT",
			"END:VCALENDAR",
		)
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}

func TestEventFactoryFullFeatureSet(t *testing.T) {
	ts := ical.NewTimestamp(time.Date(2019, 11, 10, 11, 22, 33, 0, time.UTC))
	lastMod := ical.NewTimestamp(time.Date(2019, 10, 9, 10, 11, 22, 0, time.UTC))
	pos, err := ical.NewGeographicPosition(51.333333333333, 7.05)
	if err != nil {
		t.Fatal(err)
	}
	loc := ical.NewLocation("Location Name", "Somewhere").WithGeographicPosition(pos)
	org := ical.NewOrganizer(
		mustEmail(t, "test@example.com"),
		ical.WithOrganizerDisplayName("Test Display Name"),
		ical.WithOrganizerDirectoryEntry(mustURI(t, "example://directory-entry")),
		ical.WithOrganizerSentBy(mustEmail(t, "sendby@example.com")),
	)
	att := ical.NewAttendee(mustEmail(t, "jdoe@example.com")).
		SetCalendarUserType(ical.CalendarUserTypeIndividual).
		AddMember(ical.NewMember(mustEmail(t, "group@example.com"))).
		SetRole(ical.RoleTypeReqParticipant).
		SetParticipationStatus(ical.ParticipationStatusNeedsAction).
		SetResponseNeededFromAttendee(true).
		AddDelegatedTo(mustEmail(t, "delegate@example.com")).
		AddDelegatedFrom(mustEmail(t, "delegator@example.com")).
		AddSentBy(mustEmail(t, "sender@example.com")).
		SetDisplayName("Jane Van Placeholder").
		SetDirectoryEntryReference(mustURI(t, "ldap://example.com:6666/o=ABC%20Industries,c=US???(cn=Jane%20Placeholder)")).
		SetLanguage("en-US")

	alarm := ical.NewAlarm(
		ical.NewDisplayAction("Reminder text"),
		ical.NewRelativeTrigger(mustDuration(t, "-PT15M")).WithRelationToEnd(),
	).WithRepeat(2, mustDuration(t, "PT5M"))

	ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("event-full"))).
		Touch(ts).
		SetLastModified(&lastMod).
		SetSummary("Summary").
		SetDescription("Plain description").
		SetHTMLDescription("<p>HTML description</p>").
		SetURL(mustURI(t, "https://example.org/calendarevent")).
		SetOccurrence(ical.NewMultiDay(
			ical.NewDateYMD(2030, time.December, 24),
			ical.NewDateYMD(2030, time.December, 26),
		)).
		SetLocation(&loc).
		SetOrganizer(&org).
		AddAttendee(att).
		AddCategory(ical.NewCategory("category 1")).
		AddCategory(ical.NewCategory("category 2")).
		SetStatus(ical.EventStatusConfirmed).
		SetMsBusyStatus(ical.MsBusyStatusBusy).
		AddAttachment(ical.NewURIAttachment(mustURI(t, "http://example.com/document.txt"), "text/plain")).
		AddAttachment(ical.NewBinaryAttachment(ical.NewBinaryContent([]byte("Hello World!")), "text/plain")).
		AddAlarm(alarm)

	comp, err := ical.NewEventFactory().CreateComponent(ev)
	if err != nil {
		t.Fatal(err)
	}
	got, err := comp.Render()
	if err != nil {
		t.Fatal(err)
	}

	for _, expectedSub := range []string{
		"UID:event-full\r\n",
		"DTSTAMP:20191110T112233Z\r\n",
		"LAST-MODIFIED:20191009T101122Z\r\n",
		"SUMMARY:Summary\r\n",
		"DESCRIPTION:Plain description\r\n",
		"X-ALT-DESC;FMTTYPE=text/html:<p>HTML description</p>\r\n",
		"URL:https://example.org/calendarevent\r\n",
		"DTSTART;VALUE=DATE:20301224\r\n",
		"DTEND;VALUE=DATE:20301227\r\n",
		"LOCATION:Location Name\r\n",
		"GEO:51.333333;7.050000\r\n",
		"X-APPLE-STRUCTURED-LOCATION;VALUE=URI;X-ADDRESS=Location Name;X-APPLE-RADIU\r\n S=49;X-TITLE=Somewhere:geo:51.333333,7.050000\r\n",
		"ORGANIZER;CN=Test Display Name;DIR=\"example://directory-entry\";SENT-BY=\"mai\r\n lto:sendby@example.com\":mailto:test@example.com\r\n",
		"CATEGORIES:category 1,category 2\r\n",
		"STATUS:CONFIRMED\r\n",
		"X-MICROSOFT-CDO-BUSYSTATUS:BUSY\r\n",
		"X-MICROSOFT-CDO-INTENDEDSTATUS:BUSY\r\n",
		"ATTACH;FMTTYPE=text/plain:http://example.com/document.txt\r\n",
		"ATTACH;FMTTYPE=text/plain;ENCODING=BASE64;VALUE=BINARY:SGVsbG8gV29ybGQh\r\n",
		"BEGIN:VALARM\r\nACTION:DISPLAY\r\nDESCRIPTION:Reminder text\r\nTRIGGER;RELATED=END:-PT15M\r\nREPEAT:2\r\nDURATION:PT5M\r\nEND:VALARM\r\n",
	} {
		if !strings.Contains(got, expectedSub) {
			t.Errorf("missing expected output:\n%q\nin:\n%s", expectedSub, got)
		}
	}
}

func TestDateTimeFactoryAndTimeZone(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatalf("LoadLocation(Europe/Berlin): %v", err)
	}
	dtBerlin := ical.NewDateTime(time.Date(2021, 1, 22, 11, 12, 13, 0, berlin), true)
	prop, err := ical.NewDateTimeFactory().CreatePropertyFromDateTime("DTSTART", dtBerlin)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := prop.String(), "DTSTART;TZID=Europe/Berlin:20210122T111213"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	dtUTC := ical.NewDateTime(time.Date(2022, 12, 25, 23, 29, 0, 0, time.UTC), true)
	propUTC, err := ical.NewDateTimeFactory().CreatePropertyFromDateTime("DTSTART", dtUTC)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := propUTC.String(), "DTSTART:20221225T232900Z"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	tz, err := ical.NewTimeZoneFromLocation(
		berlin,
		time.Date(2020, 1, 1, 0, 0, 0, 0, berlin),
		time.Date(2021, 1, 1, 0, 0, 0, 0, berlin),
	)
	if err != nil {
		t.Fatal(err)
	}
	comp, err := ical.NewTimeZoneFactory().CreateComponent(tz)
	if err != nil {
		t.Fatal(err)
	}
	got, err := comp.Render()
	if err != nil {
		t.Fatal(err)
	}
	want := crlf(
		"BEGIN:VTIMEZONE",
		"TZID:Europe/Berlin",
		"BEGIN:STANDARD",
		"DTSTART:20200101T000000",
		"TZNAME:CET",
		"TZOFFSETTO:+0100",
		"TZOFFSETFROM:+0100",
		"END:STANDARD",
		"BEGIN:DAYLIGHT",
		"DTSTART:20200329T020000",
		"TZNAME:CEST",
		"TZOFFSETTO:+0200",
		"TZOFFSETFROM:+0100",
		"END:DAYLIGHT",
		"BEGIN:STANDARD",
		"DTSTART:20201025T030000",
		"TZNAME:CET",
		"TZOFFSETTO:+0100",
		"TZOFFSETFROM:+0200",
		"END:STANDARD",
		"END:VTIMEZONE",
	)
	if got != want {
		t.Fatalf("VTIMEZONE got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCustomEventPropertyAndRecurrenceMetadata(t *testing.T) {
	ts := ical.NewTimestamp(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("recur-1"))).
		Touch(ts).
		SetSummary("Weekly sync")

	rruleVal, err := ical.NewRawValue("FREQ=WEEKLY;BYDAY=MO;COUNT=10")
	if err != nil {
		t.Fatal(err)
	}
	rruleProp, err := ical.NewProperty("RRULE", rruleVal)
	if err != nil {
		t.Fatal(err)
	}
	transpProp, err := ical.NewProperty("TRANSP", ical.NewTextValue("OPAQUE"))
	if err != nil {
		t.Fatal(err)
	}

	ef := ical.NewEventFactory(ical.WithEventCustomizer(func(_ *ical.Event, c *ical.Component) (*ical.Component, error) {
		return c.WithProperty(rruleProp).WithProperty(transpProp), nil
	}))
	cf := ical.NewCalendarFactory(ical.WithEventFactory(ef))
	comp, err := cf.CreateCalendar(ical.NewCalendar(ev))
	if err != nil {
		t.Fatal(err)
	}
	got, err := comp.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "RRULE:FREQ=WEEKLY;BYDAY=MO;COUNT=10\r\n") {
		t.Fatalf("expected RRULE in output:\n%s", got)
	}
	if !strings.Contains(got, "TRANSP:OPAQUE\r\n") {
		t.Fatalf("expected TRANSP in output:\n%s", got)
	}
}

func TestDateArithmeticRejectsTimeIntervals(t *testing.T) {
	d := ical.NewDateYMD(2026, time.January, 1)
	next, err := d.Add(ical.Duration{Days: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := ical.NewDateValue(next).String(); got != "20260102" {
		t.Fatalf("got %q, want 20260102", got)
	}
	if _, err := d.Add(ical.Duration{Hours: 1}); !errors.Is(err, ical.ErrInvalidDateArithmetic) {
		t.Fatalf("expected ErrInvalidDateArithmetic, got %v", err)
	}
}

func TestRandomUIDDefaultIsNonEmptyHex(t *testing.T) {
	e1 := ical.NewEvent()
	e2 := ical.NewEvent()
	u1 := e1.UniqueIdentifier().String()
	u2 := e2.UniqueIdentifier().String()
	if len(u1) != 32 || len(u2) != 32 {
		t.Fatalf("expected 32 hex chars, got %q and %q", u1, u2)
	}
	if u1 == u2 {
		t.Fatalf("expected distinct random UIDs, both were %q", u1)
	}
	for _, uid := range []string{u1, u2} {
		for i := 0; i < len(uid); i++ {
			b := uid[i]
			if !((b >= '0' && b <= '9') || (b >= 'a' && b <= 'f')) {
				t.Fatalf("expected lowercase hex UID, found byte %q in %q", b, uid)
			}
		}
	}
}

func TestCalendarAddEventClearingAndImmutability(t *testing.T) {
	ts := ical.NewTimestamp(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	e1 := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("first"))).Touch(ts)
	e2 := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("second"))).Touch(ts)

	cal := ical.NewCalendar(e1)
	cal.AddEvent(e2)
	rendered, err := ical.RenderCalendar(cal)
	if err != nil {
		t.Fatal(err)
	}
	idx1 := strings.Index(rendered, "UID:first\r\n")
	idx2 := strings.Index(rendered, "UID:second\r\n")
	if idx1 < 0 || idx2 < 0 || idx1 >= idx2 {
		t.Fatalf("expected first before second after Calendar.AddEvent:\n%s", rendered)
	}

	// Clearing location, organizer, and replacing attendees.
	loc := ical.NewLocation("Room A")
	org := ical.NewOrganizer(mustEmail(t, "org@example.com"))
	ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("mut"))).
		Touch(ts).
		SetLocation(&loc).
		SetLocation(nil).
		SetOrganizer(&org).
		SetOrganizer(nil).
		AddAttendee(ical.NewAttendee(mustEmail(t, "old@example.com"))).
		SetAttendees([]*ical.Attendee{ical.NewAttendee(mustEmail(t, "new@example.com"))})
	comp, err := ical.NewEventFactory().CreateComponent(ev)
	if err != nil {
		t.Fatal(err)
	}
	evOut, err := comp.Render()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(evOut, "LOCATION:") || strings.Contains(evOut, "ORGANIZER") {
		t.Fatalf("expected cleared location and organizer to be omitted:\n%s", evOut)
	}
	if strings.Contains(evOut, "old@example.com") || !strings.Contains(evOut, "new@example.com") {
		t.Fatalf("expected SetAttendees to replace prior attendees:\n%s", evOut)
	}

	// Component.WithProperty must not mutate the original component.
	baseProp, _ := ical.NewProperty("SUMMARY", ical.NewTextValue("Base"))
	extraProp, _ := ical.NewProperty("X-EXTRA", ical.NewTextValue("Added"))
	orig, err := ical.NewComponent("VEVENT", []ical.Property{baseProp}, nil)
	if err != nil {
		t.Fatal(err)
	}
	cloned := orig.WithProperty(extraProp)
	origStr, _ := orig.Render()
	clonedStr, _ := cloned.Render()
	if strings.Contains(origStr, "X-EXTRA") {
		t.Fatalf("WithProperty mutated original component:\n%s", origStr)
	}
	if !strings.Contains(clonedStr, "X-EXTRA:Added\r\n") {
		t.Fatalf("WithProperty missing extra property:\n%s", clonedStr)
	}

	// Timestamp.Add and DateTime.Add arithmetic.
	tsPlus := ts.Add(mustDuration(t, "PT2H30M"))
	if got := ical.NewDateTimeValueFromTimestamp(tsPlus).String(); got != "20260101T113000Z" {
		t.Fatalf("Timestamp.Add = %q, want 20260101T113000Z", got)
	}
	dt := ical.NewDateTime(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC), true)
	dtPlus := dt.Add(mustDuration(t, "P1DT1H"))
	if got := ical.NewDateTimeValue(dtPlus).String(); got != "20260102T100000Z" {
		t.Fatalf("DateTime.Add = %q, want 20260102T100000Z", got)
	}
}

func TestReviewHardeningEdgeCases(t *testing.T) {
	t.Run("post-2037 timezone range skips synthetic year boundaries", func(t *testing.T) {
		berlin, err := time.LoadLocation("Europe/Berlin")
		if err != nil {
			t.Fatal(err)
		}
		tz, err := ical.NewTimeZoneFromLocation(
			berlin,
			time.Date(2040, 1, 1, 0, 0, 0, 0, berlin),
			time.Date(2042, 1, 1, 0, 0, 0, 0, berlin),
		)
		if err != nil {
			t.Fatal(err)
		}
		// Initial state at 2040-01-01 + 2 transitions in 2040 + 2 in 2041 = 5 total.
		if got := len(tz.Transitions()); got != 5 {
			t.Fatalf("expected 5 transitions for 2040-2042 Europe/Berlin, got %d: %+v", got, tz.Transitions())
		}
	})

	t.Run("timezone range excludes transition at exact end boundary and uses pre-transition DTSTART", func(t *testing.T) {
		berlin, err := time.LoadLocation("Europe/Berlin")
		if err != nil {
			t.Fatal(err)
		}
		// 2020-03-29T01:00:00Z is the exact spring transition instant; half-open [begin, end) excludes it.
		tz, err := ical.NewTimeZoneFromLocation(
			berlin,
			time.Date(2020, 1, 1, 0, 0, 0, 0, berlin),
			time.Date(2020, 3, 29, 1, 0, 0, 0, time.UTC),
		)
		if err != nil {
			t.Fatal(err)
		}
		if got := len(tz.Transitions()); got != 1 {
			t.Fatalf("expected 1 transition excluding exact end boundary, got %d", got)
		}

		// Full 2020 year: spring onset uses TZOFFSETFROM (+0100 -> 02:00:00), fall onset uses +0200 -> 03:00:00.
		tzFull, err := ical.NewTimeZoneFromLocation(
			berlin,
			time.Date(2020, 1, 1, 0, 0, 0, 0, berlin),
			time.Date(2021, 1, 1, 0, 0, 0, 0, berlin),
		)
		if err != nil {
			t.Fatal(err)
		}
		comp, err := ical.NewTimeZoneFactory().CreateComponent(tzFull)
		if err != nil {
			t.Fatal(err)
		}
		out, err := comp.Render()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "DTSTART:20200329T020000\r\n") || !strings.Contains(out, "DTSTART:20201025T030000\r\n") {
			t.Fatalf("expected RFC 5545 pre-transition DTSTART values:\n%s", out)
		}
	})

	t.Run("email ToURI percent-encodes RFC 6068 reserved and URI-invalid local chars", func(t *testing.T) {
		cases := []struct {
			addr string
			want string
		}{
			{"a?b#c%d@example.com", "mailto:a%3Fb%23c%25d@example.com"},
			{"a/b&c=d@example.com", "mailto:a%2Fb%26c%3Dd@example.com"},
			{"a|b^c{d}e`f@example.com", "mailto:a%7Cb%5Ec%7Bd%7De%60f@example.com"},
			{"john.doe+tag@sub.example.com", "mailto:john.doe+tag@sub.example.com"},
			{"x@y.z", "mailto:x@y.z"},
		}
		for _, tc := range cases {
			e := mustEmail(t, tc.addr)
			got := e.ToURI().String()
			if got != tc.want {
				t.Errorf("NewEmailAddress(%q).ToURI() = %q, want %q", tc.addr, got, tc.want)
			}
			if _, err := ical.NewURI(got); err != nil {
				t.Errorf("NewURI(%q) rejected ToURI output: %v", got, err)
			}
		}
		// Every permitted local-part punctuation character must yield a valid URI.
		allSpecial := mustEmail(t, "a.!#$%&'*+-/=?^_`{|}~b@example.com")
		if _, err := ical.NewURI(allSpecial.ToURI().String()); err != nil {
			t.Fatalf("ToURI() with all local-part punctuation failed NewURI: %v (%s)", err, allSpecial.ToURI())
		}
	})

	t.Run("duration emits explicit 0M between hours and seconds per RFC 5545 Section 3.3.6", func(t *testing.T) {
		d1, err := ical.NewDuration(0, 1, 0, 2)
		if err != nil {
			t.Fatal(err)
		}
		if got := ical.NewDurationValue(d1).String(); got != "PT1H0M2S" {
			t.Fatalf("DurationValue(1h2s) = %q, want PT1H0M2S", got)
		}
		d2, err := ical.NewDuration(1, 1, 0, 2)
		if err != nil {
			t.Fatal(err)
		}
		if got := ical.NewDurationValue(d2).String(); got != "P1DT1H0M2S" {
			t.Fatalf("DurationValue(1d1h2s) = %q, want P1DT1H0M2S", got)
		}
		d3 := d1
		d3.Negative = true
		if got := ical.NewDurationValue(d3).String(); got != "-PT1H0M2S" {
			t.Fatalf("DurationValue(-1h2s) = %q, want -PT1H0M2S", got)
		}
	})

	t.Run("URI rejects RFC 3986 invalid characters and Event URL does not backslash-escape delimiters", func(t *testing.T) {
		for _, bad := range []string{
			"https://example.com/a|b",
			"https://example.com/<script>",
			"https://example.com/{id}",
			"https://example.com/a^b",
			"https://example.com/a\\b",
			"https://example.com/a`b",
		} {
			if _, err := ical.NewURI(bad); !errors.Is(err, ical.ErrInvalidURI) {
				t.Errorf("NewURI(%q) = %v, want ErrInvalidURI", bad, err)
			}
		}

		ts := ical.NewTimestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("url-delim"))).
			Touch(ts).
			SetURL(mustURI(t, "https://example.org/events;v=1,2"))
		comp, err := ical.NewEventFactory().CreateComponent(ev)
		if err != nil {
			t.Fatal(err)
		}
		out, err := comp.Render()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "URL:https://example.org/events;v=1,2\r\n") {
			t.Fatalf("URL should render verbatim without backslash escaping:\n%s", out)
		}
	})

	t.Run("absolute alarm from non-UTC DateTime converts to UTC", func(t *testing.T) {
		berlin, err := time.LoadLocation("Europe/Berlin")
		if err != nil {
			t.Fatal(err)
		}
		dt := ical.NewDateTime(time.Date(2026, 6, 1, 12, 0, 0, 0, berlin), true)
		alarm := ical.NewAlarm(
			ical.NewEmailAction("Reminder", "Body").WithAttendees(ical.NewAttendee(mustEmail(t, "alice@example.com"))),
			ical.NewAbsoluteDateTimeTriggerFromDateTime(dt),
		)
		comp, err := ical.NewAlarmFactory().CreateComponent(alarm)
		if err != nil {
			t.Fatal(err)
		}
		out, err := comp.Render()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "TRIGGER;VALUE=DATE-TIME:20260601T100000Z\r\n") {
			t.Fatalf("expected UTC trigger with Z:\n%s", out)
		}
		if !strings.Contains(out, "ATTENDEE:mailto:alice@example.com\r\n") {
			t.Fatalf("expected ATTENDEE on EMAIL alarm:\n%s", out)
		}
	})

	t.Run("multiple SENT-BY rejected, unnamed FixedZone rejected, UTCOffset preserves seconds", func(t *testing.T) {
		att := ical.NewAttendee(mustEmail(t, "a@example.com")).
			AddSentBy(mustEmail(t, "s1@example.com")).
			AddSentBy(mustEmail(t, "s2@example.com"))
		if _, err := ical.NewAttendeeFactory().CreateProperty(att); !errors.Is(err, ical.ErrInvalidArgument) {
			t.Fatalf("expected ErrInvalidArgument for multiple SENT-BY, got %v", err)
		}

		unnamed := time.FixedZone("", 3600)
		dt := ical.NewDateTime(time.Date(2026, 6, 1, 12, 0, 0, 0, unnamed), true)
		if _, err := ical.NewDateTimeFactory().CreatePropertyFromDateTime("DTSTART", dt); !errors.Is(err, ical.ErrInvalidTimeZone) {
			t.Fatalf("expected ErrInvalidTimeZone for unnamed FixedZone, got %v", err)
		}

		if got := ical.UTCOffsetFromSeconds(4830).String(); got != "+012030" {
			t.Fatalf("UTCOffsetFromSeconds(4830) = %q, want +012030", got)
		}
		if got := ical.UTCOffsetFromSeconds(-45).String(); got != "-000045" {
			t.Fatalf("UTCOffsetFromSeconds(-45) = %q, want -000045", got)
		}
	})

	t.Run("invalid UTF-8 rejected in ContentLine and replaced in TextValue, linear folding on 128 KiB line", func(t *testing.T) {
		if _, err := ical.NewContentLine("SUMMARY:\xff\xfe"); !errors.Is(err, ical.ErrInvalidContentLine) {
			t.Fatalf("expected ErrInvalidContentLine for invalid UTF-8, got %v", err)
		}
		sanitized := ical.NewTextValue("ok\xffend").String()
		if sanitized != "ok\uFFFDend" {
			t.Fatalf("TextValue invalid UTF-8 = %q, want ok\\uFFFDend", sanitized)
		}

		huge := "ATTACH;ENCODING=BASE64;VALUE=BINARY:" + strings.Repeat("A", 128*1024)
		cl, err := ical.NewContentLine(huge)
		if err != nil {
			t.Fatal(err)
		}
		res := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				_ = cl.String()
			}
		})
		if allocBytes := res.AllocedBytesPerOp(); allocBytes > 1024*1024 {
			t.Fatalf("folding 128 KiB line allocated %d bytes/op (expected linear < 1 MiB)", allocBytes)
		}
	})
}
