package laravelical

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-ical"
)

// ResponseOption configures [Response], [Download], [ComponentResponse], and
// [DownloadComponent].
type ResponseOption func(*responseConfig)

type responseConfig struct {
	factory        *ical.CalendarFactory
	method         string
	calendarMethod bool
	disposition    string
	filename       string
}

// WithFactory overrides the [*ical.CalendarFactory] used to render a calendar.
func WithFactory(factory *ical.CalendarFactory) ResponseOption {
	return func(c *responseConfig) {
		c.factory = factory
	}
}

// WithMethod sets a validated RFC 5546 method parameter (for example "PUBLISH"
// or "REQUEST") on the text/calendar Content-Type header and synchronizes the
// VCALENDAR METHOD property, returning [ical.ErrInvalidArgument] if the
// component already carries a conflicting METHOD property.
func WithMethod(method string) ResponseOption {
	return func(c *responseConfig) {
		c.method = method
	}
}

// WithCalendarMethod sets the Content-Type method parameter and synchronizes
// the VCALENDAR METHOD property. It behaves identically to [WithMethod] and
// rejects conflicting METHOD properties on the component.
func WithCalendarMethod(method string) ResponseOption {
	return func(c *responseConfig) {
		c.method = method
		c.calendarMethod = true
	}
}

// WithFilename sets Content-Disposition to attachment with filename.
func WithFilename(filename string) ResponseOption {
	return func(c *responseConfig) {
		c.disposition = "attachment"
		c.filename = filename
	}
}

// WithInlineDisposition sets Content-Disposition to inline with filename.
func WithInlineDisposition(filename string) ResponseOption {
	return func(c *responseConfig) {
		c.disposition = "inline"
		c.filename = filename
	}
}

// Response renders cal into a 200 OK [*web.Response] with Content-Type
// "text/calendar; charset=utf-8" and "X-Content-Type-Options: nosniff".
func Response(cal *ical.Calendar, opts ...ResponseOption) (*web.Response, error) {
	return (&Service{config: DefaultConfig()}).Response(cal, opts...)
}

// Download renders cal into an attachment [*web.Response] with Content-Type
// "text/calendar; charset=utf-8", a safe RFC 6266 Content-Disposition header
// for filename, and "X-Content-Type-Options: nosniff".
func Download(cal *ical.Calendar, filename string, opts ...ResponseOption) (*web.Response, error) {
	return (&Service{config: DefaultConfig()}).Download(cal, filename, opts...)
}

// ComponentResponse renders a pre-built [*ical.Component] into a 200 OK
// text/calendar [*web.Response].
func ComponentResponse(comp *ical.Component, opts ...ResponseOption) (*web.Response, error) {
	return (&Service{config: DefaultConfig()}).ComponentResponse(comp, opts...)
}

// DownloadComponent renders a pre-built [*ical.Component] into a text/calendar
// attachment [*web.Response].
func DownloadComponent(comp *ical.Component, filename string, opts ...ResponseOption) (*web.Response, error) {
	return (&Service{config: DefaultConfig()}).DownloadComponent(comp, filename, opts...)
}

// Response renders cal using the service's defaults and any per-call options.
func (s *Service) Response(cal *ical.Calendar, opts ...ResponseOption) (*web.Response, error) {
	if cal == nil {
		return nil, fmt.Errorf("%w: nil calendar", ical.ErrInvalidArgument)
	}
	cfg, err := s.resolveResponseConfig(opts)
	if err != nil {
		return nil, err
	}
	comp, err := s.buildCalendarComponent(cal, cfg.factory, cfg.method, cfg.calendarMethod)
	if err != nil {
		return nil, err
	}
	return buildResponse(comp, cfg)
}

// Download renders cal as a file download using the service's defaults.
func (s *Service) Download(cal *ical.Calendar, filename string, opts ...ResponseOption) (*web.Response, error) {
	if filename == "" {
		return nil, fmt.Errorf("%w: empty download filename", ical.ErrInvalidArgument)
	}
	all := make([]ResponseOption, 0, len(opts)+1)
	all = append(all, WithFilename(filename))
	all = append(all, opts...)
	return s.Response(cal, all...)
}

// ComponentResponse renders comp as a text/calendar [*web.Response].
func (s *Service) ComponentResponse(comp *ical.Component, opts ...ResponseOption) (*web.Response, error) {
	if comp == nil {
		return nil, fmt.Errorf("%w: nil component", ical.ErrInvalidArgument)
	}
	cfg, err := s.resolveResponseConfig(opts)
	if err != nil {
		return nil, err
	}
	if cfg.method != "" {
		comp, err = syncMethodProperty(comp, cfg.method)
		if err != nil {
			return nil, err
		}
	}
	return buildResponse(comp, cfg)
}

// DownloadComponent renders comp as a text/calendar file download.
func (s *Service) DownloadComponent(comp *ical.Component, filename string, opts ...ResponseOption) (*web.Response, error) {
	if filename == "" {
		return nil, fmt.Errorf("%w: empty download filename", ical.ErrInvalidArgument)
	}
	all := make([]ResponseOption, 0, len(opts)+1)
	all = append(all, WithFilename(filename))
	all = append(all, opts...)
	return s.ComponentResponse(comp, all...)
}

func (s *Service) resolveResponseConfig(opts []ResponseOption) (responseConfig, error) {
	cfg := responseConfig{
		factory: s.config.Factory,
		method:  s.config.DefaultMethod,
	}
	for _, opt := range opts {
		if opt == nil {
			return responseConfig{}, fmt.Errorf("%w: nil response option", ical.ErrInvalidArgument)
		}
		opt(&cfg)
	}
	if cfg.method != "" {
		normalized, err := normalizeMethod(cfg.method)
		if err != nil {
			return responseConfig{}, err
		}
		cfg.method = normalized
	}
	if cfg.filename != "" {
		clean, err := validateFilename(cfg.filename)
		if err != nil {
			return responseConfig{}, err
		}
		cfg.filename = clean
	}
	return cfg, nil
}

