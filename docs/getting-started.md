# Getting started

Install `laravel-go-ical` in a Go 1.27 or newer project to generate RFC 5545 `.ics` calendars, serve HTTP feeds, and attach invites to Laravel for Go emails.

## Prerequisites

- Go 1.27 or newer.
- Optional: Laravel for Go (`go.laravel.com v0.4.0`) if you import the `laravelical` adapter package. The root `ical` package uses only the Go standard library.

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-ical
```

## Render your first calendar

Create an event with an explicit UID and timestamp (or let `ical.NewEvent()` generate a random UID and current UTC `DTSTAMP`), place it in a `Calendar`, and call `ical.RenderCalendar`:

```go
package main

import (
	"fmt"
	"time"

	"github.com/bowerbird-si/laravel-go-ical"
)

func main() {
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
	fmt.Print(ics)
}
```

`ical.RenderCalendar` outputs RFC 5545 lines folded at 75 UTF-8 octets with CRLF (`\r\n`) line endings:

```text
BEGIN:VCALENDAR
PRODID:-//eluceo/ical//2.0/EN
VERSION:2.0
CALSCALE:GREGORIAN
BEGIN:VEVENT
UID:event-1
DTSTAMP:20301224T121500Z
SUMMARY:Release planning
DTSTART:20301224T121500Z
DTEND:20301224T134500Z
END:VEVENT
END:VCALENDAR
```

## Serve a calendar in Laravel for Go

Import `github.com/bowerbird-si/laravel-go-ical/laravelical` to return a `text/calendar; charset=utf-8` response from a route handler:

```go
route.Get("/events/release.ics", func(r *web.Request) *web.Response {
	res, err := laravelical.Download(calendar, "release.ics")
	if err != nil {
		return web.Fail(err)
	}
	return res
})
```

To configure an application-wide `PRODID`, default iTIP method, or default attachment filename, register `laravelical.New(...)` in your `laravel.Options.Packages` slice and call `laravelical.From(r)`.

## Next

- [Domain and presentation](domain-and-presentation.md) covers occurrences, timezones, alarms, attendees, organizers, locations, attachments, and custom properties.
- [Laravel integration](laravel.md) covers HTTP responses, RFC 6266 downloads, and `go.laravel.com/mail` attachments.
- [Cookbook](cookbook.md) provides complete end-to-end recipes.
