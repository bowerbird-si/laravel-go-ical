// Ported from eluceo/ical 2.18.0 (MIT).

package ical

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// UniqueIdentifier represents an RFC 5545 UID value object
// (Eluceo\iCal\Domain\ValueObject\UniqueIdentifier).
type UniqueIdentifier struct {
	uid string
}

// NewUniqueIdentifier creates a [UniqueIdentifier] with the given UID string
// (UniqueIdentifier::__construct).
func NewUniqueIdentifier(uid string) UniqueIdentifier {
	return UniqueIdentifier{uid: uid}
}

// NewRandomUniqueIdentifier creates a cryptographically random 32-character
// lowercase hexadecimal [UniqueIdentifier] matching PHP's
// bin2hex(random_bytes(16)) (UniqueIdentifier::createRandom).
func NewRandomUniqueIdentifier() UniqueIdentifier {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		panic("ical: crypto/rand failed: " + err.Error())
	}
	return UniqueIdentifier{uid: hex.EncodeToString(buf[:])}
}

// String returns the raw UID string (UniqueIdentifier::__toString).
func (u UniqueIdentifier) String() string {
	return u.uid
}

// Duration represents a signed calendar and time interval matching PHP's
// DateInterval semantics for RFC 5545 DURATION and X-PUBLISHED-TTL values.
type Duration struct {
	Years    int
	Months   int
	Days     int
	Hours    int
	Minutes  int
	Seconds  int
	Negative bool
}

// NewDuration creates a positive [Duration] from days, hours, minutes, and
// seconds. Negative arguments are rejected with [ErrInvalidDuration]; call
// [Duration.Negate] to build a negative duration.
func NewDuration(days, hours, minutes, seconds int) (Duration, error) {
	return NewCalendarDuration(0, 0, days, hours, minutes, seconds)
}

// NewCalendarDuration creates a positive [Duration] with calendar years and
// months in addition to days, hours, minutes, and seconds.
func NewCalendarDuration(years, months, days, hours, minutes, seconds int) (Duration, error) {
	if years < 0 || months < 0 || days < 0 || hours < 0 || minutes < 0 || seconds < 0 {
		return Duration{}, fmt.Errorf("%w: components must be non-negative; use Negate() for negative durations", ErrInvalidDuration)
	}
	return Duration{
		Years:   years,
		Months:  months,
		Days:    days,
		Hours:   hours,
		Minutes: minutes,
		Seconds: seconds,
	}, nil
}

// DurationFromTime converts a Go [time.Duration] into an iCalendar [Duration],
// truncating sub-second precision.
func DurationFromTime(d time.Duration) Duration {
	neg := d < 0
	if neg {
		d = -d
	}
	totalSeconds := int64(d / time.Second)
	days := int(totalSeconds / 86400)
	rem := totalSeconds % 86400
	hours := int(rem / 3600)
	rem %= 3600
	minutes := int(rem / 60)
	seconds := int(rem % 60)
	return Duration{
		Days:     days,
		Hours:    hours,
		Minutes:  minutes,
		Seconds:  seconds,
		Negative: neg && totalSeconds > 0,
	}
}

// ParseDuration parses an ISO 8601 / RFC 5545 duration string such as "P1D",
// "P1W", "-PT15M", "PT10H20M30S", or "P1MT10H".
func ParseDuration(spec string) (Duration, error) {
	if spec == "" {
		return Duration{}, fmt.Errorf("%w: empty duration", ErrInvalidDuration)
	}
	s := spec
	var d Duration
	switch s[0] {
	case '-':
		d.Negative = true
		s = s[1:]
	case '+':
		s = s[1:]
	}
	if len(s) < 2 || s[0] != 'P' {
		return Duration{}, fmt.Errorf("%w: %q must start with P", ErrInvalidDuration, spec)
	}
	s = s[1:]
	inTime := false
	seenAny := false
	for len(s) > 0 {
		if s[0] == 'T' {
			if inTime {
				return Duration{}, fmt.Errorf("%w: duplicate T in %q", ErrInvalidDuration, spec)
			}
			inTime = true
			s = s[1:]
			if len(s) == 0 {
				return Duration{}, fmt.Errorf("%w: trailing T in %q", ErrInvalidDuration, spec)
			}
			continue
		}
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == 0 || i >= len(s) {
			return Duration{}, fmt.Errorf("%w: malformed component in %q", ErrInvalidDuration, spec)
		}
		n, err := strconv.Atoi(s[:i])
		if err != nil || n < 0 {
			return Duration{}, fmt.Errorf("%w: invalid number in %q", ErrInvalidDuration, spec)
		}
		unit := s[i]
		s = s[i+1:]
		seenAny = true
		if !inTime {
			switch unit {
			case 'Y':
				d.Years += n
			case 'M':
				d.Months += n
			case 'W':
				d.Days += n * 7
			case 'D':
				d.Days += n
			default:
				return Duration{}, fmt.Errorf("%w: unexpected date unit %q in %q", ErrInvalidDuration, unit, spec)
			}
		} else {
			switch unit {
			case 'H':
				d.Hours += n
			case 'M':
				d.Minutes += n
			case 'S':
				d.Seconds += n
			default:
				return Duration{}, fmt.Errorf("%w: unexpected time unit %q in %q", ErrInvalidDuration, unit, spec)
			}
		}
	}
	if !seenAny {
		return Duration{}, fmt.Errorf("%w: no components in %q", ErrInvalidDuration, spec)
	}
	return d, nil
}

