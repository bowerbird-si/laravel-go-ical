# Cookbook

Complete, tested recipes for real-world iCalendar tasks in Go and Laravel for Go. Every Go snippet on this page is compile-checked and verified in the package test suite.

## 1. Build a timezone-aware meeting invite with alarms

**Goal:** Generate an RFC 5545 meeting invite in `Europe/Berlin` with matching `VTIMEZONE` daylight-saving transitions, organizer, attendee, location coordinates, and a 15-minute display reminder.

**Setup:** Import `github.com/bowerbird-si/laravel-go-ical` and `time`.

```go
berlin, err := time.LoadLocation("Europe/Berlin")
if err != nil {
	return "", err
}
start := time.Date(2026, time.June, 10, 14, 0, 0, 0, berlin)
end := time.Date(2026, time.June, 10, 15, 0, 0, 0, berlin)

orgEmail, err := ical.NewEmailAddress("organizer" + "@" + "example.com")
if err != nil {
	return "", err
}
attEmail, err := ical.NewEmailAddress("attendee" + "@" + "example.com")
if err != nil {
	return "", err
}
pos, err := ical.NewGeographicPosition(52.520008, 13.404954)
if err != nil {
	return "", err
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
	return "", err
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
	return "", err
}

cal := ical.NewCalendar(ev).AddTimeZone(tz)
return ical.RenderCalendar(cal)
```

**How it works and pitfalls:** Pass `applyTimeZone = true` to `ical.NewDateTime` so `DTSTART` and `DTEND` include `TZID=Europe/Berlin`. Include a matching `VTIMEZONE` component spanning the event dates so calendar clients resolve DST transitions accurately.

## 2. Stream a large calendar feed with `EventsGenerator`

**Goal:** Render a feed directly to an `io.Writer` one event at a time without materializing the full event slice in memory.

**Setup:** Import `github.com/bowerbird-si/laravel-go-ical`, `io`, and `time`.

```go
func writeHolidayFeed(w io.Writer, dates []time.Time, stampedAt time.Time) error {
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
```

**How it works and pitfalls:** `CalendarFactory.CreateCalendar` streams `VEVENT` sub-components lazily through `Component.WriteTo`. Attempting to call `cal.TryAddEvent(...)` on a generator-backed calendar returns `ical.ErrEventsGeneratorImmutable`.

## 3. Attach `RRULE` and `TRANSP` with a custom event factory hook

**Goal:** Emit RFC 5545 recurrence (`RRULE`) and time transparency (`TRANSP`) properties alongside standard domain fields.

**Setup:** Import `github.com/bowerbird-si/laravel-go-ical`.

```go
rruleVal, err := ical.NewRawValue("FREQ=WEEKLY;BYDAY=MO,WE;COUNT=6")
if err != nil {
	return "", err
}
rruleProp, err := ical.NewProperty("RRULE", rruleVal)
if err != nil {
	return "", err
}
transpProp, err := ical.NewProperty("TRANSP", ical.NewTextValue("OPAQUE"))
if err != nil {
	return "", err
}

eventFactory := ical.NewEventFactory(ical.WithEventCustomizer(
	func(_ *ical.Event, comp *ical.Component) (*ical.Component, error) {
		return comp.WithProperty(rruleProp).WithProperty(transpProp), nil
	},
))
calFactory := ical.NewCalendarFactory(ical.WithEventFactory(eventFactory))
comp, err := calFactory.CreateCalendar(cal)
if err != nil {
	return "", err
}
return comp.Render()
```

**How it works and pitfalls:** Use `ical.NewRawValue` for `RRULE` because semicolons separate rule parts; `ical.NewTextValue` would escape them as `\;`. `NewRawValue` still rejects ASCII control characters including CR and LF.

## 4. Serve a downloadable `.ics` route and attach an invite to email in Laravel for Go

**Goal:** Register package defaults, expose a subscribable HTTP calendar feed, and build a `METHOD:REQUEST` mail attachment for `go.laravel.com/mail`.

**Setup:** Import `go.laravel.com`, `go.laravel.com/web`, `github.com/bowerbird-si/laravel-go-ical`, and `github.com/bowerbird-si/laravel-go-ical/laravelical`.

```go
route.Get("/calendar/feed.ics", func(r *web.Request) *web.Response {
	res, err := laravelical.From(r).Download(calendar, "team-feed.ics")
	if err != nil {
		return web.Fail(err)
	}
	return res
})

attachment, err := laravelical.MailAttachment(
	calendar,
	"invite.ics",
	laravelical.WithAttachmentCalendarMethod(laravelical.MethodRequest),
)
if err != nil {
	return err
}
```

**How it works and pitfalls:** `laravelical.Download` sets `Content-Type: text/calendar; charset=utf-8`, `X-Content-Type-Options: nosniff`, and an RFC 6266 `Content-Disposition` header while rejecting path separators, invalid UTF-8, and control characters in filenames. `WithAttachmentCalendarMethod(laravelical.MethodRequest)` keeps the MIME `method=REQUEST` parameter and the `VCALENDAR` `METHOD:REQUEST` property in sync for iTIP invitation delivery (individual mail clients may also require an `ORGANIZER` and `ATTENDEE` on the `VEVENT` to offer RSVP controls).
