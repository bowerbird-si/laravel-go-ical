package laravelical

import (
	"fmt"

	"go.laravel.com/mail"

	"github.com/bowerbird-si/laravel-go-ical"
)

// AttachmentOption configures [MailAttachment] and [ComponentAttachment].
type AttachmentOption func(*attachmentConfig)

type attachmentConfig struct {
	factory        *ical.CalendarFactory
	method         string
	calendarMethod bool
}

// WithAttachmentFactory overrides the [*ical.CalendarFactory] used to render a
// calendar for a mail attachment.
func WithAttachmentFactory(factory *ical.CalendarFactory) AttachmentOption {
	return func(c *attachmentConfig) {
		c.factory = factory
	}
}

// WithAttachmentMethod sets the RFC 5546 method parameter on the attachment's
// text/calendar MIME type (for example "REQUEST" for calendar invites).
func WithAttachmentMethod(method string) AttachmentOption {
	return func(c *attachmentConfig) {
		c.method = method
	}
}

// WithAttachmentCalendarMethod sets the MIME method parameter and also appends
// a METHOD property to the rendered VCALENDAR component when not already
// present.
func WithAttachmentCalendarMethod(method string) AttachmentOption {
	return func(c *attachmentConfig) {
		c.method = method
		c.calendarMethod = true
	}
}

// MailAttachment renders cal into an in-memory [mail.Attachment] with MIME
// type "text/calendar; charset=utf-8" (or with "; method=..." when configured).
// Passing an empty filename defaults to [DefaultFilename] ("calendar.ics").
func MailAttachment(cal *ical.Calendar, filename string, opts ...AttachmentOption) (mail.Attachment, error) {
	return (&Service{config: DefaultConfig()}).MailAttachment(cal, filename, opts...)
}

// ComponentAttachment renders comp into an in-memory [mail.Attachment] with
// MIME type "text/calendar; charset=utf-8". Passing an empty filename defaults
// to [DefaultFilename] ("calendar.ics").
func ComponentAttachment(comp *ical.Component, filename string, opts ...AttachmentOption) (mail.Attachment, error) {
	return (&Service{config: DefaultConfig()}).ComponentAttachment(comp, filename, opts...)
}

// MailAttachment renders cal into a [mail.Attachment] using the service's
// defaults and any per-call options.
func (s *Service) MailAttachment(cal *ical.Calendar, filename string, opts ...AttachmentOption) (mail.Attachment, error) {
	if cal == nil {
		return mail.Attachment{}, fmt.Errorf("%w: nil calendar", ical.ErrInvalidArgument)
	}
	cfg, safeName, err := s.resolveAttachmentConfig(filename, opts)
	if err != nil {
		return mail.Attachment{}, err
	}
	comp, err := s.buildCalendarComponent(cal, cfg.factory, cfg.method, cfg.calendarMethod)
	if err != nil {
		return mail.Attachment{}, err
	}
	return buildAttachment(comp, safeName, cfg.method)
}

// ComponentAttachment renders comp into a [mail.Attachment] using the service's
// defaults and any per-call options.
func (s *Service) ComponentAttachment(comp *ical.Component, filename string, opts ...AttachmentOption) (mail.Attachment, error) {
	if comp == nil {
		return mail.Attachment{}, fmt.Errorf("%w: nil component", ical.ErrInvalidArgument)
	}
	cfg, safeName, err := s.resolveAttachmentConfig(filename, opts)
	if err != nil {
		return mail.Attachment{}, err
	}
	if cfg.calendarMethod && cfg.method != "" {
		comp, err = ensureMethodProperty(comp, cfg.method)
		if err != nil {
			return mail.Attachment{}, err
		}
	}
	return buildAttachment(comp, safeName, cfg.method)
}

func (s *Service) resolveAttachmentConfig(filename string, opts []AttachmentOption) (attachmentConfig, string, error) {
	cfg := attachmentConfig{
		factory: s.config.Factory,
		method:  s.config.DefaultMethod,
	}
	for _, opt := range opts {
		if opt == nil {
			return attachmentConfig{}, "", fmt.Errorf("%w: nil attachment option", ical.ErrInvalidArgument)
		}
		opt(&cfg)
	}
	if cfg.method != "" {
		normalized, err := normalizeMethod(cfg.method)
		if err != nil {
			return attachmentConfig{}, "", err
		}
		cfg.method = normalized
	}
	if filename == "" {
		if s.config.DefaultFilename != "" {
			filename = s.config.DefaultFilename
		} else {
			filename = DefaultFilename
		}
	}
	safeName, err := validateFilename(filename)
	if err != nil {
		return attachmentConfig{}, "", err
	}
	return cfg, safeName, nil
}

func buildAttachment(comp *ical.Component, filename, method string) (mail.Attachment, error) {
	rendered, err := comp.Render()
	if err != nil {
		return mail.Attachment{}, err
	}
	return mail.AttachData([]byte(rendered), filename).WithMime(formatContentType(method)), nil
}
