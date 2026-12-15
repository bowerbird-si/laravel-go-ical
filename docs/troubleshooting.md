# Troubleshooting

Diagnose common sentinel errors, timezone formatting surprises, and test-determinism issues when generating `.ics` output with `laravel-go-ical`.

## `ical.ErrInvalidEmail` or `ical.ErrInvalidURI`

- **Symptom:** `NewEmailAddress` or `NewURI` fails on a value you expected to work.
- **Cause:** `NewEmailAddress` validates standard RFC 5321/5322 address syntax and rejects whitespace, quotes, and control characters. `NewURI` requires an explicit RFC 3986 scheme (such as `https://`, `ldap://`, or `example://`) and rejects whitespace, double quotes, and control characters.
- **Fix:** Normalize or percent-encode user-supplied URLs before calling `NewURI`, and trim whitespace around e-mail addresses before calling `NewEmailAddress`.

## `ical.ErrInvalidIdentifier` or `ical.ErrInvalidContentLine`

- **Symptom:** `NewComponent`, `NewProperty`, `NewParameter`, `NewContentLine`, or `NewRawValue` returns an error.
- **Cause:** Component, property, and parameter names must match `[A-Za-z0-9-]+`. Raw content lines and `RawValue` values cannot contain raw CR (`\r`), LF (`\n`), or NUL (`\x00`).
- **Fix:** Use `NewTextValue` for multi-line user text (which escapes `\n` as `\n` and strips `\r` and other control characters). Reserve `NewRawValue` for pre-validated single-line structured values such as `RRULE`.

## `ical.ErrInvalidDateArithmetic`

- **Symptom:** `date.Add(duration)` returns `ical.ErrInvalidDateArithmetic`.
- **Cause:** Adding hours, minutes, or seconds to an all-day `Date` value is disallowed, matching `eluceo/ical`.
- **Fix:** Pass a date-only `Duration` (years, months, days) or use `DateTime` for sub-day arithmetic.

## `ical.ErrEventsGeneratorImmutable`

- **Symptom:** `cal.TryAddEvent(ev)` returns `ical.ErrEventsGeneratorImmutable`.
- **Cause:** The calendar was created with `NewCalendarWithEvents(NewEventsGenerator(seq))`, which streams events lazily and cannot accept appended events.
- **Fix:** Yield all events from the generator function, or construct the calendar with `NewCalendar(...)` / `NewEventsSlice(...)` when you need mutable event lists.

## `DTSTART` has no `TZID` parameter

- **Symptom:** `DTSTART` renders as `20301224T121500` or `20301224T121500Z` without `TZID=...`.
- **Cause:** `NewDateTime(t, false)` creates a floating local time (no `Z` and no `TZID`). `NewDateTime(t, true)` with `time.UTC` emits a trailing `Z` without `TZID`, per RFC 5545.
- **Fix:** Load a named IANA location (`time.LoadLocation("Europe/Berlin")`), construct `t` in that location, pass `applyTimeZone = true`, and add a matching `TimeZone` to the calendar with `NewTimeZoneFromLocation`.

## Non-deterministic `UID` and `DTSTAMP` in tests

- **Symptom:** Snapshot or golden tests fail because `UID` and `DTSTAMP` change on every run.
- **Cause:** `ical.NewEvent()` defaults to a random 16-byte hex `UID` (`crypto/rand`) and `time.Now().UTC()` for `DTSTAMP`.
- **Fix:** Pass `ical.WithUID(...)` (or `ical.WithUIDGenerator(...)`) and `ical.WithClock(...)` to `ical.NewEvent(...)`, or call `event.Touch(fixedTimestamp)` in tests.

## Go `Example` output differs on CRLF

- **Symptom:** A Go `Example` test fails because `ical.RenderCalendar` emits `\r\n` while Go's `// Output:` block compares `\n`.
- **Cause:** RFC 5545 requires CRLF (`\r\n`) line separators.
- **Fix:** Keep `\r\n` for production output, and normalize with `strings.ReplaceAll(ics, "\r\n", "\n")` only when printing inside a Go `// Output:` example test.