// Negate returns a copy of d with its sign inverted.
func (d Duration) Negate() Duration {
	d.Negative = !d.Negative
	return d
}

// IsZero reports whether all components of d are zero.
func (d Duration) IsZero() bool {
	return d.Years == 0 && d.Months == 0 && d.Days == 0 && d.Hours == 0 && d.Minutes == 0 && d.Seconds == 0
}

// Normalize normalizes d against the Unix epoch (1970-01-01T00:00:00Z),
// matching Eluceo\iCal\Presentation\Component\Property\Value\DurationValue::getNormalizedDateInterval.
func (d Duration) Normalize() (days, hours, minutes, seconds int, negative bool) {
	base := time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)
	timeSec := int64(d.Hours)*3600 + int64(d.Minutes)*60 + int64(d.Seconds)

	var next time.Time
	if d.Negative {
		next = base.AddDate(d.Years, d.Months, d.Days)
		next = time.Unix(next.Unix()+timeSec, 0).UTC()
	} else {
		next = base.AddDate(-d.Years, -d.Months, -d.Days)
		next = time.Unix(next.Unix()-timeSec, 0).UTC()
	}

	diffSec := base.Unix() - next.Unix()
	if diffSec == 0 {
		return 0, 0, 0, 0, false
	}
	if diffSec < 0 {
		negative = true
		diffSec = -diffSec
	}
	days = int(diffSec / 86400)
	rem := diffSec % 86400
	hours = int(rem / 3600)
	rem %= 3600
	minutes = int(rem / 60)
	seconds = int(rem % 60)
	return days, hours, minutes, seconds, negative
}

// addDurationToTime applies d to t using calendar arithmetic for years, months,
// and days and fixed-second arithmetic for hours, minutes, and seconds.
func addDurationToTime(t time.Time, d Duration) time.Time {
	timeDelta := time.Duration(d.Hours)*time.Hour +
		time.Duration(d.Minutes)*time.Minute +
		time.Duration(d.Seconds)*time.Second
	if d.Negative {
		return t.AddDate(-d.Years, -d.Months, -d.Days).Add(-timeDelta)
	}
	return t.AddDate(d.Years, d.Months, d.Days).Add(timeDelta)
}

// Timestamp represents an exact point in time formatted in UTC
// (Eluceo\iCal\Domain\ValueObject\Timestamp).
type Timestamp struct {
	t time.Time
}

// NewTimestamp creates a [Timestamp] for t (Timestamp::__construct).
func NewTimestamp(t time.Time) Timestamp {
	return Timestamp{t: t}
}

// NewTimestampNow creates a [Timestamp] at the current UTC time
// (new Timestamp()).
func NewTimestampNow() Timestamp {
	return Timestamp{t: time.Now().UTC()}
}

// Time returns the underlying [time.Time] (PointInTime::getDateTime).
func (ts Timestamp) Time() time.Time {
	return ts.t
}

// Add returns a new [Timestamp] shifted by d (PointInTime::add).
func (ts Timestamp) Add(d Duration) Timestamp {
	return Timestamp{t: addDurationToTime(ts.t, d)}
}

// Date represents a calendar date without a time component
// (Eluceo\iCal\Domain\ValueObject\Date).
type Date struct {
	t time.Time
}

// NewDate creates a [Date] from t (Date::__construct).
func NewDate(t time.Time) Date {
	return Date{t: t}
}

