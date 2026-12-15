package ical_test

import (
	"fmt"
	"strings"
	"time"

	"github.com/bowerbird-si/laravel-go-ical"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	start := time.Date(2030, time.December, 24, 12, 15, 0, 0, time.UTC)
	end := time.Date(2030, time.December, 24, 13, 45, 0, 0, time.UTC)

	event := ical.NewEvent(
		ical.WithUID(ical.NewUniqueIdentifier("event-1")),
		ical.WithClock(func() time.Time { return start }),
	).
		SetSummary("Release planning").
		SetOccurrence(ical.NewTimeSpan(
			ical.NewDateTime(start, true),
			ical.NewDateTime(end, true),
		))

	calendar := ical.NewCalendar(event)
	ics, err := ical.RenderCalendar(calendar)
	if err != nil {
		panic(err)
	}
	fmt.Print(strings.ReplaceAll(ics, "\r\n", "\n"))
	// Output:
	// BEGIN:VCALENDAR
	// PRODID:-//eluceo/ical//2.0/EN
	// VERSION:2.0
	// CALSCALE:GREGORIAN
	// BEGIN:VEVENT
	// UID:event-1
	// DTSTAMP:20301224T121500Z
	// SUMMARY:Release planning
	// DTSTART:20301224T121500Z
	// DTEND:20301224T134500Z
	// END:VEVENT
	// END:VCALENDAR
}
