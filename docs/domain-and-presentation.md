# Domain and presentation

Build RFC 5545 calendars with typed Go domain entities and value objects, then render them through presentation factories with UTF-8-safe 75-octet folding and CRLF output.

## Architecture

The root `ical` package separates domain modeling from RFC 5545 serialization, matching `eluceo/ical`:

- **Domain layer**: `Calendar`, `Event`, `Attendee`, `TimeZone`, `EventsSlice`, `EventsGenerator`, and immutable value objects (`UniqueIdentifier`, `Timestamp`, `Date`, `DateTime`, `Duration`, `SingleDay`, `MultiDay`, `TimeSpan`, `EmailAddress`, `URI`, `Member`, `GeographicPosition`, `Location`, `Organizer`, `Category`, `BinaryContent`, `Attachment`, `Alarm`, `TimeZoneTransition`).
- **Presentation layer**: `Component`, `Property`, `Parameter`, `ContentLine`, typed `Value` formatters, and factories (`CalendarFactory`, `EventFactory`, `AlarmFactory`, `AttendeeFactory`, `DateTimeFactory`, `TimeZoneFactory`).

Every constructor validates its domain invariants up front and returns a typed sentinel error on invalid input.

## Calendar metadata and event collections

`ical.NewCalendar(events...)` sets `PRODID` to `ical.DefaultProductIdentifier` (`-//eluceo/ical//2.0/EN`), `VERSION` to `2.0`, and `CALSCALE` to `GREGORIAN`.

Optional calendar properties:

- `SetProductIdentifier(prodID)` overrides `PRODID`.
- `SetCalName(name)` emits `X-WR-CALNAME`.
- `SetCalDescription(desc)` emits `X-WR-CALDESC`.
- `SetPublishedTTL(&duration)` emits `X-PUBLISHED-TTL`.
- `AddTimeZone(tz)` appends a `VTIMEZONE` component (rendered after `VEVENT` components).

To stream large feeds without holding every event in memory, construct a calendar with `ical.NewCalendarWithEvents(ical.NewEventsGenerator(seq))`. Calling `TryAddEvent` on a generator-backed calendar returns `ical.ErrEventsGeneratorImmutable`.

## Event occurrences and timezones

Choose one of three `Occurrence` types for an event:

- `ical.NewSingleDay(ical.NewDateYMD(2030, time.December, 24))` emits `DTSTART;VALUE=DATE:20301224`.
- `ical.NewMultiDay(firstDay, lastDay)` emits `DTSTART;VALUE=DATE:...` and `DTEND;VALUE=DATE:...` with `DTEND` set to `lastDay + 1 day` per RFC 5545.
- `ical.NewTimeSpan(begin, end)` emits `DTSTART` and `DTEND` using `DateTime`:
  - `ical.NewDateTime(t, true)` with `time.UTC` renders `YYYYMMDDTHHMMSSZ` (no `TZID`).
  - `ical.NewDateTime(t, true)` with a named IANA `*time.Location` (such as `Europe/Berlin`) renders `TZID=Europe/Berlin:YYYYMMDDTHHMMSS`.
  - `ical.NewDateTime(t, false)` renders floating local time (`YYYYMMDDTHHMMSS`) without `Z` or `TZID`.

To include matching `VTIMEZONE` definitions for a location over a date range, call `ical.NewTimeZoneFromLocation(loc, begin, end)`. It uses Go's `time.Time.ZoneBounds()` to emit the initial state at `begin` plus every standard/daylight transition through `end`.

## Locations, organizers, attendees, attachments, and alarms

- **Location**: `ical.NewLocation(address, title)` emits `LOCATION`. Attach coordinates via `.WithGeographicPosition(pos)` (validated within `[-90, 90]` and `[-180, 180]`) to also emit `GEO` and `X-APPLE-STRUCTURED-LOCATION`.
- **Organizer**: `ical.NewOrganizer(email, ical.WithOrganizerDisplayName(...), ical.WithOrganizerDirectoryEntry(...), ical.WithOrganizerSentBy(...))` emits `ORGANIZER` with quoted `DIR` and `SENT-BY` parameters.
- **Attendee**: `ical.NewAttendee(email)` supports `CUTYPE`, `MEMBER`, `ROLE`, `PARTSTAT`, `RSVP` (emitted as `RSVP=TRUE` only when `true`), `DELEGATED-TO`, `DELEGATED-FROM`, `SENT-BY`, `CN`, `DIR`, and `LANGUAGE`.
- **Attachments**: `ical.NewURIAttachment(uri, mimeType)` emits `ATTACH` with a URI value; `ical.NewBinaryAttachment(ical.NewBinaryContent(bytes), mimeType)` emits `ATTACH` with `ENCODING=BASE64;VALUE=BINARY`.
- **Alarms**: `ical.NewAlarm(action, trigger)` supports `AudioAction`, `DisplayAction`, and `EmailAction`, paired with `AbsoluteDateTimeTrigger` or `RelativeTrigger` (defaulting to start, switchable via `.WithRelationToEnd()`), and optional `.WithRepeat(count, interval)`.

## Custom properties and recurrence metadata

Attach RFC 5545 properties outside the core domain structs—such as `RRULE`, `EXDATE`, `TRANSP`, or `X-*` extensions—using `ical.WithEventCustomizer` or `ical.WithCalendarCustomizer`:

- Use `ical.NewRawValue("FREQ=WEEKLY;BYDAY=MO;COUNT=10")` when structural semicolons must not be backslash-escaped.
- Use `ical.NewTextValue(...)` for free-form text properties.
- Both `Component.WithProperty` and `Component.WithComponent` clone the component without mutating the original.

## Escaping and 75-octet folding

- `TextValue` escapes `\`, `;`, `,`, and `\n` (`\n` becomes literal `\n`), preserves literal `\n` like PHP's `TextValue`, and strips ASCII control characters (`0x00`-`0x09`, `0x0b`-`0x1f`, `0x7f`).
- `ContentLine` folds any line longer than 75 UTF-8 octets on rune boundaries, inserting `\r\n ` (CRLF + single space) so no line exceeds 75 bytes and no multi-byte UTF-8 rune is split.