func (s *Service) buildCalendarComponent(
	cal *ical.Calendar,
	factory *ical.CalendarFactory,
	method string,
	attachMethod bool,
) (*ical.Component, error) {
	if factory == nil {
		factory = ical.NewCalendarFactory()
	}
	target := cal
	if s.config.ProductIdentifier != "" && cal.ProductIdentifier() == ical.DefaultProductIdentifier {
		cloned := ical.NewCalendarWithEvents(cal.Events()).
			SetProductIdentifier(s.config.ProductIdentifier)
		if name, ok := cal.CalName(); ok {
			cloned.SetCalName(name)
		}
		if desc, ok := cal.CalDescription(); ok {
			cloned.SetCalDescription(desc)
		}
		if ttl, ok := cal.PublishedTTL(); ok {
			cloned.SetPublishedTTL(&ttl)
		}
		for _, tz := range cal.TimeZones() {
			cloned.AddTimeZone(tz)
		}
		target = cloned
	}
	comp, err := factory.CreateCalendar(target)
	if err != nil {
		return nil, err
	}
	if method != "" {
		comp, err = syncMethodProperty(comp, method)
		if err != nil {
			return nil, err
		}
	}
	return comp, nil
}

func syncMethodProperty(comp *ical.Component, method string) (*ical.Component, error) {
	found := 0
	for _, p := range comp.Properties() {
		if p.Name() != "METHOD" {
			continue
		}
		found++
		existing := ""
		if p.Value() != nil {
			existing = strings.ToUpper(strings.TrimSpace(p.Value().String()))
		}
		if existing != method {
			return nil, fmt.Errorf("%w: calendar METHOD %q conflicts with requested method %q", ical.ErrInvalidArgument, existing, method)
		}
		if found > 1 {
			return nil, fmt.Errorf("%w: calendar contains multiple METHOD properties", ical.ErrInvalidArgument)
		}
	}
	if found == 1 {
		return comp, nil
	}
	prop, err := ical.NewProperty("METHOD", ical.NewTextValue(method))
	if err != nil {
		return nil, err
	}
	return comp.WithProperty(prop), nil
}

func buildResponse(comp *ical.Component, cfg responseConfig) (*web.Response, error) {
	body, err := comp.Render()
	if err != nil {
		return nil, err
	}
	res := &web.Response{
		Status: http.StatusOK,
		Header: http.Header{
			"Content-Type":           []string{formatContentType(cfg.method)},
			"X-Content-Type-Options": []string{"nosniff"},
		},
		Body: []byte(body),
	}
	if cfg.disposition != "" && cfg.filename != "" {
		res.Header.Set("Content-Disposition", formatContentDisposition(cfg.disposition, cfg.filename))
	}
	return res, nil
}

func formatContentType(method string) string {
	if method == "" {
		return ContentType
	}
	return ContentType + "; method=" + method
}

func normalizeMethod(method string) (string, error) {
	m := strings.ToUpper(strings.TrimSpace(method))
	if m == "" {
		return "", fmt.Errorf("%w: empty iCalendar method", ical.ErrInvalidArgument)
	}
	for i := 0; i < len(m); i++ {
		b := m[i]
		ok := (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '-'
		if !ok {
			return "", fmt.Errorf("%w: invalid iCalendar method %q", ical.ErrInvalidArgument, method)
		}
	}
	return m, nil
}

func validateFilename(name string) (string, error) {
	if name == "" || name == "." || name == ".." {
		return "", fmt.Errorf("%w: invalid filename %q", ical.ErrInvalidArgument, name)
	}
	if !utf8.ValidString(name) {
		return "", fmt.Errorf("%w: filename is not valid UTF-8", ical.ErrInvalidArgument)
	}
	for i := 0; i < len(name); i++ {
		b := name[i]
		if b < 0x20 || b == 0x7f || b == '/' || b == '\\' || b == '"' {
			return "", fmt.Errorf("%w: invalid character in filename %q", ical.ErrInvalidArgument, name)
		}
	}
	return name, nil
}

func formatContentDisposition(disposition, filename string) string {
	asciiFallback := make([]byte, 0, len(filename))
	needsExt := false
	for i := 0; i < len(filename); i++ {
		b := filename[i]
		if b >= 0x20 && b <= 0x7e && b != '"' && b != '\\' && b != ';' {
			asciiFallback = append(asciiFallback, b)
		} else {
			needsExt = true
			if b == ';' {
				asciiFallback = append(asciiFallback, '_')
			} else if b >= 0x80 {
				asciiFallback = append(asciiFallback, '_')
			}
		}
	}
	fallback := string(asciiFallback)
	if strings.Trim(fallback, "_") == "" {
		fallback = DefaultFilename
	}
	if !needsExt {
		return fmt.Sprintf(`%s; filename="%s"`, disposition, fallback)
	}
	encoded := encodeRFC5987(filename)
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, disposition, fallback, encoded)
}

func encodeRFC5987(s string) string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(len(s) * 2)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isRFC5987AttrChar(c) {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hexDigits[c>>4])
		b.WriteByte(hexDigits[c&0x0f])
	}
	return b.String()
}

func isRFC5987AttrChar(c byte) bool {
	if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
		return true
	}
	switch c {
	case '!', '#', '$', '&', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	default:
		return false
	}
}
