# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-ical v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-ical@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-ical v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-ical v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-ical@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-ical v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-15

### Added

- Stdlib-only RFC 5545 domain model (`Calendar`, `Event`, `TimeZone`, `Alarm`, `Attendee`, `Organizer`, `Location`, `Attachment`, occurrences, and value objects) and presentation renderer with UTF-8-safe 75-octet folding, CRLF line endings, strict parameter quoting, and injection guards.
- `laravelical` adapter for `go.laravel.com` v0.3.0 providing `text/calendar` HTTP responses, RFC 6266 downloads, and `go.laravel.com/mail` calendar invite attachments with synchronized iTIP `METHOD` handling.
- Parity verification against 110 PHP 8.5 fixtures from `eluceo/ical` 2.18.0 (64 abilities: 56 covered, 8 RFC 5545/6068 divergences) and full user documentation.
