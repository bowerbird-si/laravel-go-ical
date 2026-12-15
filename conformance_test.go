package ical_test

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-ical"
)

type fixtureGroup struct {
	Group string        `json:"group"`
	Cases []fixtureCase `json:"cases"`
}

type fixtureCase struct {
	ID  string          `json:"id"`
	Out json.RawMessage `json:"out"`
}

func loadFixtureMap(t *testing.T, filename string) map[string]json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", filename))
	if err != nil {
		t.Fatalf("read fixture %s: %v", filename, err)
	}
	var group fixtureGroup
	if err := json.Unmarshal(raw, &group); err != nil {
		t.Fatalf("unmarshal fixture %s: %v", filename, err)
	}
	out := make(map[string]json.RawMessage, len(group.Cases))
	for _, c := range group.Cases {
		out[c.ID] = c.Out
	}
	return out
}

func decodeFixtureString(t *testing.T, raw json.RawMessage, id string) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("case %s: decode string: %v", id, err)
	}
	return s
}

func mustLoc(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("LoadLocation(%q): %v", name, err)
	}
	return loc
}

func mustTime(t *testing.T, layout, value, tz string) time.Time {
	t.Helper()
	loc := mustLoc(t, tz)
	tm, err := time.ParseInLocation(layout, value, loc)
	if err != nil {
		t.Fatalf("ParseInLocation(%q, %q, %q): %v", layout, value, tz, err)
	}
	return tm
}

func assertAllCasesCovered(t *testing.T, filename string, fixtures map[string]json.RawMessage, seen map[string]bool) {
	t.Helper()
	for id := range fixtures {
		if !seen[id] {
			t.Errorf("%s: fixture case %q was not executed by conformance tests", filename, id)
		}
	}
}

func TestConformanceCalendarsMatchPHP(t *testing.T) {
	fixtures := loadFixtureMap(t, "calendars.json")
	seen := map[string]bool{}

	check := func(id string, cal *ical.Calendar) {
		t.Helper()
		seen[id] = true
		want := decodeFixtureString(t, fixtures[id], id)
		got, err := ical.RenderCalendar(cal)
		if err != nil {
			t.Fatalf("case %s: RenderCalendar: %v", id, err)
		}
		if got != want {
			t.Fatalf("case %s mismatch:\ngot:\n%q\nwant:\n%q", id, got, want)
		}
	}

	// calendar-minimal
	check("calendar-minimal", ical.NewCalendar())

	// calendar-metadata-and-ttl
	ttl1d := mustDuration(t, "P1D")
	check("calendar-metadata-and-ttl", ical.NewCalendar().
		SetProductIdentifier("-//example/ical//2.0/EN").
		SetCalName("Team Calendar").
		SetCalDescription("Shared team schedule; Europe & US").
		SetPublishedTTL(&ttl1d))

	// calendar-events-generator
	stamp := ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-01-01 15:00:00", "UTC"))
	gen := ical.NewEventsGenerator(func(yield func(*ical.Event) bool) {
		for i, dayStr := range []string{"2026-01-01", "2026-01-02"} {
			d := mustTime(t, "2006-01-02", dayStr, "UTC")
			ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("gen-" + string(rune('0'+i))))).
				Touch(stamp).
				SetSummary("Day " + string(rune('0'+i))).
				SetOccurrence(ical.NewSingleDay(ical.NewDate(d))).
				SetMsBusyStatus(ical.MsBusyStatusBusy)
			if !yield(ev) {
				return
			}
		}
	})
	check("calendar-events-generator", ical.NewCalendarWithEvents(gen))

	// calendar-stored-events-order
	stored1 := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("stored-1"))).
		Touch(ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-01-02 15:00:00", "UTC"))).
		SetOccurrence(ical.NewSingleDay(ical.NewDate(mustTime(t, "2006-01-02", "2026-01-02", "UTC"))))
	stored2 := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("stored-2"))).
		Touch(ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-01-01 15:00:00", "UTC"))).
		SetOccurrence(ical.NewSingleDay(ical.NewDate(mustTime(t, "2006-01-02", "2026-01-01", "UTC"))))
	check("calendar-stored-events-order", ical.NewCalendar().AddEvent(stored1).AddEvent(stored2))

	// calendar-full-with-timezone
	berlin := mustLoc(t, "Europe/Berlin")
	lastMod := ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-03-02 10:00:00", "UTC"))
	pos, err := ical.NewGeographicPosition(52.520008, 13.404954)
	if err != nil {
		t.Fatal(err)
	}
	loc := ical.NewLocation("100 Main Plaza", "Example HQ").WithGeographicPosition(pos)
	org := ical.NewOrganizer(mustEmail(t, "jane@example.com"), ical.WithOrganizerDisplayName("Jane Van Placeholder"))
	att := ical.NewAttendee(mustEmail(t, "alice@example.com")).
		SetCalendarUserType(ical.CalendarUserTypeIndividual).
		SetRole(ical.RoleTypeReqParticipant).
		SetParticipationStatus(ical.ParticipationStatusAccepted).
		SetResponseNeededFromAttendee(true).
		SetDisplayName("Alice Example").
		SetLanguage("en-US")
	ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("full-event-1"))).
		Touch(ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-03-01 09:00:00", "UTC"))).
		SetLastModified(&lastMod).
		SetSummary("Architecture Review").
		SetDescription("Agenda:\n- RFC 5545 validation\n- Timezone transitions").
		SetHTMLDescription("<p>Agenda: RFC 5545 validation</p>").
		SetURL(mustURI(t, "https://example.org/reviews/42")).
		SetOccurrence(ical.NewTimeSpan(
			ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-06-15 14:00:00", "Europe/Berlin"), true),
			ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-06-15 15:00:00", "Europe/Berlin"), true),
		)).
		SetLocation(&loc).
		SetOrganizer(&org).
		AddAttendee(att).
		AddCategory(ical.NewCategory("Architecture")).
		AddCategory(ical.NewCategory("RFC5545")).
		SetStatus(ical.EventStatusConfirmed).
		SetMsBusyStatus(ical.MsBusyStatusBusy).
		AddAttachment(ical.NewURIAttachment(mustURI(t, "https://example.org/slides.pdf"), "application/pdf")).
		AddAlarm(ical.NewAlarm(
			ical.NewDisplayAction("Architecture Review in 10 minutes"),
			ical.NewRelativeTrigger(mustDuration(t, "-PT10M")),
		))
	tz, err := ical.NewTimeZoneFromLocation(
		berlin,
		mustTime(t, "2006-01-02 15:04:05", "2026-01-01 00:00:00", "Europe/Berlin"),
		mustTime(t, "2006-01-02 15:04:05", "2027-01-01 00:00:00", "Europe/Berlin"),
	)
	if err != nil {
		t.Fatal(err)
	}
	ttl1h := mustDuration(t, "PT1H")
	// calendar-full-with-timezone: PHP emits post-transition DTSTART for Europe/Berlin 2026;
	// Go diverges to RFC 5545 Section 3.6.5 pre-transition local wall time (TZOFFSETFROM).
	{
		seen["calendar-full-with-timezone"] = true
		phpRef := decodeFixtureString(t, fixtures["calendar-full-with-timezone"], "calendar-full-with-timezone")
		if !strings.Contains(phpRef, "DTSTART:20260329T030000\r\n") || !strings.Contains(phpRef, "DTSTART:20261025T020000\r\n") {
			t.Fatalf("unexpected PHP reference fixture for calendar-full-with-timezone:\n%s", phpRef)
		}
		want := strings.NewReplacer(
			"DTSTART:20260329T030000\r\n", "DTSTART:20260329T020000\r\n",
			"DTSTART:20261025T020000\r\n", "DTSTART:20261025T030000\r\n",
		).Replace(phpRef)
		got, err := ical.RenderCalendar(ical.NewCalendar(ev).
			SetProductIdentifier("-//example.org/events//1.0/EN").
			SetCalName("Engineering Syncs").
			SetCalDescription("Weekly architecture reviews").
			SetPublishedTTL(&ttl1h).
			AddTimeZone(tz))
		if err != nil {
			t.Fatalf("case calendar-full-with-timezone: RenderCalendar: %v", err)
		}
		if got != want {
			t.Fatalf("case calendar-full-with-timezone mismatch:\ngot:\n%q\nwant:\n%q", got, want)
		}
	}

	assertAllCasesCovered(t, "calendars.json", fixtures, seen)
}

