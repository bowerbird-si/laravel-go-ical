// Ported from eluceo/ical 2.18.0 (MIT).

package ical

import (
	"encoding/base64"
	"fmt"
	"io"
	"iter"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// LineSeparator is the RFC 5545 CRLF line delimiter
	// (Eluceo\iCal\Presentation\ContentLine::LINE_SEPARATOR).
	LineSeparator = "\r\n"

	// MaxLineOctets is the RFC 5545 75-octet content-line folding limit
	// (Eluceo\iCal\Presentation\ContentLine::LINE_LENGTH).
	MaxLineOctets = 75
)

// ContentLine represents a single unfolded RFC 5545 content line that folds at
// 75 UTF-8 octets on output (Eluceo\iCal\Presentation\ContentLine).
type ContentLine struct {
	line string
}

// NewContentLine validates and creates a [ContentLine]
// (ContentLine::__construct). Raw CR, LF, NUL bytes, and invalid UTF-8
// sequences are rejected with [ErrInvalidContentLine].
func NewContentLine(line string) (ContentLine, error) {
	if strings.ContainsAny(line, "\r\n\x00") {
		return ContentLine{}, fmt.Errorf("%w: raw CR, LF, or NUL in content line", ErrInvalidContentLine)
	}
	if !utf8.ValidString(line) {
		return ContentLine{}, fmt.Errorf("%w: invalid UTF-8 in content line", ErrInvalidContentLine)
	}
	return ContentLine{line: line}, nil
}

// Raw returns the unfolded line string.
func (c ContentLine) Raw() string {
	return c.line
}

// String folds c at [MaxLineOctets] UTF-8 octets without splitting multi-byte
// runes and terminates with [LineSeparator] (ContentLine::__toString).
func (c ContentLine) String() string {
	return foldContentLine(c.line)
}

// foldContentLine folds line at 75 octets in O(N) time and memory without
// splitting multi-byte UTF-8 runes, matching RFC 5545 Section 3.1 and PHP's
// mb_strcut(..., 0, 75, 'utf-8') loop.
func foldContentLine(s string) string {
	if len(s) <= MaxLineOctets {
		return s + LineSeparator
	}
	const contOctets = MaxLineOctets - 1
	extra := ((len(s) - MaxLineOctets + contOctets - 1) / contOctets) * 3
	var b strings.Builder
	b.Grow(len(s) + extra + len(LineSeparator))

	cut := utf8SafeCut(s, MaxLineOctets)
	b.WriteString(s[:cut])
	pos := cut
	for pos < len(s) {
		b.WriteString(LineSeparator)
		b.WriteByte(' ')
		cut = utf8SafeCut(s[pos:], contOctets)
		b.WriteString(s[pos : pos+cut])
		pos += cut
	}
	b.WriteString(LineSeparator)
	return b.String()
}

// utf8SafeCut returns the largest byte offset <= limit that does not split a
// valid UTF-8 sequence. For valid UTF-8 it matches PHP's mb_strcut($s, 0, limit, 'utf-8').
func utf8SafeCut(s string, limit int) int {
	if len(s) <= limit {
		return len(s)
	}
	cut := 0
	for cut < limit {
		_, size := utf8.DecodeRuneInString(s[cut:])
		if size <= 0 {
			size = 1
		}
		if cut+size > limit {
			break
		}
		cut += size
	}
	if cut == 0 {
		// Defensive fallback if limit < rune size (impossible when limit == 75).
		_, size := utf8.DecodeRuneInString(s)
		if size <= 0 {
			return 1
		}
		return size
	}
	return cut
}

// Value formats a property or parameter value
// (Eluceo\iCal\Presentation\Component\Property\Value).
type Value interface {
	String() string
}

// TextValue formats RFC 5545 TEXT values with escaping and control-character
// stripping (Eluceo\iCal\Presentation\Component\Property\Value\TextValue).
type TextValue struct {
	raw string
}

// NewTextValue creates a [TextValue] (TextValue::__construct).
func NewTextValue(raw string) TextValue {
	return TextValue{raw: raw}
}

