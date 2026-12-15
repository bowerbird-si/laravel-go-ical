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
		"DTSTART:20200329T030000",
		"TZNAME:CEST",
		"TZOFFSETTO:+0200",
		"TZOFFSETFROM:+0100",
		"END:DAYLIGHT",
		"BEGIN:STANDARD",
		"DTSTART:20201025T020000",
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
}