// NewDateYMD creates a [Date] from calendar year, month, and day in UTC.
func NewDateYMD(year int, month time.Month, day int) Date {
	return Date{t: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// Time returns the underlying [time.Time] (PointInTime::getDateTime).
func (d Date) Time() time.Time {
	return d.t
}

// Add shifts d by interval, returning [ErrInvalidDateArithmetic] if interval
// contains hours, minutes, or seconds (Date::add).
func (d Date) Add(interval Duration) (Date, error) {
	if interval.Hours > 0 || interval.Minutes > 0 || interval.Seconds > 0 {
		return Date{}, ErrInvalidDateArithmetic
	}
	return Date{t: addDurationToTime(d.t, interval)}, nil
}

// DateTime represents a date and time that may be floating or bound to a time
// zone (Eluceo\iCal\Domain\ValueObject\DateTime).
type DateTime struct {
	t             time.Time
	applyTimeZone bool
}

// NewDateTime creates a [DateTime] from t and an applyTimeZone flag
// (DateTime::__construct). When applyTimeZone is true and t's location is UTC,
// it renders with a trailing Z; when applyTimeZone is true and t's location is
// non-UTC, it renders with a TZID parameter; when applyTimeZone is false, it
// renders as floating local time.
func NewDateTime(t time.Time, applyTimeZone bool) DateTime {
	return DateTime{t: t, applyTimeZone: applyTimeZone}
}

// Time returns the underlying [time.Time] (PointInTime::getDateTime).
func (dt DateTime) Time() time.Time {
	return dt.t
}

// Location returns the [time.Location] associated with dt
// (DateTime::getDateTimeZone).
func (dt DateTime) Location() *time.Location {
	if dt.t.Location() == nil {
		return time.UTC
	}
	return dt.t.Location()
}

// HasTimeZone reports whether the timezone should be applied when rendering
// (DateTime::hasDateTimeZone).
func (dt DateTime) HasTimeZone() bool {
	return dt.applyTimeZone
}

// Add returns a new [DateTime] shifted by d (PointInTime::add).
func (dt DateTime) Add(d Duration) DateTime {
	return DateTime{
		t:             addDurationToTime(dt.t, d),
		applyTimeZone: dt.applyTimeZone,
	}
}

// Occurrence represents when an [Event] occurs
// (Eluceo\iCal\Domain\ValueObject\Occurrence). Its concrete implementations
// are [SingleDay], [MultiDay], and [TimeSpan].
type Occurrence interface {
	isOccurrence()
}

// SingleDay represents a single all-day event occurrence
// (Eluceo\iCal\Domain\ValueObject\SingleDay).
type SingleDay struct {
	date Date
}

// NewSingleDay creates a [SingleDay] occurrence for date
// (SingleDay::__construct).
func NewSingleDay(date Date) SingleDay {
	return SingleDay{date: date}
}

// Date returns the single day's [Date] (SingleDay::getDate).
func (s SingleDay) Date() Date {
	return s.date
}

func (SingleDay) isOccurrence() {}

// MultiDay represents a multi-day all-day event occurrence inclusive of both
// firstDay and lastDay (Eluceo\iCal\Domain\ValueObject\MultiDay).
// When rendered, DTEND is set to lastDay + 1 day per RFC 5545.
type MultiDay struct {
	firstDay Date
	lastDay  Date
}

// NewMultiDay creates a [MultiDay] occurrence spanning firstDay through
// lastDay inclusive (MultiDay::__construct).
func NewMultiDay(firstDay, lastDay Date) MultiDay {
	return MultiDay{firstDay: firstDay, lastDay: lastDay}
}

// FirstDay returns the first day of the event (MultiDay::getFirstDay).
func (m MultiDay) FirstDay() Date {
	return m.firstDay
}

// LastDay returns the inclusive last day of the event (MultiDay::getLastDay).
func (m MultiDay) LastDay() Date {
	return m.lastDay
}

func (MultiDay) isOccurrence() {}

// TimeSpan represents an event spanning a begin and end [DateTime]
// (Eluceo\iCal\Domain\ValueObject\TimeSpan).
type TimeSpan struct {
	begin DateTime
	end   DateTime
}

// NewTimeSpan creates a [TimeSpan] occurrence from begin to end
// (TimeSpan::__construct / TimeSpan::create).
func NewTimeSpan(begin, end DateTime) TimeSpan {
	return TimeSpan{begin: begin, end: end}
}

// Begin returns the start [DateTime] (TimeSpan::getBegin).
func (ts TimeSpan) Begin() DateTime {
	return ts.begin
}

// End returns the end [DateTime] (TimeSpan::getEnd).
func (ts TimeSpan) End() DateTime {
	return ts.end
}

func (TimeSpan) isOccurrence() {}

// EmailAddress represents a validated e-mail address value object
// (Eluceo\iCal\Domain\ValueObject\EmailAddress).
type EmailAddress struct {
	addr string
}

// NewEmailAddress validates and creates an [EmailAddress]
// (EmailAddress::__construct). It rejects control characters, whitespace,
// quotes, and malformed addresses with [ErrInvalidEmail].
func NewEmailAddress(addr string) (EmailAddress, error) {
	if !isValidEmailAddress(addr) {
		return EmailAddress{}, fmt.Errorf("%w: %q is not a valid email address", ErrInvalidEmail, addr)
	}
	return EmailAddress{addr: addr}, nil
}

// String returns the validated e-mail address
// (EmailAddress::getEmailAddress).
func (e EmailAddress) String() string {
	return e.addr
}

// ToURI converts the e-mail address to an RFC 6068 mailto: [URI]
// (EmailAddress::toUri), percent-encoding characters in the local part that are
// reserved or disallowed in RFC 6068 / RFC 3986 URIs so the returned URI always
// parses cleanly as a single valid mailto: address.
func (e EmailAddress) ToURI() URI {
	at := strings.IndexByte(e.addr, '@')
	if at < 0 {
		return URI{raw: "mailto:" + encodeMailtoLocalPart(e.addr)}
	}
	return URI{raw: "mailto:" + encodeMailtoLocalPart(e.addr[:at]) + "@" + e.addr[at+1:]}
}

// encodeMailtoLocalPart percent-encodes bytes in an email local-part that are
// not safe unencoded in an RFC 6068 Section 2 mailto: addr-spec.
func encodeMailtoLocalPart(local string) string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(local); i++ {
		c := local[i]
		if isMailtoSafeLocalChar(c) {
			if b.Len() > 0 {
				b.WriteByte(c)
			}
			continue
		}
		if b.Len() == 0 {
			b.Grow(len(local) + 6)
			b.WriteString(local[:i])
		}
		b.WriteByte('%')
		b.WriteByte(hexDigits[c>>4])
		b.WriteByte(hexDigits[c&0x0f])
	}
	if b.Len() == 0 {
		return local
	}
	return b.String()
}

func isMailtoSafeLocalChar(c byte) bool {
	if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
		return true
	}
	switch c {
	case '-', '.', '_', '~', '!', '$', '\'', '*', '+':
		return true
	default:
		return false
	}
}