func TestConformanceEventsMatchPHP(t *testing.T) {
	fixtures := loadFixtureMap(t, "events.json")
	seen := map[string]bool{}
	ef := ical.NewEventFactory()
	stamp := ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-01-10 11:22:33", "UTC"))

	newBase := func(uid string) *ical.Event {
		return ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier(uid))).Touch(stamp)
	}
	check := func(id string, ev *ical.Event) {
		t.Helper()
		seen[id] = true
		want := decodeFixtureString(t, fixtures[id], id)
		comp, err := ef.CreateComponent(ev)
		if err != nil {
			t.Fatalf("case %s: CreateComponent: %v", id, err)
		}
		got, err := comp.Render()
		if err != nil {
			t.Fatalf("case %s: Render: %v", id, err)
		}
		if got != want {
			t.Fatalf("case %s mismatch:\ngot:\n%q\nwant:\n%q", id, got, want)
		}
	}

	check("event-minimal", newBase("event-minimal-1"))

	lastMod := ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-01-09 10:11:22", "UTC"))
	check("event-last-modified", newBase("event-mod-1").SetLastModified(&lastMod))

	check("event-summary-description-html-url", newBase("event-text-1").
		SetSummary("Release Review; Team A, Q1").
		SetDescription("Agenda:\n1. Status\n2. Risks").
		SetHTMLDescription("<p>Agenda: <strong>Status</strong></p>").
		SetURL(mustURI(t, "https://example.org/events/release-review")))

	check("event-unset-optional-fields", newBase("event-unset-1").
		SetSummary("Temporary").UnsetSummary().
		SetDescription("Temporary").UnsetDescription().
		SetHTMLDescription("<p>Temporary</p>").UnsetHTMLDescription().
		SetURL(mustURI(t, "https://example.org/temp")).UnsetURL().
		SetStatus(ical.EventStatusConfirmed).UnsetStatus().
		SetMsBusyStatus(ical.MsBusyStatusBusy).UnsetMsBusyStatus())

	check("event-single-day", newBase("event-single-day-1").
		SetOccurrence(ical.NewSingleDay(ical.NewDateYMD(2030, time.December, 24))))

	check("event-multi-day-year-rollover", newBase("event-multi-day-1").
		SetOccurrence(ical.NewMultiDay(
			ical.NewDateYMD(2030, time.December, 30),
			ical.NewDateYMD(2030, time.December, 31),
		)))

	check("event-timespan-floating", newBase("event-span-float-1").
		SetOccurrence(ical.NewTimeSpan(
			ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2030-12-24 12:15:00", "UTC"), false),
			ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2030-12-24 13:45:00", "UTC"), false),
		)))

	check("event-timespan-utc-and-tzid", newBase("event-span-tz-1").
		SetOccurrence(ical.NewTimeSpan(
			ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-06-15 10:00:00", "Europe/Berlin"), true),
			ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-06-15 11:30:00", "UTC"), true),
		)))

	locPlain := ical.NewLocation("Conference Room 3B")
	check("event-location-plain", newBase("event-loc-plain-1").SetLocation(&locPlain))

	pos, err := ical.NewGeographicPosition(51.333333333333, 7.05)
	if err != nil {
		t.Fatal(err)
	}
	locGeo := ical.NewLocation("100 Main Plaza", "Example Hall").WithGeographicPosition(pos)
	check("event-location-geo", newBase("event-loc-geo-1").SetLocation(&locGeo))

	orgBasic := ical.NewOrganizer(mustEmail(t, "organizer@example.com"), ical.WithOrganizerDisplayName("Jane Van Placeholder"))
	check("event-organizer-basic", newBase("event-org-basic-1").SetOrganizer(&orgBasic))

	// Diverged case tested in TestConformanceOrganizerQuotesDirectoryAndSenderURIs.
	seen["event-organizer-with-dir-and-sentby-php-reference"] = true

	check("event-attendees-minimal-and-multiple", newBase("event-att-multi-1").
		AddAttendee(ical.NewAttendee(mustEmail(t, "alice@example.com"))).
		AddAttendee(ical.NewAttendee(mustEmail(t, "bob@example.net"))))

	check("event-attendees-cutypes", newBase("event-att-cutype-1").
		AddAttendee(ical.NewAttendee(mustEmail(t, "u1@example.com")).SetCalendarUserType(ical.CalendarUserTypeIndividual)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "u2@example.com")).SetCalendarUserType(ical.CalendarUserTypeGroup)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "u3@example.com")).SetCalendarUserType(ical.CalendarUserTypeResource)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "u4@example.com")).SetCalendarUserType(ical.CalendarUserTypeRoom)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "u5@example.com")).SetCalendarUserType(ical.CalendarUserTypeUnknown)))

	check("event-attendees-roles-and-partstats", newBase("event-att-role-1").
		AddAttendee(ical.NewAttendee(mustEmail(t, "r1@example.com")).SetRole(ical.RoleTypeChair).SetParticipationStatus(ical.ParticipationStatusAccepted)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "r2@example.com")).SetRole(ical.RoleTypeReqParticipant).SetParticipationStatus(ical.ParticipationStatusNeedsAction)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "r3@example.com")).SetRole(ical.RoleTypeOptParticipant).SetParticipationStatus(ical.ParticipationStatusTentative)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "r4@example.com")).SetRole(ical.RoleTypeNonParticipant).SetParticipationStatus(ical.ParticipationStatusDeclined)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "r5@example.com")).SetParticipationStatus(ical.ParticipationStatusDelegated)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "r6@example.com")).SetParticipationStatus(ical.ParticipationStatusCompleted)).
		AddAttendee(ical.NewAttendee(mustEmail(t, "r7@example.com")).SetParticipationStatus(ical.ParticipationStatusInProcess)))

	attAll := ical.NewAttendee(mustEmail(t, "alice@example.com")).
		SetCalendarUserType(ical.CalendarUserTypeIndividual).
		AddMember(ical.NewMember(mustEmail(t, "team@example.com"))).
		AddMember(ical.NewMember(mustEmail(t, "eng@example.net"))).
		SetRole(ical.RoleTypeReqParticipant).
		SetParticipationStatus(ical.ParticipationStatusNeedsAction).
		SetResponseNeededFromAttendee(true).
		AddDelegatedTo(mustEmail(t, "bob@example.com")).
		AddDelegatedTo(mustEmail(t, "carol@example.com")).
		AddDelegatedFrom(mustEmail(t, "dave@example.com")).
		AddSentBy(mustEmail(t, "assistant@example.com")).
		SetDisplayName("Alice Example").
		SetDirectoryEntryReference(mustURI(t, "ldap://example.com:6666/o=Example%20Org,c=US???(cn=Alice%20Example)")).
		SetLanguage("en-US")
	check("event-attendee-all-params", newBase("event-att-all-1").AddAttendee(attAll))

	// Diverged case tested in TestConformanceAttendeeOmitsFalseRSVP.
	seen["event-attendee-rsvp-false-php-reference"] = true

	check("event-categories", newBase("event-cat-1").SetCategories([]ical.Category{
		ical.NewCategory("Engineering"),
		ical.NewCategory("Planning, Q2"),
		ical.NewCategory("Ops;Infra"),
	}))

	check("event-status-cancelled", newBase("event-status-c").SetStatus(ical.EventStatusCancelled))
	check("event-status-confirmed", newBase("event-status-f").SetStatus(ical.EventStatusConfirmed))
	check("event-status-tentative", newBase("event-status-t").SetStatus(ical.EventStatusTentative))

	check("event-ms-busy-free", newBase("event-ms-free").SetMsBusyStatus(ical.MsBusyStatusFree))
	check("event-ms-busy-busy", newBase("event-ms-busy").SetMsBusyStatus(ical.MsBusyStatusBusy))
	check("event-ms-busy-tentative", newBase("event-ms-tentative").SetMsBusyStatus(ical.MsBusyStatusTentative))
	check("event-ms-busy-oof", newBase("event-ms-oof").SetMsBusyStatus(ical.MsBusyStatusOOF))

	b1, err := base64.StdEncoding.DecodeString("SGVsbG8gV29ybGQh")
	if err != nil {
		t.Fatal(err)
	}
	b2, err := base64.StdEncoding.DecodeString("AQIDBA==")
	if err != nil {
		t.Fatal(err)
	}
	check("event-attachments-uri-and-binary", newBase("event-attach-1").
		AddAttachment(ical.NewURIAttachment(mustURI(t, "https://example.com/document.txt"), "text/plain")).
		AddAttachment(ical.NewURIAttachment(mustURI(t, "https://example.com/notes.pdf"))).
		AddAttachment(ical.NewBinaryAttachment(ical.NewBinaryContent(b1), "text/plain")).
		AddAttachment(ical.NewBinaryAttachment(ical.NewBinaryContent(b2))))

	check("event-with-alarms", newBase("event-alarms-1").
		SetSummary("Sync").
		AddAlarm(ical.NewAlarm(
			ical.NewDisplayAction("Starts soon"),
			ical.NewRelativeTrigger(mustDuration(t, "-PT15M")),
		)).
		AddAlarm(ical.NewAlarm(
			ical.NewAudioAction(),
			ical.NewRelativeTrigger(mustDuration(t, "-PT5M")).WithRelationToEnd(),
		).WithRepeat(2, mustDuration(t, "PT5M"))))

	assertAllCasesCovered(t, "events.json", fixtures, seen)
}

