# laravel-go-ical

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-ical/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-ical/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-ical) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-ical/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20110%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`eluceo/ical`](https://github.com/markuspoerschke/iCal): RFC 5545 iCalendar builder and renderer for Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-ical
```

```go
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
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [eluceo/ical](https://github.com/markuspoerschke/iCal) 2.18.0 (commit `3b5c4e1c8b10`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 64 | 56 | 8 | 0 | 110 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-ical/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Organizer `DIR` and `SENT-BY` quoting (`organizer-directory-and-sender`)**: `ORGANIZER` `DIR` and `SENT-BY` URI parameters are enclosed in double quotes (`DIR="..."`, `SENT-BY="..."`), matching RFC 5545 Section 3.2.
- **Attendee `RSVP` when set to `false` (`attendee-rsvp`)**: `SetResponseNeededFromAttendee(true)` emits `RSVP=TRUE`, while `SetResponseNeededFromAttendee(false)` omits the `RSVP` parameter (whose default under RFC 5545 is `FALSE`).
- **RFC 5545 parameter quoting (`parameter-quoting`)**: text parameters strip ASCII control characters and double quotes (`"`), and enclose values containing `:`, `;`, or `,` in double quotes without backslash-escaping. Safe parameter values without `:`, `;`, `,`, `"`, `\`, or ASCII control characters remain byte-identical.
- **IANA `VTIMEZONE` onset times (`timezone-iana`)**: `NewTimeZoneFromLocation` emits each transition's `DTSTART` in pre-transition local wall time (`TZOFFSETFROM`) per RFC 5545 Section 3.6.5, treats the interval as half-open `[begin, end)`, and omits synthetic tzdata range boundaries.
- **Event `URL` rendering (`event-url`)**: `Event.SetURL` renders `URL` as an RFC 5545 `URI` value without backslash-escaping commas or semicolons.
- **RFC 5545 `DURATION` hours and seconds (`duration-value`)**: durations with hours and seconds but zero minutes include `0M` (for example `PT1H0M2S`) per RFC 5545 Section 3.3.6.
- **RFC 5545 / RFC 6068 encoding and strict validation**: constructors and renderers return Go `error` values inspectable with `errors.Is`, enforce RFC 5545 `[A-Za-z0-9-]+` names, reject raw CR, LF, NUL, and invalid UTF-8 in content lines, percent-encode RFC 6068 reserved and URI-invalid local-part characters in `EmailAddress.ToURI()`, require UTC on absolute alarm triggers, allow at most one `SENT-BY` per attendee, and reject unnamed fixed-offset `TZID`s.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/laravel-go-ical/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-ical` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
41 tests · 110 PHP fixtures · 3 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-ical`](https://github.com/bowerbird-si/laravel-rust-ical): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [eluceo/ical](https://github.com/markuspoerschke/iCal). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
