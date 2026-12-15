# iCalendar security

Review the trust boundaries, injection defenses, and application responsibilities when generating iCalendar files from untrusted input. For vulnerability disclosures, see [the security policy](../SECURITY.md).

## Trust boundaries

Applications often embed user-controlled strings—event titles, descriptions, attendee display names, venue addresses, URLs, and download filenames—into generated `.ics` files and HTTP headers. `laravel-go-ical` treats every caller-supplied value as untrusted with respect to RFC 5545 syntax and HTTP header boundaries.

## What `laravel-go-ical` enforces

### CRLF and property injection prevention

- `TextValue` escapes `\`, `;`, `,`, and `\n` (turning raw newlines into literal `\n`) and strips ASCII control characters (`0x00`-`0x09`, `0x0b`-`0x1f`, `0x7f`), including carriage returns (`\r`).
- `NewComponent`, `NewProperty`, and `NewParameter` enforce RFC 5545 `name` syntax (`[A-Za-z0-9-]+`), preventing colons, semicolons, whitespace, or line breaks in identifiers.
- `NewContentLine` and `NewRawValue` reject raw CR, LF, and NUL bytes.
- `NewEmailAddress` and `NewURI` reject ASCII control characters, whitespace, and double quotes (`"`).

### Strict RFC 5545 parameter quoting

- `Parameter` strips ASCII control characters and double quotes (`"`) from parameter values and wraps any value containing `:`, `;`, or `,` in double quotes.
- `EventFactory` quotes `ORGANIZER` `DIR` and `SENT-BY` URI parameters just like `ATTENDEE` URI parameters.
- Parameter values cannot break out of a parameter into an adjacent parameter or into the property value.

### UTF-8-safe 75-octet folding

- `ContentLine` folds lines at 75 octets on complete UTF-8 rune boundaries, ensuring continuation lines begin with a single space and never split multi-byte characters or produce lines longer than 75 bytes.

### HTTP and mail adapter protections

- `laravelical.Response` and `laravelical.Download` set `X-Content-Type-Options: nosniff` alongside `Content-Type: text/calendar; charset=utf-8`.
- HTTP download filenames reject empty names, `.`, `..`, `/` and `\` path separators, double quotes, control characters, and invalid UTF-8, and encode non-ASCII names with RFC 6266 `filename*=UTF-8''...`. Mail attachments apply the same filename validation and use `go.laravel.com/mail` MIME attachment encoding.
- iTIP `method` parameters are validated against `[A-Za-z0-9-]+` and synchronized with the `VCALENDAR` `METHOD` property, rejecting conflicting values.

## What your application must still do

- **Authorize calendar feeds**: treat calendar subscription URLs as sensitive endpoints; use unguessable capability tokens or authenticated routes for private feeds.
- **Sanitize HTML descriptions**: `SetHTMLDescription` (`X-ALT-DESC;FMTTYPE=text/html`) escapes RFC 5545 text syntax, not HTML. Sanitize untrusted HTML before passing it to `SetHTMLDescription`.
- **Validate URL schemes**: `NewURI` accepts any syntactically valid RFC 3986 scheme (including `https://`, `ldap://`, and custom schemes). If you render user-supplied event URLs or attachments, restrict schemes to an application allowlist (for example `https://` only).
- **Bound feed and attachment sizes**: apply pagination or limits on events and binary attachments so large calendar exports cannot exhaust memory or exceed `mail.AttachmentLimit` (25 MiB).
