# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-15

### Added

- Stdlib-only RFC 5545 domain model (`Calendar`, `Event`, `TimeZone`, `Alarm`, `Attendee`, `Organizer`, `Location`, `Attachment`, occurrences, and value objects) and presentation renderer with UTF-8-safe 75-octet folding, CRLF line endings, strict parameter quoting, and injection guards.
- `laravelical` adapter for `go.laravel.com` v0.3.0 providing `text/calendar` HTTP responses, RFC 6266 downloads, and `go.laravel.com/mail` calendar invite attachments with synchronized iTIP `METHOD` handling.
- Parity verification against 110 PHP 8.5 fixtures from `eluceo/ical` 2.18.0 (64 abilities: 56 covered, 8 RFC 5545/6068 divergences) and full user documentation.