func TestConformanceOrganizerQuotesDirectoryAndSenderURIs(t *testing.T) {
	fixtures := loadFixtureMap(t, "events.json")
	phpRef := decodeFixtureString(t, fixtures["event-organizer-with-dir-and-sentby-php-reference"], "event-organizer-with-dir-and-sentby-php-reference")
	if !strings.Contains(phpRef, "DIR=example://directory-entry") {
		t.Fatalf("unexpected PHP reference fixture: %q", phpRef)
	}

	stamp := ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-01-10 11:22:33", "UTC"))
	org := ical.NewOrganizer(
		mustEmail(t, "organizer@example.com"),
		ical.WithOrganizerDisplayName("Jane Van Placeholder"),
		ical.WithOrganizerDirectoryEntry(mustURI(t, "example://directory-entry")),
		ical.WithOrganizerSentBy(mustEmail(t, "delegate@example.com")),
	)
	ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("event-org-full-1"))).
		Touch(stamp).
		SetOrganizer(&org)
	comp, err := ical.NewEventFactory().CreateComponent(ev)
	if err != nil {
		t.Fatal(err)
	}
	got, err := comp.Render()
	if err != nil {
		t.Fatal(err)
	}
	want := crlf(
		"BEGIN:VEVENT",
		"UID:event-org-full-1",
		"DTSTAMP:20260110T112233Z",
		`ORGANIZER;CN=Jane Van Placeholder;DIR="example://directory-entry";SENT-BY="`,
		` mailto:delegate@example.com":mailto:organizer@example.com`,
		"END:VEVENT",
	)
	if got != want {
		t.Fatalf("organizer diverged output mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestConformanceAttendeeOmitsFalseRSVP(t *testing.T) {
	fixtures := loadFixtureMap(t, "events.json")
	phpRef := decodeFixtureString(t, fixtures["event-attendee-rsvp-false-php-reference"], "event-attendee-rsvp-false-php-reference")
	if !strings.Contains(phpRef, "RSVP=TRUE") {
		t.Fatalf("unexpected PHP reference fixture: %q", phpRef)
	}

	stamp := ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-01-10 11:22:33", "UTC"))
	ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("event-att-rsvp-false-1"))).
		Touch(stamp).
		AddAttendee(ical.NewAttendee(mustEmail(t, "alice@example.com")).SetResponseNeededFromAttendee(false))
	comp, err := ical.NewEventFactory().CreateComponent(ev)
	if err != nil {
		t.Fatal(err)
	}
	got, err := comp.Render()
	if err != nil {
		t.Fatal(err)
	}
	want := crlf(
		"BEGIN:VEVENT",
		"UID:event-att-rsvp-false-1",
		"DTSTAMP:20260110T112233Z",
		"ATTENDEE:mailto:alice@example.com",
		"END:VEVENT",
	)
	if got != want {
		t.Fatalf("attendee RSVP=false mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestConformanceAlarmsMatchPHP(t *testing.T) {
	fixtures := loadFixtureMap(t, "alarms.json")
	seen := map[string]bool{}
	af := ical.NewAlarmFactory()

	check := func(id string, alarm *ical.Alarm) {
		t.Helper()
		seen[id] = true
		want := decodeFixtureString(t, fixtures[id], id)
		comp, err := af.CreateComponent(alarm)
		if err != nil {
			t.Fatalf("case %s: CreateComponent: %v", id, err)
		}
		got, err := comp.Render()
		if err != nil {
			t.Fatalf("case %s: Render: %v", id, err)
		}
		if got != want {
			t.Fatalf("case %s mismatch:\ngot:\n%q\nwant:\n%q", id, got, want)
		}
	}

	check("alarm-audio-absolute-utc", ical.NewAlarm(
		ical.NewAudioAction(),
		ical.NewAbsoluteDateTimeTrigger(ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-09-30 00:00:00", "UTC"))),
	))

	check("alarm-display-relative-start", ical.NewAlarm(
		ical.NewDisplayAction("Reminder: meeting starts in 15 minutes!"),
		ical.NewRelativeTrigger(mustDuration(t, "-PT15M")),
	))

	check("alarm-display-relative-end", ical.NewAlarm(
		ical.NewDisplayAction("Wrap up in 5 minutes"),
		ical.NewRelativeTrigger(mustDuration(t, "-PT5M")).WithRelationToEnd(),
	))

	check("alarm-email-absolute", ical.NewAlarm(
		ical.NewEmailAction("Review; Agenda, Notes", "Line 1\nLine 2"),
		ical.NewAbsoluteDateTimeTrigger(ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-09-30 08:30:00", "Europe/Berlin"))),
	))

	check("alarm-repeat", ical.NewAlarm(
		ical.NewAudioAction(),
		ical.NewRelativeTrigger(mustDuration(t, "P1D")),
	).WithRepeat(3, mustDuration(t, "PT15M")))

	check("alarm-without-repeat", ical.NewAlarm(
		ical.NewAudioAction(),
		ical.NewRelativeTrigger(mustDuration(t, "PT10M")),
	).WithRepeat(2, mustDuration(t, "PT5M")).WithoutRepeat())

	assertAllCasesCovered(t, "alarms.json", fixtures, seen)
}

func TestConformanceTimeZonesMatchPHP(t *testing.T) {
	fixtures := loadFixtureMap(t, "timezones.json")
	seen := map[string]bool{}
	tzf := ical.NewTimeZoneFactory()

	check := func(id string, tz *ical.TimeZone) {
		t.Helper()
		seen[id] = true
		want := decodeFixtureString(t, fixtures[id], id)
		comp, err := tzf.CreateComponent(tz)
		if err != nil {
			t.Fatalf("case %s: CreateComponent: %v", id, err)
		}
		got, err := comp.Render()
		if err != nil {
			t.Fatalf("case %s: Render: %v", id, err)
		}
		if got != want {
			t.Fatalf("case %s mismatch:\ngot:\n%q\nwant:\n%q", id, got, want)
		}
	}

	manual := ical.NewTimeZone("Europe/Example").SetTransitions([]ical.TimeZoneTransition{
		ical.NewTimeZoneTransition(
			ical.TimeZoneTransitionTypeStandard,
			mustTime(t, "2006-01-02 15:04:05", "2021-01-01 00:00:00", "UTC"),
			7200, 3600, "EXST",
		),
		ical.NewTimeZoneTransition(
			ical.TimeZoneTransitionTypeDaylight,
			mustTime(t, "2006-01-02 15:04:05", "2021-03-28 03:00:00", "UTC"),
			3600, 7200, "EXDT",
		),
	})
	check("timezone-manual-transitions", manual)

	// IANA timezone fixtures: PHP eluceo/ical 2.18.0 emits post-transition DTSTART;
	// Go diverges to RFC 5545 Section 3.6.5 pre-transition local wall time (TZOFFSETFROM).
	for _, tc := range []struct {
		id           string
		tzid         string
		replacements []string
	}{
		{
			id:   "timezone-iana-europe-berlin-2020",
			tzid: "Europe/Berlin",
			replacements: []string{
				"DTSTART:20200329T030000\r\n", "DTSTART:20200329T020000\r\n",
				"DTSTART:20201025T020000\r\n", "DTSTART:20201025T030000\r\n",
			},
		},
		{
			id:   "timezone-iana-america-new-york-2020",
			tzid: "America/New_York",
			replacements: []string{
				"DTSTART:20200308T030000\r\n", "DTSTART:20200308T020000\r\n",
				"DTSTART:20201101T010000\r\n", "DTSTART:20201101T020000\r\n",
			},
		},
		{
			id:   "timezone-iana-asia-kolkata-2020",
			tzid: "Asia/Kolkata",
		},
		{
			id:   "timezone-iana-australia-lord-howe-2020",
			tzid: "Australia/Lord_Howe",
			replacements: []string{
				"DTSTART:20200405T013000\r\n", "DTSTART:20200405T020000\r\n",
				"DTSTART:20201004T023000\r\n", "DTSTART:20201004T020000\r\n",
			},
		},
	} {
		seen[tc.id] = true
		loc := mustLoc(t, tc.tzid)
		tz, err := ical.NewTimeZoneFromLocation(
			loc,
			mustTime(t, "2006-01-02 15:04:05", "2020-01-01 00:00:00", tc.tzid),
			mustTime(t, "2006-01-02 15:04:05", "2021-01-01 00:00:00", tc.tzid),
		)
		if err != nil {
			t.Fatalf("case %s: NewTimeZoneFromLocation: %v", tc.id, err)
		}
		comp, err := tzf.CreateComponent(tz)
		if err != nil {
			t.Fatalf("case %s: CreateComponent: %v", tc.id, err)
		}
		got, err := comp.Render()
		if err != nil {
			t.Fatalf("case %s: Render: %v", tc.id, err)
		}
		phpRef := decodeFixtureString(t, fixtures[tc.id], tc.id)
		for i := 0; i < len(tc.replacements); i += 2 {
			if !strings.Contains(phpRef, tc.replacements[i]) {
				t.Fatalf("case %s: unexpected PHP reference fixture missing %q:\n%s", tc.id, tc.replacements[i], phpRef)
			}
		}
		want := phpRef
		if len(tc.replacements) > 0 {
			want = strings.NewReplacer(tc.replacements...).Replace(phpRef)
		}
		if got != want {
			t.Fatalf("case %s mismatch:\ngot:\n%q\nwant:\n%q", tc.id, got, want)
		}
	}

	assertAllCasesCovered(t, "timezones.json", fixtures, seen)
}

func TestConformancePresentationMatchesPHP(t *testing.T) {
	fixtures := loadFixtureMap(t, "presentation.json")
	seen := map[string]bool{}

	checkStr := func(id, got string) {
		t.Helper()
		seen[id] = true
		want := decodeFixtureString(t, fixtures[id], id)
		if got != want {
			t.Fatalf("case %s mismatch:\ngot:\n%q\nwant:\n%q", id, got, want)
		}
	}

	// Text values
	checkStr("text-rfc5545-example", ical.NewTextValue("Project XYZ Final Review\nConference Room - 3B\nCome Prepared.").String())
	checkStr("text-plain", ical.NewTextValue("Quarterly Planning").String())
	checkStr("text-backslash", ical.NewTextValue(`path\to\file`).String())
	checkStr("text-quotes-and-colon", ical.NewTextValue(`Topic: "Q4" review`).String())
	checkStr("text-comma-semicolon", ical.NewTextValue("one, two; three").String())
	checkStr("text-crlf-and-controls", ical.NewTextValue("Line 1\r\nLine 2\x00\x01\x07\x08\t\x0b\x0c\x0e\x1f\x7fEnd").String())
	checkStr("text-literal-backslash-n", ical.NewTextValue(`Literal \n sequence and double \\n sequence`).String())

	// Booleans and integers
	checkStr("boolean-true", ical.NewBooleanValue(true).String())
	checkStr("boolean-false", ical.NewBooleanValue(false).String())
	checkStr("integer-positive", ical.NewIntegerValue(123).String())
	checkStr("integer-zero", ical.NewIntegerValue(0).String())
	checkStr("integer-negative", ical.NewIntegerValue(-42).String())

	// Durations
	checkStr("duration-30-days", ical.NewDurationValue(mustDuration(t, "P30D")).String())
	checkStr("duration-negative-30-days", ical.NewDurationValue(mustDuration(t, "-P30D")).String())
	checkStr("duration-time-hms", ical.NewDurationValue(mustDuration(t, "PT10H20M30S")).String())
	checkStr("duration-negative-15-minutes", ical.NewDurationValue(mustDuration(t, "-PT15M")).String())
	checkStr("duration-1-week", ical.NewDurationValue(mustDuration(t, "P1W")).String())
	checkStr("duration-zero", ical.NewDurationValue(mustDuration(t, "PT0M")).String())

	// Dates, DateTimes, Timestamps, DateTimeFactory
	checkStr("date-basic", ical.NewDateValue(ical.NewDateYMD(2030, time.December, 24)).String())
	checkStr("datetime-floating", ical.NewDateTimeValue(ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-06-15 09:30:00", "Europe/Berlin"), false)).String())
	checkStr("datetime-utc", ical.NewDateTimeValue(ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-06-15 09:30:00", "UTC"), true)).String())
	checkStr("datetime-zoned-local", ical.NewDateTimeValue(ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-06-15 09:30:00", "Europe/Berlin"), true)).String())
	checkStr("timestamp-converts-to-utc", ical.NewDateTimeValueFromTimestamp(ical.NewTimestamp(mustTime(t, "2006-01-02 15:04:05", "2026-06-15 11:30:00", "Europe/Berlin"))).String())

	dtf := ical.NewDateTimeFactory()
	pTz, err := dtf.CreatePropertyFromDateTime("DTSTART", ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-01-22 11:12:13", "Europe/Berlin"), true))
	if err != nil {
		t.Fatal(err)
	}
	checkStr("datetime-property-tzid", pTz.String())

	pUTC, err := dtf.CreatePropertyFromDateTime("DTSTART", ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-12-25 23:29:00", "UTC"), true))
	if err != nil {
		t.Fatal(err)
	}
	checkStr("datetime-property-utc-omits-tzid", pUTC.String())

	pFloat, err := dtf.CreatePropertyFromDateTime("DTSTART", ical.NewDateTime(mustTime(t, "2006-01-02 15:04:05", "2026-05-01 08:00:00", "Europe/Berlin"), false))
	if err != nil {
		t.Fatal(err)
	}
	checkStr("datetime-property-floating", pFloat.String())

	// Geo, binary, URI, list, UTC offset
	g1, err := ical.NewGeographicPosition(51.333333333333, 7.05)
	if err != nil {
		t.Fatal(err)
	}
	g2, err := ical.NewGeographicPosition(-33.86882, -151.209295)
	if err != nil {
		t.Fatal(err)
	}
	checkStr("geo-standard", ical.NewGeoValue(g1).String())
	checkStr("geo-negative", ical.NewGeoValue(g2).String())
	checkStr("apple-geo-standard", ical.NewAppleLocationGeoValue(g1).String())

	rawBin, err := base64.StdEncoding.DecodeString("SGVsbG8gV29ybGQh")
	if err != nil {
		t.Fatal(err)
	}
	checkStr("binary-base64", ical.NewBinaryValue(ical.NewBinaryContent(rawBin)).String())
	checkStr("uri-plain", ical.NewURIValue(mustURI(t, "https://example.org/calendarevent")).String())
	checkStr("quoted-uri", ical.NewQuotedURIValue(mustURI(t, "mailto:alice@example.com")).String())
	checkStr("list-empty", ical.NewListValue().String())
	checkStr("list-escaped", ical.NewListValue(
		ical.NewTextValue("Alpha"),
		ical.NewTextValue("Beta,Gamma"),
		ical.NewTextValue("semi;colon:"),
	).String())
	checkStr("utc-offset-zero", ical.UTCOffsetFromSeconds(0).String())
	checkStr("utc-offset-positive", ical.UTCOffsetFromSeconds(4800).String())
	checkStr("utc-offset-negative", ical.UTCOffsetFromSeconds(-12600).String())

	// Parameter, Property, Component, ContentLine
	pSimple, err := ical.NewParameter("test", ical.NewTextValue("lorem ipsum"))
	if err != nil {
		t.Fatal(err)
	}
	checkStr("parameter-simple", pSimple.String())

	// Diverged parameter quoting case: verify PHP reference and strict RFC 5545 quoting.
	seen["parameter-colon-php-reference"] = true
	if phpParam := decodeFixtureString(t, fixtures["parameter-colon-php-reference"], "parameter-colon-php-reference"); phpParam != "CN=Team: Core" {
		t.Fatalf("unexpected PHP reference fixture: %q", phpParam)
	}
	pColon, err := ical.NewParameter("CN", ical.NewTextValue("Team: Core"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pColon.String(), `CN="Team: Core"`; got != want {
		t.Fatalf("parameter-colon-php-reference: got %q, want %q", got, want)
	}

	propSimple, err := ical.NewProperty("summary", ical.NewTextValue("Standup"))
	if err != nil {
		t.Fatal(err)
	}
	checkStr("property-simple", propSimple.String())

	par1, _ := ical.NewParameter("test", ical.NewTextValue("value"))
	par2, _ := ical.NewParameter("test2", ical.NewTextValue("value2"))
	propMulti, err := ical.NewProperty("lorem", ical.NewTextValue("Ipsum"), par1, par2)
	if err != nil {
		t.Fatal(err)
	}
	checkStr("property-multiple-params", propMulti.String())

	compEmpty, err := ical.NewComponent("VEVENT", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	sEmpty, err := compEmpty.Render()
	if err != nil {
		t.Fatal(err)
	}
	checkStr("component-empty", sEmpty)

	pTest, _ := ical.NewProperty("TEST", ical.NewTextValue("value"))
	pCustom, _ := ical.NewProperty("X-CUSTOM", ical.NewTextValue("value2"))
	compBase, err := ical.NewComponent("VEVENT", []ical.Property{pTest}, nil)
	if err != nil {
		t.Fatal(err)
	}
	compWithProp := compBase.WithProperty(pCustom)
	sWithProp, err := compWithProp.Render()
	if err != nil {
		t.Fatal(err)
	}
	checkStr("component-with-property", sWithProp)

	for _, tc := range []struct {
		id   string
		line string
	}{
		{"content-line-short", "BEGIN:VEVENT"},
		{"content-line-exact-75", "SUMMARY:1234567890123456789012345678901234567890123456789012345678901234567"},
		{"content-line-fold-ascii", "SOMEPROPERTY:somesuperduperlongvaluethatneedstoobefoldedbecauseitistoolongtobedisplayedinasingleline"},
		{"content-line-fold-utf8-2byte-boundary", "SUMMARY:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaéXYZ"},
		{"content-line-fold-utf8-4byte-boundary", "SUMMARY:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa😀XYZ"},
		{"content-line-fold-utf8-multi-lines", "DESCRIPTION:😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀"},
	} {
		cl, err := ical.NewContentLine(tc.line)
		if err != nil {
			t.Fatalf("case %s: NewContentLine: %v", tc.id, err)
		}
		checkStr(tc.id, cl.String())
	}

	assertAllCasesCovered(t, "presentation.json", fixtures, seen)
}

func TestConformanceValidationMatchesPHP(t *testing.T) {
	fixtures := loadFixtureMap(t, "validation.json")
	seen := map[string]bool{}

	type valOut struct {
		OK        bool    `json:"ok"`
		Email     string  `json:"email"`
		URI       string  `json:"uri"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Date      string  `json:"date"`
	}
	decodeVal := func(id string) valOut {
		t.Helper()
		seen[id] = true
		var v valOut
		if err := json.Unmarshal(fixtures[id], &v); err != nil {
			t.Fatalf("case %s: unmarshal: %v", id, err)
		}
		return v
	}

	for _, tc := range []struct {
		id    string
		email string
	}{
		{"email-valid", "alice@example.com"},
		{"email-valid-plus-subdomain", "jane.placeholder+cal@events.example.org"},
		{"email-invalid-double-at", "example@example@example.com"},
		{"email-invalid-missing-domain", "alice@"},
		{"email-invalid-crlf", "alice@example.com\r\nSUMMARY:Injected"},
	} {
		want := decodeVal(tc.id)
		got, err := ical.NewEmailAddress(tc.email)
		if want.OK {
			if err != nil {
				t.Fatalf("case %s: unexpected error: %v", tc.id, err)
			}
			if got.String() != want.Email || got.ToURI().String() != want.URI {
				t.Fatalf("case %s: got (%q, %q), want (%q, %q)", tc.id, got.String(), got.ToURI().String(), want.Email, want.URI)
			}
		} else if err == nil {
			t.Fatalf("case %s: expected error for %q", tc.id, tc.email)
		}
	}

	for _, tc := range []struct {
		id  string
		uri string
	}{
		{"uri-valid-https", "https://example.org/events/2026"},
		{"uri-valid-custom-scheme", "example://directory-entry"},
		{"uri-valid-ldap", "ldap://example.com:6666/o=Example%20Org,c=US???(cn=Jane%20Placeholder)"},
		{"uri-valid-mailto", "mailto:alice@example.com"},
		{"uri-invalid-plain-text", "not-a-valid-uri"},
		{"uri-invalid-crlf", "https://example.com/a\r\nSUMMARY:Injected"},
	} {
		want := decodeVal(tc.id)
		got, err := ical.NewURI(tc.uri)
		if want.OK {
			if err != nil {
				t.Fatalf("case %s: unexpected error: %v", tc.id, err)
			}
			if got.String() != want.URI {
				t.Fatalf("case %s: got %q, want %q", tc.id, got.String(), want.URI)
			}
		} else if err == nil {
			t.Fatalf("case %s: expected error for %q", tc.id, tc.uri)
		}
	}

	for _, tc := range []struct {
		id       string
		lat, lon float64
	}{
		{"geo-valid-bounds", 90.0, -180.0},
		{"geo-invalid-lat-low", -91.0, 0.0},
		{"geo-invalid-lat-high", 91.0, 0.0},
		{"geo-invalid-lon-low", 0.0, -181.0},
		{"geo-invalid-lon-high", 0.0, 181.0},
	} {
		want := decodeVal(tc.id)
		got, err := ical.NewGeographicPosition(tc.lat, tc.lon)
		if want.OK {
			if err != nil {
				t.Fatalf("case %s: unexpected error: %v", tc.id, err)
			}
			if got.Latitude() != want.Latitude || got.Longitude() != want.Longitude {
				t.Fatalf("case %s: got (%v, %v), want (%v, %v)", tc.id, got.Latitude(), got.Longitude(), want.Latitude, want.Longitude)
			}
		} else if err == nil {
			t.Fatalf("case %s: expected error for (%v, %v)", tc.id, tc.lat, tc.lon)
		}
	}

	for _, tc := range []struct {
		id       string
		dateStr  string
		interval string
	}{
		{"date-add-days", "2028-02-28", "P2D"},
		{"date-add-rejects-time", "2028-02-28", "PT1H"},
	} {
		want := decodeVal(tc.id)
		d := ical.NewDate(mustTime(t, "2006-01-02", tc.dateStr, "UTC"))
		got, err := d.Add(mustDuration(t, tc.interval))
		if want.OK {
			if err != nil {
				t.Fatalf("case %s: unexpected error: %v", tc.id, err)
			}
			if ical.NewDateValue(got).String() != want.Date {
				t.Fatalf("case %s: got %q, want %q", tc.id, ical.NewDateValue(got).String(), want.Date)
			}
		} else if err == nil {
			t.Fatalf("case %s: expected error", tc.id)
		}
	}

	assertAllCasesCovered(t, "validation.json", fixtures, seen)
}
