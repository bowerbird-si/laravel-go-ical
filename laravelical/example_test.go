package laravelical_test

import (
	"fmt"
	"time"

	"github.com/bowerbird-si/laravel-go-ical"
	"github.com/bowerbird-si/laravel-go-ical/laravelical"
)

func ExampleDownload() {
	start := time.Date(2030, time.December, 24, 12, 15, 0, 0, time.UTC)
	end := time.Date(2030, time.December, 24, 13, 45, 0, 0, time.UTC)
	event := ical.NewEvent(
		ical.WithUID(ical.NewUniqueIdentifier("example-download")),
		ical.WithClock(func() time.Time { return start }),
	).
		SetSummary("Design review").
		SetOccurrence(ical.NewTimeSpan(
			ical.NewDateTime(start, true),
			ical.NewDateTime(end, true),
		))

	res, err := laravelical.Download(ical.NewCalendar(event), "design-review.ics")
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Header.Get("Content-Type"))
	fmt.Println(res.Header.Get("Content-Disposition"))
	// Output:
	// text/calendar; charset=utf-8
	// attachment; filename="design-review.ics"
}

func ExampleMailAttachment() {
	start := time.Date(2030, time.December, 24, 12, 15, 0, 0, time.UTC)
	event := ical.NewEvent(
		ical.WithUID(ical.NewUniqueIdentifier("example-invite")),
		ical.WithClock(func() time.Time { return start }),
	).
		SetSummary("Onboarding call").
		SetOccurrence(ical.NewSingleDay(ical.NewDate(start)))

	att, err := laravelical.MailAttachment(
		ical.NewCalendar(event),
		"invite.ics",
		laravelical.WithAttachmentCalendarMethod(laravelical.MethodRequest),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(att.Name())
	fmt.Println(att.ContentType())
	// Output:
	// invite.ics
	// text/calendar; charset=utf-8; method=REQUEST
}
