package ical_test

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-ical"
)

func TestCookbookMeetingInviteWithTimeZoneAndAlarm(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.June, 10, 14, 0, 0, 0, berlin)
	end := time.Date(2026, time.June, 10, 15, 0, 0, 0, berlin)

	orgEmail, err := ical.NewEmailAddress("organizer@example.com")
	if err != nil {
		t.Fatal(err)
	}
	attEmail, err := ical.NewEmailAddress("attendee@example.com")
	if err != nil {
		t.Fatal(err)
	}
	pos, err := ical.NewGeographicPosition(52.520008, 13.404954)
	if err != nil {
		t.Fatal(err)
	}
	loc := ical.NewLocation("Conference Room B", "HQ Berlin").WithGeographicPosition(pos)
	org := ical.NewOrganizer(orgEmail, ical.WithOrganizerDisplayName("Ops Team"))
	att := ical.NewAttendee(attEmail).
		SetDisplayName("Jane Van Placeholder").
		SetRole(ical.RoleTypeReqParticipant).
		SetParticipationStatus(ical.ParticipationStatusNeedsAction).
		SetResponseNeededFromAttendee(true)

	reminder, err := ical.ParseDuration("-PT15M")
	if err != nil {
		t.Fatal(err)
	}
	alarm := ical.NewAlarm(ical.NewDisplayAction("Meeting starts in 15 minutes"), ical.NewRelativeTrigger(reminder))

	ev := ical.NewEvent(
		ical.WithUID(ical.NewUniqueIdentifier("meeting-2026-06-10")),
		ical.WithClock(func() time.Time { return time.Date(2026, time.June, 1, 9, 0, 0, 0, time.UTC) }),
	).
		SetSummary("Architecture review").
		SetDescription("Review Q3 roadmap.\nBring notes.").
		SetOccurrence(ical.NewTimeSpan(ical.NewDateTime(start, true), ical.NewDateTime(end, true))).
		SetLocation(&loc).
		SetOrganizer(&org).
		AddAttendee(att).
		AddAlarm(alarm)

	tz, err := ical.NewTimeZoneFromLocation(
		berlin,
		time.Date(2026, time.January, 1, 0, 0, 0, 0, berlin),
		time.Date(2027, time.January, 1, 0, 0, 0, 0, berlin),
	)
	if err != nil {
		t.Fatal(err)
	}

	ics, err := ical.RenderCalendar(ical.NewCalendar(ev).AddTimeZone(tz))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"DTSTART;TZID=Europe/Berlin:20260610T140000\r\n",
		"DTEND;TZID=Europe/Berlin:20260610T150000\r\n",
		"DESCRIPTION:Review Q3 roadmap.\\nBring notes.\r\n",
		"BEGIN:VALARM\r\n",
		"TRIGGER:-PT15M\r\n",
		"BEGIN:VTIMEZONE\r\n",
		"TZID:Europe/Berlin\r\n",
	} {
		if !strings.Contains(ics, want) {
			t.Errorf("missing %q in cookbook invite:\n%s", want, ics)
		}
	}
}

func TestCookbookStreamingHolidayFeed(t *testing.T) {
	writeHolidayFeed := func(w io.Writer, dates []time.Time, stampedAt time.Time) error {
		ts := ical.NewTimestamp(stampedAt)
		gen := ical.NewEventsGenerator(func(yield func(*ical.Event) bool) {
			for i, d := range dates {
				ev := ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier(fmt.Sprintf("holiday-%d", i)))).
					Touch(ts).
					SetSummary("Company holiday").
					SetOccurrence(ical.NewSingleDay(ical.NewDate(d)))
				if !yield(ev) {
					return
				}
			}
		})
		cal := ical.NewCalendarWithEvents(gen).SetCalName("Company Holidays")
		comp, err := ical.NewCalendarFactory().CreateCalendar(cal)
		if err != nil {
			return err
		}
		_, err = comp.WriteTo(w)
		return err
	}

	var buf bytes.Buffer
	dates := []time.Time{
		time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC),
	}
	if err := writeHolidayFeed(&buf, dates, time.Date(2026, time.January, 1, 8, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "X-WR-CALNAME:Company Holidays\r\n") ||
		!strings.Contains(got, "UID:holiday-0\r\n") ||
		!strings.Contains(got, "UID:holiday-1\r\n") {
		t.Fatalf("unexpected streamed feed:\n%s", got)
	}
}

func TestCookbookCustomRecurrenceProperties(t *testing.T) {
	ts := ical.NewTimestamp(time.Date(2026, time.January, 5, 9, 0, 0, 0, time.UTC))
	cal := ical.NewCalendar(
		ical.NewEvent(ical.WithUID(ical.NewUniqueIdentifier("standup-1"))).
			Touch(ts).
			SetSummary("Team standup"),
	)

	rruleVal, err := ical.NewRawValue("FREQ=WEEKLY;BYDAY=MO,WE;COUNT=6")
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

	eventFactory := ical.NewEventFactory(ical.WithEventCustomizer(
		func(_ *ical.Event, comp *ical.Component) (*ical.Component, error) {
			return comp.WithProperty(rruleProp).WithProperty(transpProp), nil
		},
	))
	calFactory := ical.NewCalendarFactory(ical.WithEventFactory(eventFactory))
	comp, err := calFactory.CreateCalendar(cal)
	if err != nil {
		t.Fatal(err)
	}
	got, err := comp.Render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "RRULE:FREQ=WEEKLY;BYDAY=MO,WE;COUNT=6\r\n") ||
		!strings.Contains(got, "TRANSP:OPAQUE\r\n") {
		t.Fatalf("unexpected custom recurrence output:\n%s", got)
	}
}