// isValidEmailAddress checks standard RFC 5321/5322 email syntax matching PHP's
// FILTER_VALIDATE_EMAIL while forbidding control characters, whitespace, and
// double quotes.
func isValidEmailAddress(addr string) bool {
	if len(addr) < 3 || len(addr) > 254 {
		return false
	}
	for i := 0; i < len(addr); i++ {
		b := addr[i]
		if b <= 0x20 || b >= 0x7f || b == '"' {
			return false
		}
	}
	at := strings.IndexByte(addr, '@')
	if at <= 0 || at != strings.LastIndexByte(addr, '@') || at == len(addr)-1 {
		return false
	}
	local := addr[:at]
	domain := addr[at+1:]
	if len(local) > 64 || len(domain) > 253 {
		return false
	}
	if local[0] == '.' || local[len(local)-1] == '.' || strings.Contains(local, "..") {
		return false
	}
	for i := 0; i < len(local); i++ {
		if !isEmailLocalChar(local[i]) {
			return false
		}
	}
	if domain[0] == '.' || domain[len(domain)-1] == '.' || !strings.Contains(domain, ".") {
		return false
	}
	labels := strings.Split(domain, ".")
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			b := label[i]
			isAlphaNum := (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
			if !isAlphaNum && b != '-' {
				return false
			}
		}
	}
	tld := labels[len(labels)-1]
	if len(tld) < 1 {
		return false
	}
	allDigits := true
	for i := 0; i < len(tld); i++ {
		if tld[i] < '0' || tld[i] > '9' {
			allDigits = false
			break
		}
	}
	return !allDigits
}

func isEmailLocalChar(b byte) bool {
	if (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') {
		return true
	}
	switch b {
	case '.', '!', '#', '$', '%', '&', '\'', '*', '+', '-', '/', '=', '?', '^', '_', '`', '{', '|', '}', '~':
		return true
	default:
		return false
	}
}

// URI represents a validated URI value object
// (Eluceo\iCal\Domain\ValueObject\Uri).
type URI struct {
	raw string
}

// NewURI validates and creates a [URI] (Uri::__construct). It rejects missing
// schemes, control characters, whitespace, and double quotes with
// [ErrInvalidURI].
func NewURI(raw string) (URI, error) {
	if !isValidURI(raw) {
		return URI{}, fmt.Errorf("%w: %q is not a valid URI", ErrInvalidURI, raw)
	}
	return URI{raw: raw}, nil
}

// String returns the raw URI string (Uri::getUri).
func (u URI) String() string {
	return u.raw
}

