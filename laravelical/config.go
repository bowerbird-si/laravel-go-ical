package laravelical

import (
	"context"
	"fmt"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-ical"
)

const (
	// ContentType is the default MIME type for RFC 5545 iCalendar payloads.
	ContentType = "text/calendar; charset=utf-8"

	// DefaultFilename is the default attachment filename used when none is
	// supplied to [MailAttachment].
	DefaultFilename = "calendar.ics"
)

// RFC 5546 iTIP method tokens commonly used with text/calendar responses and
// mail attachments.
const (
	MethodPublish        = "PUBLISH"
	MethodRequest        = "REQUEST"
	MethodReply          = "REPLY"
	MethodCancel         = "CANCEL"
	MethodAdd            = "ADD"
	MethodRefresh        = "REFRESH"
	MethodCounter        = "COUNTER"
	MethodDeclineCounter = "DECLINECOUNTER"
)

// Config holds application defaults for the Laravel iCalendar adapter.
type Config struct {
	// ProductIdentifier overrides [ical.DefaultProductIdentifier] when rendering
	// calendars whose ProductIdentifier is still the package default.
	ProductIdentifier string

	// DefaultMethod optionally sets the default iTIP method parameter (for
	// example "PUBLISH" or "REQUEST") on Content-Type headers when not
	// overridden per call.
	DefaultMethod string

	// DefaultFilename sets the fallback filename for [Service.MailAttachment]
	// when an empty filename is passed. Defaults to "calendar.ics".
	DefaultFilename string

	// Factory optionally overrides the [ical.CalendarFactory] used by [Service].
	Factory *ical.CalendarFactory
}

// DefaultConfig returns the default adapter configuration.
func DefaultConfig() Config {
	return Config{
		DefaultFilename: DefaultFilename,
	}
}

// Validate checks that c contains safe, well-formed settings.
func (c Config) Validate() error {
	if c.ProductIdentifier != "" && strings.ContainsAny(c.ProductIdentifier, "\r\n\x00") {
		return fmt.Errorf("%w: ProductIdentifier contains control characters", ical.ErrInvalidArgument)
	}
	if c.DefaultMethod != "" {
		if _, err := normalizeMethod(c.DefaultMethod); err != nil {
			return err
		}
	}
	if c.DefaultFilename != "" {
		if _, err := validateFilename(c.DefaultFilename); err != nil {
			return err
		}
	}
	return nil
}

// Package installs the iCalendar adapter in a Laravel for Go application.
type Package struct {
	configure []func(*Config)
}

var _ laravel.Package = (*Package)(nil)

// New creates a Laravel [Package] for iCalendar helpers. Callbacks amend
// [DefaultConfig] in order during [Package.Register].
func New(configure ...func(*Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

type serviceKey struct{}

// Register validates the configuration and registers [Service] on app.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return fmt.Errorf("laravelical: %w: nil package", ical.ErrInvalidArgument)
	}
	cfg := DefaultConfig()
	for _, fn := range p.configure {
		if fn != nil {
			fn(&cfg)
		}
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("laravelical: %w", err)
	}
	svc := Service{config: cfg}
	app.Services(svc)
	app.Middleware(func(m *laravel.Middleware) {
		m.Global.Prepend(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			return next(r.WithContext(context.WithValue(r.Context(), serviceKey{}, svc)))
		}))
	})
	return nil
}

// Service renders iCalendar HTTP responses and mail attachments using the
// application's [Config]. Obtain one from a request with [From].
type Service struct {
	config Config
}

// From returns the [Service] attached to r's application, or a default service
// when r is nil or [Package] was not registered.
func From(r *web.Request) *Service {
	if r != nil && r.Request != nil {
		if svc, ok := r.Context().Value(serviceKey{}).(Service); ok {
			return &svc
		}
	}
	return &Service{config: DefaultConfig()}
}

// ConfigFrom returns a copy of the [Config] active for r.
func ConfigFrom(r *web.Request) Config {
	return From(r).config
}