// String escapes backslashes, semicolons, commas, and newlines, removes
// forbidden ASCII control characters matching PHP's TextValue::__toString, and
// replaces any invalid UTF-8 bytes with U+FFFD.
func (v TextValue) String() string {
	s := v.raw
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "\uFFFD")
	}
	// Match PHP's exact sequential str_replace array order:
	//   '\\' => '\\\\', ';' => '\\;', ',' => '\\,', "\n" => '\\n', '\\\\n' => '\\n'
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `;`, `\;`)
	s = strings.ReplaceAll(s, `,`, `\,`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, `\\n`, `\n`)

	// Strip non-TSAFE control characters (0x00..0x09, 0x0b..0x1f, 0x7f).
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c <= 0x1f && c != '\n') || c == 0x7f {
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// RawValue emits a pre-formatted RFC 5545 value (for example an RRULE value
// whose semicolons are structural delimiters rather than literal text). Raw
// CR, LF, and control characters are rejected on construction.
type RawValue struct {
	raw string
}

// NewRawValue validates and creates a [RawValue], rejecting ASCII control
// characters (including CR and LF) with [ErrInvalidContentLine].
func NewRawValue(raw string) (RawValue, error) {
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c < 0x20 || c == 0x7f {
			return RawValue{}, fmt.Errorf("%w: control character 0x%02x in raw value", ErrInvalidContentLine, c)
		}
	}
	return RawValue{raw: raw}, nil
}

// String returns the validated raw value.
func (v RawValue) String() string {
	return v.raw
}

// BooleanValue formats a boolean as TRUE or FALSE
// (Eluceo\iCal\Presentation\Component\Property\Value\BooleanValue).
type BooleanValue struct {
	val bool
}

// NewBooleanValue creates a [BooleanValue] (BooleanValue::__construct).
func NewBooleanValue(v bool) BooleanValue {
	return BooleanValue{val: v}
}

// String returns "TRUE" or "FALSE" (BooleanValue::__toString).
func (v BooleanValue) String() string {
	if v.val {
		return "TRUE"
	}
	return "FALSE"
}

// IntegerValue formats a signed integer
// (Eluceo\iCal\Presentation\Component\Property\Value\IntegerValue).
type IntegerValue struct {
	val int
}

// NewIntegerValue creates an [IntegerValue] (IntegerValue::__construct).
func NewIntegerValue(v int) IntegerValue {
	return IntegerValue{val: v}
}

// String returns the decimal representation of the integer
// (IntegerValue::__toString).
func (v IntegerValue) String() string {
	return strconv.Itoa(v.val)
}

// DateValue formats a [Date] as YYYYMMDD
// (Eluceo\iCal\Presentation\Component\Property\Value\DateValue).
type DateValue struct {
	formatted string
}

// NewDateValue creates a [DateValue] (DateValue::__construct).
func NewDateValue(d Date) DateValue {
	return DateValue{formatted: d.Time().Format("20060102")}
}

// String returns the YYYYMMDD representation (DateValue::__toString).
func (v DateValue) String() string {
	return v.formatted
}

// DateTimeValue formats a [Timestamp] or [DateTime] in RFC 5545 DATE-TIME
// format (Eluceo\iCal\Presentation\Component\Property\Value\DateTimeValue).
type DateTimeValue struct {
	formatted string
}

// NewDateTimeValueFromTimestamp creates a UTC [DateTimeValue] (YYYYMMDDTHHMMSSZ)
// from ts (DateTimeValue::__construct with Timestamp).
func NewDateTimeValueFromTimestamp(ts Timestamp) DateTimeValue {
	return DateTimeValue{formatted: ts.Time().UTC().Format("20060102T150405Z")}
}

// NewDateTimeValue creates a [DateTimeValue] from dt
// (DateTimeValue::__construct with DateTime).
func NewDateTimeValue(dt DateTime) DateTimeValue {
	if dt.HasTimeZone() && dt.Location().String() == "UTC" {
		return DateTimeValue{formatted: dt.Time().UTC().Format("20060102T150405Z")}
	}
	return DateTimeValue{formatted: dt.Time().Format("20060102T150405")}
}

// String returns the formatted DATE-TIME value (DateTimeValue::__toString).
func (v DateTimeValue) String() string {
	return v.formatted
}

// DurationValue formats a [Duration] in normalized RFC 5545 DURATION format
// (Eluceo\iCal\Presentation\Component\Property\Value\DurationValue).
type DurationValue struct {
	duration Duration
}

// NewDurationValue creates a [DurationValue] (DurationValue::__construct).
func NewDurationValue(d Duration) DurationValue {
	return DurationValue{duration: d}
}