func isValidURI(raw string) bool {
	if raw == "" {
		return false
	}
	for i := 0; i < len(raw); i++ {
		b := raw[i]
		if b <= 0x20 || b >= 0x7f {
			return false
		}
		switch b {
		case '"', '<', '>', '{', '}', '|', '\\', '^', '`':
			return false
		}
	}
	colon := strings.IndexByte(raw, ':')
	if colon <= 0 {
		return false
	}
	scheme := raw[:colon]
	if !isASCIIAlpha(scheme[0]) {
		return false
	}
	for i := 1; i < len(scheme); i++ {
		b := scheme[i]
		if !isASCIIAlpha(b) && !(b >= '0' && b <= '9') && b != '+' && b != '-' && b != '.' {
			return false
		}
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" {
		return false
	}
	rest := raw[colon+1:]
	if strings.HasPrefix(rest, "//") {
		return parsed.Host != ""
	}
	return rest != ""
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// Member represents a group or list membership e-mail address on an [Attendee]
// (Eluceo\iCal\Domain\ValueObject\Member).
type Member struct {
	email EmailAddress
}

// NewMember creates a [Member] for email (Member::__construct).
func NewMember(email EmailAddress) Member {
	return Member{email: email}
}

// EmailAddress returns the member's e-mail address (Member::getEmailAddress).
func (m Member) EmailAddress() EmailAddress {
	return m.email
}

// GeographicPosition represents latitude and longitude coordinates in decimal
// degrees (Eluceo\iCal\Domain\ValueObject\GeographicPosition).
type GeographicPosition struct {
	latitude  float64
	longitude float64
}

// NewGeographicPosition validates and creates a [GeographicPosition]
// (GeographicPosition::__construct). Latitude must be in [-90, 90] and
// longitude in [-180, 180]; NaN and Inf are rejected with
// [ErrInvalidCoordinate].
func NewGeographicPosition(latitude, longitude float64) (GeographicPosition, error) {
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 {
		return GeographicPosition{}, fmt.Errorf("%w: latitude %v must be between -90 and 90", ErrInvalidCoordinate, latitude)
	}
	if math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 {
		return GeographicPosition{}, fmt.Errorf("%w: longitude %v must be between -180 and 180", ErrInvalidCoordinate, longitude)
	}
	return GeographicPosition{latitude: latitude, longitude: longitude}, nil
}

// Latitude returns the latitude in degrees (GeographicPosition::getLatitude).
func (g GeographicPosition) Latitude() float64 {
	return g.latitude
}

// Longitude returns the longitude in degrees (GeographicPosition::getLongitude).
func (g GeographicPosition) Longitude() float64 {
	return g.longitude
}

// Location represents an event's physical or virtual venue with optional title
// and geographic coordinates (Eluceo\iCal\Domain\ValueObject\Location).
type Location struct {
	location string
	title    string
	hasTitle bool
	geo      *GeographicPosition
}

// NewLocation creates a [Location] with an optional title
// (Location::__construct).
func NewLocation(location string, title ...string) Location {
	loc := Location{location: location}
	if len(title) > 0 {
		loc.title = title[0]
		loc.hasTitle = true
	}
	return loc
}

// WithGeographicPosition returns a copy of l with pos attached
// (Location::withGeographicPosition).
func (l Location) WithGeographicPosition(pos GeographicPosition) Location {
	p := pos
	l.geo = &p
	return l
}

// HasGeographicPosition reports whether geographic coordinates are attached
// (Location::hasGeographicalPosition).
func (l Location) HasGeographicPosition() bool {
	return l.geo != nil
}

// GeographicPosition returns the attached coordinates and true, or the zero
// value and false when unset (Location::getGeographicPosition).
func (l Location) GeographicPosition() (GeographicPosition, bool) {
	if l.geo == nil {
		return GeographicPosition{}, false
	}
	return *l.geo, true
}

// Title returns the location title, or an empty string if unset
// (Location::getTitle).
func (l Location) Title() string {
	return l.title
}

// String returns the location text (Location::__toString).
func (l Location) String() string {
	return l.location
}

// Organizer represents the organizer of an event
// (Eluceo\iCal\Domain\ValueObject\Organizer).
type Organizer struct {
	email          EmailAddress
	displayName    *string
	directoryEntry *URI
	sentBy         *EmailAddress
}

// OrganizerOption configures optional attributes on [NewOrganizer].
type OrganizerOption func(*Organizer)

// WithOrganizerDisplayName sets the CN parameter on an [Organizer].
func WithOrganizerDisplayName(name string) OrganizerOption {
	return func(o *Organizer) {
		n := name
		o.displayName = &n
	}
}

// WithOrganizerDirectoryEntry sets the DIR parameter on an [Organizer].
func WithOrganizerDirectoryEntry(u URI) OrganizerOption {
	return func(o *Organizer) {
		v := u
		o.directoryEntry = &v
	}
}

// WithOrganizerSentBy sets the SENT-BY parameter on an [Organizer].
func WithOrganizerSentBy(email EmailAddress) OrganizerOption {
	return func(o *Organizer) {
		v := email
		o.sentBy = &v
	}
}

// NewOrganizer creates an [Organizer] with email and optional metadata
// (Organizer::__construct).
func NewOrganizer(email EmailAddress, opts ...OrganizerOption) Organizer {
	o := Organizer{email: email}
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

// EmailAddress returns the organizer's e-mail address
// (Organizer::getEmailAddress).
func (o Organizer) EmailAddress() EmailAddress {
	return o.email
}

// HasDisplayName reports whether a display name is set
// (Organizer::hasDisplayName).
func (o Organizer) HasDisplayName() bool {
	return o.displayName != nil
}

// DisplayName returns the display name and whether it is set
// (Organizer::getDisplayName).
func (o Organizer) DisplayName() (string, bool) {
	if o.displayName == nil {
		return "", false
	}
	return *o.displayName, true
}

// HasDirectoryEntry reports whether a directory entry URI is set
// (Organizer::hasDirectoryEntry).
func (o Organizer) HasDirectoryEntry() bool {
	return o.directoryEntry != nil
}

// DirectoryEntry returns the directory entry URI and whether it is set
// (Organizer::getDirectoryEntry).
func (o Organizer) DirectoryEntry() (URI, bool) {
	if o.directoryEntry == nil {
		return URI{}, false
	}
	return *o.directoryEntry, true
}

// IsSentOnBehalfOf reports whether a SENT-BY address is set
// (Organizer::isSentInBehalfOf).
func (o Organizer) IsSentOnBehalfOf() bool {
	return o.sentBy != nil
}

// SentBy returns the SENT-BY e-mail address and whether it is set
// (Organizer::getSentBy).
func (o Organizer) SentBy() (EmailAddress, bool) {
	if o.sentBy == nil {
		return EmailAddress{}, false
	}
	return *o.sentBy, true
}

// Category represents an event category label
// (Eluceo\iCal\Domain\ValueObject\Category).
type Category struct {
	name string
}

// NewCategory creates a [Category] (Category::__construct).
func NewCategory(name string) Category {
	return Category{name: name}
}

// String returns the category text (Category::__toString).
func (c Category) String() string {
	return c.name
}

// BinaryContent wraps raw binary bytes for inline base64 attachments
// (Eluceo\iCal\Domain\ValueObject\BinaryContent).
type BinaryContent struct {
	data []byte
}

// NewBinaryContent creates a [BinaryContent] copying data
// (BinaryContent::__construct).
func NewBinaryContent(data []byte) BinaryContent {
	copied := make([]byte, len(data))
	copy(copied, data)
	return BinaryContent{data: copied}
}

// Bytes returns a copy of the binary bytes.
func (b BinaryContent) Bytes() []byte {
	copied := make([]byte, len(b.data))
	copy(copied, b.data)
	return copied
}

// Content returns the binary content as a string (BinaryContent::getContent).
func (b BinaryContent) Content() string {
	return string(b.data)
}

// Attachment represents a URI-referenced or inline binary event attachment
// (Eluceo\iCal\Domain\ValueObject\Attachment).
type Attachment struct {
	uri      *URI
	binary   *BinaryContent
	mimeType *string
}

// NewURIAttachment creates a URI-based [Attachment] with an optional MIME type
// (Attachment::__construct with Uri).
func NewURIAttachment(u URI, mimeType ...string) Attachment {
	v := u
	a := Attachment{uri: &v}
	if len(mimeType) > 0 {
		mt := mimeType[0]
		a.mimeType = &mt
	}
	return a
}

// NewBinaryAttachment creates an inline binary [Attachment] with an optional
// MIME type (Attachment::__construct with BinaryContent).
func NewBinaryAttachment(content BinaryContent, mimeType ...string) Attachment {
	v := NewBinaryContent(content.data)
	a := Attachment{binary: &v}
	if len(mimeType) > 0 {
		mt := mimeType[0]
		a.mimeType = &mt
	}
	return a
}

// HasURI reports whether this attachment carries a URI (Attachment::hasUri).
func (a Attachment) HasURI() bool {
	return a.uri != nil
}

// URI returns the URI and whether it is set (Attachment::getUri).
func (a Attachment) URI() (URI, bool) {
	if a.uri == nil {
		return URI{}, false
	}
	return *a.uri, true
}

// HasBinaryContent reports whether this attachment carries inline binary bytes
// (Attachment::hasBinaryContent).
func (a Attachment) HasBinaryContent() bool {
	return a.binary != nil
}

// BinaryContent returns the binary content and whether it is set
// (Attachment::getBinaryContent).
func (a Attachment) BinaryContent() (BinaryContent, bool) {
	if a.binary == nil {
		return BinaryContent{}, false
	}
	return NewBinaryContent(a.binary.data), true
}

// HasMimeType reports whether a MIME type parameter is set
// (Attachment::hasMimeType).
func (a Attachment) HasMimeType() bool {
	return a.mimeType != nil
}

// MimeType returns the MIME type and whether it is set
// (Attachment::getMimeType).
func (a Attachment) MimeType() (string, bool) {
	if a.mimeType == nil {
		return "", false
	}
	return *a.mimeType, true
}

// AlarmAction represents the action performed when a VALARM triggers
// (Eluceo\iCal\Domain\ValueObject\Alarm\Action). Its concrete implementations
// are [AudioAction], [DisplayAction], and [EmailAction].
type AlarmAction interface {
	isAlarmAction()
}

// AudioAction represents an AUDIO alarm action
// (Eluceo\iCal\Domain\ValueObject\Alarm\AudioAction).
type AudioAction struct{}

// NewAudioAction creates an [AudioAction].
func NewAudioAction() AudioAction {
	return AudioAction{}
}

func (AudioAction) isAlarmAction() {}

// DisplayAction represents a DISPLAY alarm action with a description
// (Eluceo\iCal\Domain\ValueObject\Alarm\DisplayAction).
type DisplayAction struct {
	description string
}

// NewDisplayAction creates a [DisplayAction] with description
// (DisplayAction::__construct).
func NewDisplayAction(description string) DisplayAction {
	return DisplayAction{description: description}
}

// Description returns the display text (DisplayAction::getDescription).
func (a DisplayAction) Description() string {
	return a.description
}

func (DisplayAction) isAlarmAction() {}

// EmailAction represents an EMAIL alarm action with summary, description, and
// optional recipients (Eluceo\iCal\Domain\ValueObject\Alarm\EmailAction).
// RFC 5545 Section 3.6.6 requires at least one ATTENDEE for EMAIL alarms;
// attach recipients with [EmailAction.WithAttendees] when targeting strict
// calendar clients.
type EmailAction struct {
	summary     string
	description string
	attendees   []*Attendee
}

// NewEmailAction creates an [EmailAction] with summary and description
// (EmailAction::__construct).
func NewEmailAction(summary, description string) EmailAction {
	return EmailAction{summary: summary, description: description}
}

// WithAttendees returns a copy of a with attendees attached to the EMAIL alarm.
func (a EmailAction) WithAttendees(attendees ...*Attendee) EmailAction {
	copied := make([]*Attendee, 0, len(attendees))
	for _, att := range attendees {
		if att != nil {
			copied = append(copied, att)
		}
	}
	a.attendees = copied
	return a
}

// Attendees returns a copy of the EMAIL alarm's recipients.
func (a EmailAction) Attendees() []*Attendee {
	out := make([]*Attendee, len(a.attendees))
	copy(out, a.attendees)
	return out
}

// Summary returns the e-mail subject summary (EmailAction::getSummary).
func (a EmailAction) Summary() string {
	return a.summary
}

// Description returns the e-mail body description (EmailAction::getDescription).
func (a EmailAction) Description() string {
	return a.description
}

func (EmailAction) isAlarmAction() {}

// AlarmTrigger specifies when an [Alarm] fires
// (Eluceo\iCal\Domain\ValueObject\Alarm\Trigger). Its concrete implementations
// are [AbsoluteDateTimeTrigger] and [RelativeTrigger].
type AlarmTrigger interface {
	isAlarmTrigger()
}

// AbsoluteDateTimeTrigger triggers an alarm at a specific [Timestamp] or
// [DateTime] (Eluceo\iCal\Domain\ValueObject\Alarm\AbsoluteDateTimeTrigger).
type AbsoluteDateTimeTrigger struct {
	timestamp *Timestamp
	dateTime  *DateTime
}

// NewAbsoluteDateTimeTrigger creates an [AbsoluteDateTimeTrigger] from a
// [Timestamp] (renders in UTC with trailing Z).
func NewAbsoluteDateTimeTrigger(ts Timestamp) AbsoluteDateTimeTrigger {
	v := ts
	return AbsoluteDateTimeTrigger{timestamp: &v}
}

// NewAbsoluteDateTimeTriggerFromDateTime creates an [AbsoluteDateTimeTrigger]
// from a [DateTime], matching PHP where DateTime extends Timestamp and renders
// without Z when applyTimeZone is false.
func NewAbsoluteDateTimeTriggerFromDateTime(dt DateTime) AbsoluteDateTimeTrigger {
	v := dt
	return AbsoluteDateTimeTrigger{dateTime: &v}
}

// Timestamp returns the trigger timestamp if constructed from a [Timestamp].
func (t AbsoluteDateTimeTrigger) Timestamp() (Timestamp, bool) {
	if t.timestamp == nil {
		return Timestamp{}, false
	}
	return *t.timestamp, true
}

// DateTime returns the trigger [DateTime] if constructed from a [DateTime].
func (t AbsoluteDateTimeTrigger) DateTime() (DateTime, bool) {
	if t.dateTime == nil {
		return DateTime{}, false
	}
	return *t.dateTime, true
}

func (AbsoluteDateTimeTrigger) isAlarmTrigger() {}

// RelativeTrigger triggers an alarm relative to the start or end of an event
// (Eluceo\iCal\Domain\ValueObject\Alarm\RelativeTrigger).
type RelativeTrigger struct {
	duration       Duration
	relatedToStart bool
}

// NewRelativeTrigger creates a [RelativeTrigger] related to the event start by
// default (RelativeTrigger::__construct).
func NewRelativeTrigger(duration Duration) RelativeTrigger {
	return RelativeTrigger{
		duration:       duration,
		relatedToStart: true,
	}
}

// Duration returns the trigger offset duration (RelativeTrigger::getDuration).
func (r RelativeTrigger) Duration() Duration {
	return r.duration
}

// IsRelatedToStart reports whether the trigger is relative to DTSTART
// (RelativeTrigger::isRelatedToStart).
func (r RelativeTrigger) IsRelatedToStart() bool {
	return r.relatedToStart
}

// IsRelatedToEnd reports whether the trigger is relative to DTEND
// (RelativeTrigger::isRelatedToEnd).
func (r RelativeTrigger) IsRelatedToEnd() bool {
	return !r.relatedToStart
}

// WithRelationToEnd returns a copy of r related to the event end
// (RelativeTrigger::withRelationToEnd).
func (r RelativeTrigger) WithRelationToEnd() RelativeTrigger {
	r.relatedToStart = false
	return r
}

// WithRelationToStart returns a copy of r related to the event start
// (RelativeTrigger::withRelationToStart).
func (r RelativeTrigger) WithRelationToStart() RelativeTrigger {
	r.relatedToStart = true
	return r
}

func (RelativeTrigger) isAlarmTrigger() {}

// Alarm represents a VALARM component attached to an [Event]
// (Eluceo\iCal\Domain\ValueObject\Alarm).
type Alarm struct {
	action         AlarmAction
	trigger        AlarmTrigger
	repeatCount    int
	repeatInterval *Duration
}

// NewAlarm creates an [Alarm] with the given action and trigger
// (Alarm::__construct).
func NewAlarm(action AlarmAction, trigger AlarmTrigger) *Alarm {
	return &Alarm{
		action:  action,
		trigger: trigger,
	}
}

// Action returns the alarm's [AlarmAction] (Alarm::getAction).
func (a *Alarm) Action() AlarmAction {
	return a.action
}

// Trigger returns the alarm's [AlarmTrigger] (Alarm::getTrigger).
func (a *Alarm) Trigger() AlarmTrigger {
	return a.trigger
}

// IsRepeated reports whether repeat count is greater than zero
// (Alarm::isRepeated).
func (a *Alarm) IsRepeated() bool {
	return a.repeatCount > 0 && a.repeatInterval != nil
}

// WithRepeat configures repeat count and interval on the alarm
// (Alarm::withRepeat).
func (a *Alarm) WithRepeat(count int, interval Duration) *Alarm {
	a.repeatCount = count
	v := interval
	a.repeatInterval = &v
	return a
}

// WithoutRepeat clears any repeat configuration (Alarm::withoutRepeat).
func (a *Alarm) WithoutRepeat() *Alarm {
	a.repeatCount = 0
	a.repeatInterval = nil
	return a
}

// RepeatCount returns the configured repeat count (Alarm::getRepeatCount).
func (a *Alarm) RepeatCount() int {
	return a.repeatCount
}

// RepeatInterval returns the repeat interval and whether it is set
// (Alarm::getRepeatInterval).
func (a *Alarm) RepeatInterval() (Duration, bool) {
	if a.repeatInterval == nil {
		return Duration{}, false
	}
	return *a.repeatInterval, true
}

// TimeZoneTransition represents a single STANDARD or DAYLIGHT rule inside a
// VTIMEZONE component (Eluceo\iCal\Domain\ValueObject\TimeZoneTransition).
type TimeZoneTransition struct {
	typ          TimeZoneTransitionType
	fromDateTime time.Time
	offsetFrom   int
	offsetTo     int
	timeZoneName string
}

// NewTimeZoneTransition creates a [TimeZoneTransition]
// (TimeZoneTransition::__construct). Offsets are expressed in seconds east of
// UTC.
func NewTimeZoneTransition(
	typ TimeZoneTransitionType,
	fromDateTime time.Time,
	offsetFrom int,
	offsetTo int,
	timeZoneName string,
) TimeZoneTransition {
	return TimeZoneTransition{
		typ:          typ,
		fromDateTime: fromDateTime,
		offsetFrom:   offsetFrom,
		offsetTo:     offsetTo,
		timeZoneName: timeZoneName,
	}
}

// Type returns whether this transition is STANDARD or DAYLIGHT
// (TimeZoneTransition::getType).
func (t TimeZoneTransition) Type() TimeZoneTransitionType {
	return t.typ
}

// FromDateTime returns the local onset date-time
// (TimeZoneTransition::getFromDateTime).
func (t TimeZoneTransition) FromDateTime() time.Time {
	return t.fromDateTime
}

// OffsetFrom returns the UTC offset in seconds prior to the transition
// (TimeZoneTransition::getOffsetFrom).
func (t TimeZoneTransition) OffsetFrom() int {
	return t.offsetFrom
}

// OffsetTo returns the UTC offset in seconds after the transition
// (TimeZoneTransition::getOffsetTo).
func (t TimeZoneTransition) OffsetTo() int {
	return t.offsetTo
}

// TimeZoneName returns the TZNAME abbreviation
// (TimeZoneTransition::getTimeZoneName).
func (t TimeZoneTransition) TimeZoneName() string {
	return t.timeZoneName
}
