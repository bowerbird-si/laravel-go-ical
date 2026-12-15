# Laravel integration

Serve `text/calendar` HTTP responses, RFC 6266 file downloads, and `go.laravel.com/mail` calendar invite attachments from Laravel for Go v0.3.0 applications.

## Package registration

All top-level helpers in `laravelical` work out of the box with default settings. To configure application-wide defaults, register `laravelical.New(...)` in `laravel.Options.Packages`:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelical.New(func(cfg *laravelical.Config) {
			cfg.ProductIdentifier = "-//Example App//Calendar//EN"
			cfg.DefaultMethod = laravelical.MethodPublish
			cfg.DefaultFilename = "calendar.ics"
		}),
	},
})
```

Inside a handler, call `laravelical.From(r)` to obtain the request-scoped `*laravelical.Service` and `laravelical.ConfigFrom(r)` to inspect the active configuration. If the package is not registered or `r` is nil, `From(r)` falls back to `laravelical.DefaultConfig()`.

## HTTP responses and downloads

`laravelical` provides four HTTP helpers that return `(*web.Response, error)`:

- `Response(cal, opts...)`: returns `200 OK` with `Content-Type: text/calendar; charset=utf-8` and `X-Content-Type-Options: nosniff`.
- `Download(cal, filename, opts...)`: adds a validated `Content-Disposition: attachment; filename="..."` header (plus RFC 6266 `filename*=UTF-8''...` for non-ASCII names).
- `ComponentResponse(comp, opts...)` and `DownloadComponent(comp, filename, opts...)`: render a pre-built `*ical.Component`.

### Response options

| Option | Effect |
| --- | --- |
| `WithFactory(f)` | Overrides the `*ical.CalendarFactory` used to render the calendar |
| `WithMethod(m)` | Sets `; method=<M>` on `Content-Type` and synchronizes `METHOD:<M>` on `VCALENDAR` (rejecting conflicts) |
| `WithCalendarMethod(m)` | Alias for `WithMethod(m)` that synchronizes both `Content-Type` and `VCALENDAR` `METHOD` |
| `WithFilename(name)` | Sets `Content-Disposition: attachment` for `name` |
| `WithInlineDisposition(name)` | Sets `Content-Disposition: inline` for `name` |

## Mail attachments

Use `laravelical.MailAttachment` or `laravelical.ComponentAttachment` to attach rendered calendars to `go.laravel.com/mail` messages:

```go
att, err := laravelical.MailAttachment(
	calendar,
	"invite.ics",
	laravelical.WithAttachmentCalendarMethod(laravelical.MethodRequest),
)
if err != nil {
	return err
}
```

- An empty `filename` defaults to `laravelical.DefaultFilename` (`calendar.ics`) or `Config.DefaultFilename` when called on `Service`.
- The returned `mail.Attachment` carries in-memory bytes via `mail.AttachData` with MIME type `text/calendar; charset=utf-8` (or `text/calendar; charset=utf-8; method=<METHOD>`), so it serializes cleanly for queued emails.

## Validation and error handling

`laravelical` rejects:

- `nil` calendars, components, or options;
- empty download filenames, `.` / `..`, path separators (`/` or `\`), double quotes, and ASCII control characters;
- invalid iTIP method tokens containing whitespace, delimiters, or control characters.

All validation failures wrap `ical.ErrInvalidArgument`, so handlers can inspect them with `errors.Is(err, ical.ErrInvalidArgument)`.

## Platform support

The framework-free core package (`github.com/bowerbird-si/laravel-go-ical`) builds and passes tests on both 64-bit and 32-bit (`GOARCH=386`) targets. The `laravelical` adapter imports `go.laravel.com v0.3.0`, which targets 64-bit platforms.