// String returns the normalized RFC 5545 duration string
// (DurationValue::__toString).
func (v DurationValue) String() string {
	days, hours, minutes, seconds, negative := v.duration.Normalize()
	if days+hours+minutes+seconds == 0 {
		return "PT0S"
	}
	var b strings.Builder
	if negative {
		b.WriteString("-P")
	} else {
		b.WriteByte('P')
	}
	if days > 0 {
		b.WriteString(strconv.Itoa(days))
		b.WriteByte('D')
	}
	if hours > 0 || minutes > 0 || seconds > 0 {
		b.WriteByte('T')
		if hours > 0 {
			b.WriteString(strconv.Itoa(hours))
			b.WriteByte('H')
		}
		if minutes > 0 || (hours > 0 && seconds > 0) {
			b.WriteString(strconv.Itoa(minutes))
			b.WriteByte('M')
		}
		if seconds > 0 {
			b.WriteString(strconv.Itoa(seconds))
			b.WriteByte('S')
		}
	}
	return b.String()
}

// formatGeoCoord rounds half-away-from-zero to 6 decimal places matching PHP's
// number_format($v, 6) + sprintf('%1.6F', ...) and avoids "-0.000000".
func formatGeoCoord(v float64) string {
	rounded := math.Round(v*1e6) / 1e6
	if rounded == 0 {
		rounded = 0
	}
	return fmt.Sprintf("%.6f", rounded)
}

// GeoValue formats a [GeographicPosition] as "lat;lon" with 6 decimal digits
// (Eluceo\iCal\Presentation\Component\Property\Value\GeoValue).
type GeoValue struct {
	pos GeographicPosition
}

// NewGeoValue creates a [GeoValue] (GeoValue::__construct).
func NewGeoValue(pos GeographicPosition) GeoValue {
	return GeoValue{pos: pos}
}

// String returns "lat;lon" formatted to 6 decimal places (GeoValue::__toString).
func (v GeoValue) String() string {
	return formatGeoCoord(v.pos.Latitude()) + ";" + formatGeoCoord(v.pos.Longitude())
}

// AppleLocationGeoValue formats a [GeographicPosition] as "geo:lat,lon"
// (Eluceo\iCal\Presentation\Component\Property\Value\AppleLocationGeoValue).
type AppleLocationGeoValue struct {
	pos GeographicPosition
}

// NewAppleLocationGeoValue creates an [AppleLocationGeoValue]
// (AppleLocationGeoValue::__construct).
func NewAppleLocationGeoValue(pos GeographicPosition) AppleLocationGeoValue {
	return AppleLocationGeoValue{pos: pos}
}

// String returns "geo:lat,lon" formatted to 6 decimal places
// (AppleLocationGeoValue::__toString).
func (v AppleLocationGeoValue) String() string {
	return "geo:" + formatGeoCoord(v.pos.Latitude()) + "," + formatGeoCoord(v.pos.Longitude())
}

// BinaryValue formats [BinaryContent] using standard Base64 encoding
// (Eluceo\iCal\Presentation\Component\Property\Value\BinaryValue).
type BinaryValue struct {
	encoded string
}

// NewBinaryValue creates a [BinaryValue] (BinaryValue::__construct).
func NewBinaryValue(content BinaryContent) BinaryValue {
	return BinaryValue{encoded: base64.StdEncoding.EncodeToString(content.data)}
}

// String returns the Base64-encoded bytes (BinaryValue::__toString).
func (v BinaryValue) String() string {
	return v.encoded
}

// ListValue formats a slice of [Value] elements joined by commas
// (Eluceo\iCal\Presentation\Component\Property\Value\ListValue).
type ListValue struct {
	values []Value
}

// NewListValue creates a [ListValue] (ListValue::__construct).
func NewListValue(values ...Value) ListValue {
	return ListValue{values: slices.Clone(values)}
}

// String returns the comma-joined values (ListValue::__toString).
func (v ListValue) String() string {
	if len(v.values) == 0 {
		return ""
	}
	parts := make([]string, len(v.values))
	for i, elem := range v.values {
		if elem != nil {
			parts[i] = elem.String()
		}
	}
	return strings.Join(parts, ",")
}

// URIValue formats a [URI] without surrounding quotes
// (Eluceo\iCal\Presentation\Component\Property\Value\UriValue).
type URIValue struct {
	uri string
}

