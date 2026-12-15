# Migrating from PHP

Map `eluceo/ical` 2.18.0 classes and methods to `laravel-go-ical` in Go, and review every deliberate difference before switching.

## Before and after

### PHP (`eluceo/ical` 2.18.0)

```php
use DateTimeImmutable;
use DateTimeZone;
use Eluceo\iCal\Domain\Entity\Calendar;
use Eluceo\iCal\Domain\Entity\Event;
use Eluceo\iCal\Domain\ValueObject\DateTime;
use Eluceo\iCal\Domain\ValueObject\TimeSpan;
use Eluceo\iCal\Domain\ValueObject\Timestamp;
use Eluceo\iCal\Domain\ValueObject\UniqueIdentifier;
use Eluceo\iCal\Presentation\Factory\CalendarFactory;

$utc = new DateTimeZone('UTC');
$event = (new Event(new UniqueIdentifier('event-1')))
    ->touch(new Timestamp(new DateTimeImmutable('2030-12-24 12:15:00', $utc)))
    ->setSummary('Release planning')
    ->setOccurrence(new TimeSpan(
        new DateTime(new DateTimeImmutable('2030-12-24 12:15:00', $utc), true),
        new DateTime(new DateTimeImmutable('2030-12-24 13:45:00', $utc), true),
    ));

$calendar = new Calendar([$event]);
$ics = (string) (new CalendarFactory())->createCalendar($calendar);
```

### Go (`laravel-go-ical`)

```go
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
```

## API mapping

| PHP (`eluceo/ical` 2.18.0) | Go (`laravel-go-ical`) |
| --- | --- |
| `new Calendar($events)` | `ical.NewCalendar(events...)` / `ical.NewCalendarWithEvents(events)` |
| `new EventsArray($events)` | `ical.NewEventsSlice(events...)` |
| `new EventsGenerator($gen)` | `ical.NewEventsGenerator(seq)` |
| `new Event($uid)` | `ical.NewEvent(ical.WithUID(uid))` |
| `$event->touch($ts)` | `event.Touch(ts)` |
| `new UniqueIdentifier($id)` / `::createRandom()` | `ical.NewUniqueIdentifier(id)` / `ical.NewRandomUniqueIdentifier()` |
| `new Timestamp($dt)` | `ical.NewTimestamp(t)` / `ical.NewTimestampNow()` |
| `new Date($dt)` | `ical.NewDate(t)` / `ical.NewDateYMD(y, m, d)` |
| `new DateTime($dt, $applyTz)` | `ical.NewDateTime(t, applyTz)` |
| `new DateInterval('P1D')` | `ical.ParseDuration("P1D")` / `ical.NewDuration(...)` / `ical.DurationFromTime(d)` |
| `new SingleDay($d)` / `MultiDay` / `TimeSpan` | `ical.NewSingleDay(d)` / `ical.NewMultiDay(a, b)` / `ical.NewTimeSpan(a, b)` |
| `new Location($loc, $title)` | `ical.NewLocation(loc, title)` |
| `new GeographicPosition($lat, $lon)` | `ical.NewGeographicPosition(lat, lon)` |
| `new Organizer($email, $cn, $dir, $sentBy)` | `ical.NewOrganizer(email, opts...)` |
| `new Attendee($email)` | `ical.NewAttendee(email)` |
| `new Attachment($uriOrBin, $mime)` | `ical.NewURIAttachment(u, mime)` / `ical.NewBinaryAttachment(bin, mime)` |
| `new Alarm($action, $trigger)` | `ical.NewAlarm(action, trigger)` |
| `TimeZone::createFromPhpDateTimeZone($tz, $b, $e)` | `ical.NewTimeZoneFromLocation(loc, begin, end)` |
| `new CalendarFactory()` / `->createCalendar($cal)` | `ical.NewCalendarFactory()` / `factory.CreateCalendar(cal)` |
| Subclassing `EventFactory` for custom properties | `ical.NewEventFactory(ical.WithEventCustomizer(fn))` |

## Deliberate differences

1. **Strict RFC 5545 parameter quoting**: `Parameter` strips ASCII control characters and double quotes (`"`) from parameter values and wraps values containing `:`, `;`, or `,` in double quotes without backslash-escaping. Safe parameter values without `:`, `;`, `,`, `"`, `\`, or ASCII control characters stay byte-identical.
2. **Quoted `ORGANIZER` `DIR` and `SENT-BY` parameters**: `EventFactory` renders `ORGANIZER` `DIR` and `SENT-BY` parameters as double-quoted URIs (`DIR="..."`, `SENT-BY="..."`), matching RFC 5545 Section 3.2 and `ATTENDEE` formatting.
3. **`Attendee` `RSVP` when set to `false`**: `SetResponseNeededFromAttendee(true)` emits `RSVP=TRUE`, while `SetResponseNeededFromAttendee(false)` omits the `RSVP` parameter (the RFC 5545 default is `FALSE`).
4. **IANA `VTIMEZONE` onset times**: `NewTimeZoneFromLocation` emits each transition's `DTSTART` in pre-transition local wall time (`TZOFFSETFROM`) per RFC 5545 Section 3.6.5, treats the interval as half-open `[begin, end)`, and omits synthetic tzdata range boundaries.
5. **Event `URL` and `DURATION` formatting**: `Event.SetURL` renders as a `URI` value without backslash-escaping `,` or `;`, and `DurationValue` emits explicit `0M` between hours and seconds (for example `PT1H0M2S`) per RFC 5545 Section 3.3.6.
6. **RFC 5545 / RFC 6068 encoding and strict validation**: `NewComponent`, `NewProperty`, and `NewParameter` require RFC 5545 names (`[A-Za-z0-9-]+`); `NewContentLine` rejects raw CR, LF, NUL, and invalid UTF-8; `EmailAddress.ToURI()` percent-encodes RFC 6068 reserved and URI-invalid local-part characters; `AbsoluteDateTimeTrigger` always emits UTC (`Z`); `AttendeeFactory` allows at most one `SENT-BY` address; and `DateTimeFactory` rejects unnamed fixed-offset `TZID`s.
7. **Typed errors instead of exceptions**: validation and rendering return Go `error` values inspectable with `errors.Is` rather than throwing `InvalidArgumentException` or `BadMethodCallException`.