// NewURIValue creates a [URIValue] (UriValue::__construct).
func NewURIValue(u URI) URIValue {
	return URIValue{uri: u.String()}
}

// String returns the raw URI string (UriValue::__toString).
func (v URIValue) String() string {
	return v.uri
}

// QuotedURIValue formats a [URI] enclosed in double quotes
// (Eluceo\iCal\Presentation\Component\Property\Value\QuotedUriValue).
type QuotedURIValue struct {
	uri string
}

// NewQuotedURIValue creates a [QuotedURIValue] (QuotedUriValue::__construct).
func NewQuotedURIValue(u URI) QuotedURIValue {
	return QuotedURIValue{uri: u.String()}
}

// String returns the double-quoted URI string (QuotedUriValue::__toString).
func (v QuotedURIValue) String() string {
	return `"` + v.uri + `"`
}

// UTCOffsetValue formats a UTC offset as +HHMM / -HHMM, or +HHMMSS / -HHMMSS
// when seconds are non-zero per RFC 5545 Section 3.3.14
// (Eluceo\iCal\Presentation\Component\Property\Value\UtcOffsetValue).
type UTCOffsetValue struct {
	prefix  string
	hours   int
	minutes int
	seconds int
}

// NewUTCOffsetValue creates a [UTCOffsetValue] (UtcOffsetValue::__construct).
func NewUTCOffsetValue(prefix string, hours, minutes int) UTCOffsetValue {
	return UTCOffsetValue{prefix: prefix, hours: hours, minutes: minutes}
}

// UTCOffsetFromSeconds creates a [UTCOffsetValue] from an offset in seconds
// east of UTC (UtcOffsetValue::fromSeconds).
func UTCOffsetFromSeconds(seconds int) UTCOffsetValue {
	prefix := "+"
	if seconds < 0 {
		prefix = "-"
		seconds = -seconds
	}
	hours := seconds / 3600
	rem := seconds % 3600
	minutes := rem / 60
	secs := rem % 60
	return UTCOffsetValue{prefix: prefix, hours: hours, minutes: minutes, seconds: secs}
}

// String returns +HHMM / -HHMM, or +HHMMSS / -HHMMSS when seconds are non-zero
// (UtcOffsetValue::__toString).
func (v UTCOffsetValue) String() string {
	if v.seconds != 0 {
		return fmt.Sprintf("%s%02d%02d%02d", v.prefix, v.hours, v.minutes, v.seconds)
	}
	return fmt.Sprintf("%s%02d%02d", v.prefix, v.hours, v.minutes)
}

// isValidRFC5545Name reports whether name is a non-empty RFC 5545 iana-token /
// x-name consisting exclusively of ASCII letters, digits, and hyphens.
func isValidRFC5545Name(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		b := name[i]
		ok := (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '-'
		if !ok {
			return false
		}
	}
	return true
}

// Parameter represents a property parameter (NAME=VALUE)
// (Eluceo\iCal\Presentation\Component\Property\Parameter).
type Parameter struct {
	name  string
	value Value
}

// NewParameter validates name and creates a [Parameter]
// (Parameter::__construct). Names are uppercased and must match [A-Za-z0-9-]+.
func NewParameter(name string, value Value) (Parameter, error) {
	if !isValidRFC5545Name(name) {
		return Parameter{}, fmt.Errorf("%w: parameter name %q", ErrInvalidIdentifier, name)
	}
	if value == nil {
		return Parameter{}, fmt.Errorf("%w: nil parameter value for %q", ErrInvalidArgument, name)
	}
	rendered := value.String()
	if strings.ContainsAny(rendered, "\r\n\x00") {
		return Parameter{}, fmt.Errorf("%w: control character in parameter %q", ErrInvalidParameterValue, name)
	}
	return Parameter{
		name:  strings.ToUpper(name),
		value: value,
	}, nil
}

// Name returns the uppercased parameter name.
func (p Parameter) Name() string { return p.name }

// Value returns the parameter's [Value].
func (p Parameter) Value() Value { return p.value }

// String returns "NAME=VALUE" using strict RFC 5545 parameter quoting
// (Parameter::__toString). Values containing ":", ";", or "," are enclosed in
// double quotes and embedded double quotes and ASCII control characters are
// stripped so parameter values cannot break out into new parameters or values.
func (p Parameter) String() string {
	if p.value == nil {
		return p.name + "="
	}
	return p.name + "=" + formatParamValue(p.value)
}

func formatParamValue(v Value) string {
	switch val := v.(type) {
	case QuotedURIValue:
		return `"` + sanitizeParamText(val.uri) + `"`
	case ListValue:
		if len(val.values) == 0 {
			return ""
		}
		parts := make([]string, len(val.values))
		for i, elem := range val.values {
			if elem != nil {
				parts[i] = formatParamValue(elem)
			}
		}
		return strings.Join(parts, ",")
	case URIValue:
		clean := sanitizeParamText(val.uri)
		if needsParamQuoting(clean) {
			return `"` + clean + `"`
		}
		return clean
	case TextValue:
		clean := sanitizeParamText(val.raw)
		if needsParamQuoting(clean) {
			return `"` + clean + `"`
		}
		return clean
	default:
		clean := sanitizeParamText(v.String())
		if needsParamQuoting(clean) {
			return `"` + clean + `"`
		}
		return clean
	}
}

func sanitizeParamText(s string) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "\uFFFD")
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == 0x7f || c == '"' {
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func needsParamQuoting(s string) bool {
	return strings.ContainsAny(s, ":;,")
}

// Property represents an RFC 5545 content-line property with optional
// parameters (Eluceo\iCal\Presentation\Component\Property).
type Property struct {
	name       string
	value      Value
	parameters []Parameter
}

// NewProperty validates name and creates a [Property] (Property::__construct).
// Names are uppercased and must match [A-Za-z0-9-]+.
func NewProperty(name string, value Value, parameters ...Parameter) (Property, error) {
	if !isValidRFC5545Name(name) {
		return Property{}, fmt.Errorf("%w: property name %q", ErrInvalidIdentifier, name)
	}
	if value == nil {
		return Property{}, fmt.Errorf("%w: nil property value for %q", ErrInvalidArgument, name)
	}
	rendered := value.String()
	if strings.ContainsAny(rendered, "\r\n\x00") {
		return Property{}, fmt.Errorf("%w: control character in property %q value", ErrInvalidContentLine, name)
	}
	for _, param := range parameters {
		if !isValidRFC5545Name(param.name) {
			return Property{}, fmt.Errorf("%w: parameter name %q", ErrInvalidIdentifier, param.name)
		}
		if param.value != nil && strings.ContainsAny(param.value.String(), "\r\n\x00") {
			return Property{}, fmt.Errorf("%w: control character in parameter %q", ErrInvalidParameterValue, param.name)
		}
	}
	return Property{
		name:       strings.ToUpper(name),
		value:      value,
		parameters: slices.Clone(parameters),
	}, nil
}

// Name returns the uppercased property name.
func (p Property) Name() string { return p.name }

// Value returns the property's [Value].
func (p Property) Value() Value { return p.value }

// Parameters returns a shallow copy of the property's parameters.
func (p Property) Parameters() []Parameter { return slices.Clone(p.parameters) }

// String formats "NAME[;PARAM=VAL...]:VALUE" (Property::__toString).
func (p Property) String() string {
	var b strings.Builder
	b.WriteString(p.name)
	for _, param := range p.parameters {
		b.WriteByte(';')
		b.WriteString(param.String())
	}
	b.WriteByte(':')
	if p.value != nil {
		b.WriteString(p.value.String())
	}
	return b.String()
}

// Component represents a renderable RFC 5545 component such as VCALENDAR,
// VEVENT, VTIMEZONE, STANDARD, DAYLIGHT, or VALARM
// (Eluceo\iCal\Presentation\Component).
type Component struct {
	name       string
	properties []Property
	components []*Component
	subSeq     iter.Seq2[*Component, error]
}

// NewComponent validates name and creates a [Component]
// (Component::__construct). Component names must match [A-Za-z0-9-]+.
func NewComponent(name string, properties []Property, components []*Component) (*Component, error) {
	if !isValidRFC5545Name(name) {
		return nil, fmt.Errorf("%w: component name %q", ErrInvalidIdentifier, name)
	}
	for _, prop := range properties {
		if !isValidRFC5545Name(prop.name) {
			return nil, fmt.Errorf("%w: property name %q", ErrInvalidIdentifier, prop.name)
		}
	}
	return &Component{
		name:       name,
		properties: slices.Clone(properties),
		components: slices.Clone(components),
	}, nil
}

// newStreamingComponent creates a Component whose sub-components are produced
// lazily from seq, supporting streaming EventsGenerator rendering.
func newStreamingComponent(name string, properties []Property, seq iter.Seq2[*Component, error]) (*Component, error) {
	if !isValidRFC5545Name(name) {
		return nil, fmt.Errorf("%w: component name %q", ErrInvalidIdentifier, name)
	}
	return &Component{
		name:       name,
		properties: slices.Clone(properties),
		subSeq:     seq,
	}, nil
}

// Name returns the component name (for example "VCALENDAR" or "VEVENT").
func (c *Component) Name() string { return c.name }

// Properties returns a shallow copy of the component's properties.
func (c *Component) Properties() []Property { return slices.Clone(c.properties) }

// WithProperty returns a cloned [Component] with prop appended
// (Component::withProperty). The original component is not mutated.
func (c *Component) WithProperty(prop Property) *Component {
	props := make([]Property, len(c.properties)+1)
	copy(props, c.properties)
	props[len(c.properties)] = prop
	return &Component{
		name:       c.name,
		properties: props,
		components: slices.Clone(c.components),
		subSeq:     c.subSeq,
	}
}

// WithComponent returns a cloned [Component] with child appended. The original
// component is not mutated.
func (c *Component) WithComponent(child *Component) *Component {
	if child == nil {
		return c
	}
	children := make([]*Component, len(c.components)+1)
	copy(children, c.components)
	children[len(c.components)] = child
	return &Component{
		name:       c.name,
		properties: slices.Clone(c.properties),
		components: children,
		subSeq:     c.subSeq,
	}
}

// ContentLines yields every [ContentLine] of c in RFC 5545 order
// (Component::getIterator).
func (c *Component) ContentLines() iter.Seq2[ContentLine, error] {
	return func(yield func(ContentLine, error) bool) {
		c.emitContentLines(yield)
	}
}

func (c *Component) emitContentLines(yield func(ContentLine, error) bool) bool {
	if !isValidRFC5545Name(c.name) {
		yield(ContentLine{}, fmt.Errorf("%w: component name %q", ErrInvalidIdentifier, c.name))
		return false
	}
	beginLine, err := NewContentLine("BEGIN:" + c.name)
	if err != nil {
		yield(ContentLine{}, err)
		return false
	}
	if !yield(beginLine, nil) {
		return false
	}
	for _, prop := range c.properties {
		if !isValidRFC5545Name(prop.name) {
			yield(ContentLine{}, fmt.Errorf("%w: property name %q", ErrInvalidIdentifier, prop.name))
			return false
		}
		line, err := NewContentLine(prop.String())
		if err != nil {
			yield(ContentLine{}, err)
			return false
		}
		if !yield(line, nil) {
			return false
		}
	}
	if c.subSeq != nil {
		for sub, err := range c.subSeq {
			if err != nil {
				yield(ContentLine{}, err)
				return false
			}
			if sub == nil {
				continue
			}
			if !sub.emitContentLines(yield) {
				return false
			}
		}
	}
	for _, sub := range c.components {
		if sub == nil {
			continue
		}
		if !sub.emitContentLines(yield) {
			return false
		}
	}
	endLine, err := NewContentLine("END:" + c.name)
	if err != nil {
		yield(ContentLine{}, err)
		return false
	}
	return yield(endLine, nil)
}

// WriteTo writes the folded RFC 5545 representation of c to w, returning the
// number of bytes written and any error.
func (c *Component) WriteTo(w io.Writer) (int64, error) {
	if c == nil {
		return 0, fmt.Errorf("%w: nil component", ErrInvalidArgument)
	}
	if w == nil {
		return 0, fmt.Errorf("%w: nil writer", ErrInvalidArgument)
	}
	var total int64
	for line, err := range c.ContentLines() {
		if err != nil {
			return total, err
		}
		n, werr := io.WriteString(w, line.String())
		total += int64(n)
		if werr != nil {
			return total, werr
		}
	}
	return total, nil
}

// Render returns the complete folded RFC 5545 string for c with CRLF line
// endings (Component::__toString).
func (c *Component) Render() (string, error) {
	if c == nil {
		return "", fmt.Errorf("%w: nil component", ErrInvalidArgument)
	}
	var b strings.Builder
	if _, err := c.WriteTo(&b); err != nil {
		return "", err
	}
	return b.String(), nil
}
