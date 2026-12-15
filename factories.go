// Ported from eluceo/ical 2.18.0 (MIT).

package ical

import (
	"fmt"
	"iter"
)

// DateTimeFactory creates DATE-TIME properties with optional TZID parameters
// (Eluceo\iCal\Presentation\Factory\DateTimeFactory).
type DateTimeFactory struct{}

// NewDateTimeFactory creates a [DateTimeFactory].
func NewDateTimeFactory() *DateTimeFactory {
	return &DateTimeFactory{}
}

// CreatePropertyFromDateTime builds a DATE-TIME [Property] for dt, adding a
// TZID parameter when dt has a non-UTC timezone
// (DateTimeFactory::createProperty with DateTime). Unnamed fixed zones with
// applyTimeZone=true return [ErrInvalidTimeZone].
func (*DateTimeFactory) CreatePropertyFromDateTime(propertyName string, dt DateTime) (Property, error) {
	var params []Parameter
	if dt.HasTimeZone() {
		tzName := dt.Location().String()
		if tzName == "" {
			return Property{}, fmt.Errorf("%w: timezone location has empty TZID", ErrInvalidTimeZone)
		}
		if tzName != "UTC" {
			p, err := NewParameter("TZID", NewTextValue(tzName))
			if err != nil {
				return Property{}, err
			}
			params = append(params, p)
		}
	}
	return NewProperty(propertyName, NewDateTimeValue(dt), params...)
}

// CreatePropertyFromTimestamp builds a UTC DATE-TIME [Property] for ts
// (DateTimeFactory::createProperty with Timestamp).
func (*DateTimeFactory) CreatePropertyFromTimestamp(propertyName string, ts Timestamp) (Property, error) {
	return NewProperty(propertyName, NewDateTimeValueFromTimestamp(ts))
}

// AlarmFactory converts [Alarm] domain value objects into VALARM components
// (Eluceo\iCal\Presentation\Factory\AlarmFactory).
type AlarmFactory struct{}

// NewAlarmFactory creates an [AlarmFactory].
func NewAlarmFactory() *AlarmFactory {
	return &AlarmFactory{}
}

// CreateComponent creates a VALARM [Component] for alarm
// (AlarmFactory::createComponent).
func (*AlarmFactory) CreateComponent(alarm *Alarm) (*Component, error) {
	if alarm == nil {
		return nil, fmt.Errorf("%w: nil alarm", ErrInvalidArgument)
	}
	var props []Property

	switch action := alarm.Action().(type) {
	case AudioAction:
		p, err := NewProperty("ACTION", NewTextValue("AUDIO"))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	case EmailAction:
		pAction, err := NewProperty("ACTION", NewTextValue("EMAIL"))
		if err != nil {
			return nil, err
		}
		pSummary, err := NewProperty("SUMMARY", NewTextValue(action.Summary()))
		if err != nil {
			return nil, err
		}
		pDesc, err := NewProperty("DESCRIPTION", NewTextValue(action.Description()))
		if err != nil {
			return nil, err
		}
		props = append(props, pAction, pSummary, pDesc)
		af := NewAttendeeFactory()
		for _, att := range action.Attendees() {
			pAtt, err := af.CreateProperty(att)
			if err != nil {
				return nil, err
			}
			props = append(props, pAtt)
		}
	case DisplayAction:
		pAction, err := NewProperty("ACTION", NewTextValue("DISPLAY"))
		if err != nil {
			return nil, err
		}
		pDesc, err := NewProperty("DESCRIPTION", NewTextValue(action.Description()))
		if err != nil {
			return nil, err
		}
		props = append(props, pAction, pDesc)
	default:
		return nil, fmt.Errorf("%w: unsupported alarm action %T", ErrInvalidArgument, alarm.Action())
	}

	switch trigger := alarm.Trigger().(type) {
	case AbsoluteDateTimeTrigger:
		valParam, err := NewParameter("VALUE", NewTextValue("DATE-TIME"))
		if err != nil {
			return nil, err
		}
		// RFC 5545 Section 3.8.6.3 requires absolute TRIGGER values in UTC.
		var dtVal DateTimeValue
		if dt, ok := trigger.DateTime(); ok {
			dtVal = NewDateTimeValueFromTimestamp(NewTimestamp(dt.Time()))
		} else if ts, ok := trigger.Timestamp(); ok {
			dtVal = NewDateTimeValueFromTimestamp(ts)
		} else {
			return nil, fmt.Errorf("%w: empty absolute alarm trigger", ErrInvalidArgument)
		}
		p, err := NewProperty("TRIGGER", dtVal, valParam)
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	case RelativeTrigger:
		var params []Parameter
		if trigger.IsRelatedToEnd() {
			relParam, err := NewParameter("RELATED", NewTextValue("END"))
			if err != nil {
				return nil, err
			}
			params = append(params, relParam)
		}
		p, err := NewProperty("TRIGGER", NewDurationValue(trigger.Duration()), params...)
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	default:
		return nil, fmt.Errorf("%w: unsupported alarm trigger %T", ErrInvalidArgument, alarm.Trigger())
	}

	if alarm.IsRepeated() {
		interval, _ := alarm.RepeatInterval()
		pRepeat, err := NewProperty("REPEAT", NewIntegerValue(alarm.RepeatCount()))
		if err != nil {
			return nil, err
		}
		pDur, err := NewProperty("DURATION", NewDurationValue(interval))
		if err != nil {
			return nil, err
		}
		props = append(props, pRepeat, pDur)
	}

	return NewComponent("VALARM", props, nil)
}

// AttendeeFactory converts [Attendee] domain entities into ATTENDEE properties
// (Eluceo\iCal\Presentation\Factory\AttendeeFactory).
type AttendeeFactory struct{}

// NewAttendeeFactory creates an [AttendeeFactory].
func NewAttendeeFactory() *AttendeeFactory {
	return &AttendeeFactory{}
}

// CreateProperty builds an ATTENDEE [Property] for attendee
// (AttendeeFactory::createProperty).
func (*AttendeeFactory) CreateProperty(attendee *Attendee) (Property, error) {
	if attendee == nil {
		return Property{}, fmt.Errorf("%w: nil attendee", ErrInvalidArgument)
	}
	var params []Parameter

	if cutype, ok := attendee.CalendarUserType(); ok {
		val := cutype
		if !val.IsValid() {
			val = CalendarUserTypeUnknown
		}
		p, err := NewParameter("CUTYPE", NewTextValue(val.String()))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if attendee.HasMembers() {
		vals := make([]Value, 0, len(attendee.members))
		for _, m := range attendee.members {
			vals = append(vals, NewQuotedURIValue(m.EmailAddress().ToURI()))
		}
		p, err := NewParameter("MEMBER", NewListValue(vals...))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if role, ok := attendee.Role(); ok {
		if !role.IsValid() {
			return Property{}, fmt.Errorf("%w: unknown role type %q", ErrInvalidArgument, role)
		}
		p, err := NewParameter("ROLE", NewTextValue(role.String()))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if stat, ok := attendee.ParticipationStatus(); ok {
		if !stat.IsValid() {
			return Property{}, fmt.Errorf("%w: unknown participation status %q", ErrInvalidArgument, stat)
		}
		p, err := NewParameter("PARTSTAT", NewTextValue(stat.String()))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if attendee.IsRSVPEnabled() {
		p, err := NewParameter("RSVP", NewBooleanValue(true))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if attendee.HasDelegatedTo() {
		vals := make([]Value, 0, len(attendee.delegatedTo))
		for _, addr := range attendee.delegatedTo {
			vals = append(vals, NewQuotedURIValue(addr.ToURI()))
		}
		p, err := NewParameter("DELEGATED-TO", NewListValue(vals...))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if attendee.HasDelegatedFrom() {
		vals := make([]Value, 0, len(attendee.delegatedFrom))
		for _, addr := range attendee.delegatedFrom {
			vals = append(vals, NewQuotedURIValue(addr.ToURI()))
		}
		p, err := NewParameter("DELEGATED-FROM", NewListValue(vals...))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if attendee.HasSentBy() {
		if len(attendee.sentBy) > 1 {
			return Property{}, fmt.Errorf("%w: RFC 5545 allows at most one SENT-BY address per attendee", ErrInvalidArgument)
		}
		p, err := NewParameter("SENT-BY", NewQuotedURIValue(attendee.sentBy[0].ToURI()))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if cn, ok := attendee.DisplayName(); ok {
		p, err := NewParameter("CN", NewTextValue(cn))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if dir, ok := attendee.DirectoryEntryReference(); ok {
		p, err := NewParameter("DIR", NewQuotedURIValue(dir))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	if lang, ok := attendee.Language(); ok {
		p, err := NewParameter("LANGUAGE", NewTextValue(lang))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}

	return NewProperty("ATTENDEE", NewURIValue(attendee.EmailAddress().ToURI()), params...)
}

// EventFactoryOption customizes an [EventFactory].
type EventFactoryOption func(*EventFactory)

// WithAlarmFactory overrides the [AlarmFactory] used by [EventFactory].
func WithAlarmFactory(f *AlarmFactory) EventFactoryOption {
	return func(ef *EventFactory) {
		if f != nil {
			ef.alarmFactory = f
		}
	}
}

// WithDateTimeFactory overrides the [DateTimeFactory] used by [EventFactory].
func WithDateTimeFactory(f *DateTimeFactory) EventFactoryOption {
	return func(ef *EventFactory) {
		if f != nil {
			ef.dateTimeFactory = f
		}
	}
}

// WithAttendeeFactory overrides the [AttendeeFactory] used by [EventFactory].
func WithAttendeeFactory(f *AttendeeFactory) EventFactoryOption {
	return func(ef *EventFactory) {
		if f != nil {
			ef.attendeeFactory = f
		}
	}
}

// WithEventCustomizer installs a hook called after the standard VEVENT
// component is constructed so applications can attach custom or recurrence
// properties (such as RRULE, EXDATE, TRANSP, or X-* properties), mirroring
// eluceo/ical's custom EventFactory subclass pattern.
func WithEventCustomizer(fn func(event *Event, component *Component) (*Component, error)) EventFactoryOption {
	return func(ef *EventFactory) {
		ef.customizer = fn
	}
}

// EventFactory converts [Event] domain entities into VEVENT components
// (Eluceo\iCal\Presentation\Factory\EventFactory).
type EventFactory struct {
	alarmFactory    *AlarmFactory
	dateTimeFactory *DateTimeFactory
	attendeeFactory *AttendeeFactory
	customizer      func(event *Event, component *Component) (*Component, error)
}

// NewEventFactory creates an [EventFactory] with optional collaborator
// overrides and customizer hooks (EventFactory::__construct).
func NewEventFactory(opts ...EventFactoryOption) *EventFactory {
	ef := &EventFactory{
		alarmFactory:    NewAlarmFactory(),
		dateTimeFactory: NewDateTimeFactory(),
		attendeeFactory: NewAttendeeFactory(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(ef)
		}
	}
	return ef
}

// CreateComponents lazily converts each [Event] in events into a VEVENT
// [Component] (EventFactory::createComponents).
func (f *EventFactory) CreateComponents(events Events) iter.Seq2[*Component, error] {
	return func(yield func(*Component, error) bool) {
		if events == nil {
			return
		}
		for ev := range events.All() {
			comp, err := f.CreateComponent(ev)
			if !yield(comp, err) {
				return
			}
			if err != nil {
				return
			}
		}
	}
}

// CreateComponent converts event into a VEVENT [Component]
// (EventFactory::createComponent).
func (f *EventFactory) CreateComponent(event *Event) (*Component, error) {
	if event == nil {
		return nil, fmt.Errorf("%w: nil event", ErrInvalidArgument)
	}
	props, err := f.properties(event)
	if err != nil {
		return nil, err
	}
	var subComponents []*Component
	for _, alarm := range event.alarms {
		comp, err := f.alarmFactory.CreateComponent(alarm)
		if err != nil {
			return nil, err
		}
		subComponents = append(subComponents, comp)
	}
	comp, err := NewComponent("VEVENT", props, subComponents)
	if err != nil {
		return nil, err
	}
	if f.customizer != nil {
		comp, err = f.customizer(event, comp)
		if err != nil {
			return nil, err
		}
	}
	return comp, nil
}

func (f *EventFactory) properties(event *Event) ([]Property, error) {
	var props []Property

	uidProp, err := NewProperty("UID", NewTextValue(event.UniqueIdentifier().String()))
	if err != nil {
		return nil, err
	}
	dtstampProp, err := NewProperty("DTSTAMP", NewDateTimeValueFromTimestamp(event.TouchedAt()))
	if err != nil {
		return nil, err
	}
	props = append(props, uidProp, dtstampProp)

	if lm, ok := event.LastModified(); ok {
		p, err := NewProperty("LAST-MODIFIED", NewDateTimeValueFromTimestamp(lm))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}

	if summary, ok := event.Summary(); ok {
		p, err := NewProperty("SUMMARY", NewTextValue(summary))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}

	if desc, ok := event.Description(); ok {
		p, err := NewProperty("DESCRIPTION", NewTextValue(desc))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}

	if htmlDesc, ok := event.HTMLDescription(); ok {
		fmtParam, err := NewParameter("FMTTYPE", NewTextValue("text/html"))
		if err != nil {
			return nil, err
		}
		p, err := NewProperty("X-ALT-DESC", NewTextValue(htmlDesc), fmtParam)
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}

	if u, ok := event.URL(); ok {
		p, err := NewProperty("URL", NewURIValue(u))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}

	if occ, ok := event.Occurrence(); ok {
		occProps, err := f.occurrenceProperties(occ)
		if err != nil {
			return nil, err
		}
		props = append(props, occProps...)
	}

	if loc, ok := event.Location(); ok {
		locProps, err := f.locationProperties(loc)
		if err != nil {
			return nil, err
		}
		props = append(props, locProps...)
	}

	if org, ok := event.Organizer(); ok {
		orgProp, err := f.organizerProperty(org)
		if err != nil {
			return nil, err
		}
		props = append(props, orgProp)
	}

	for _, attendee := range event.attendees {
		p, err := f.attendeeFactory.CreateProperty(attendee)
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}

	if event.HasCategories() {
		vals := make([]Value, 0, len(event.categories))
		for _, c := range event.categories {
			vals = append(vals, NewTextValue(c.String()))
		}
		p, err := NewProperty("CATEGORIES", NewListValue(vals...))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}

	if status, ok := event.Status(); ok {
		if !status.IsValid() {
			return nil, fmt.Errorf("%w: unknown event status %q", ErrInvalidArgument, status)
		}
		p, err := NewProperty("STATUS", NewTextValue(status.String()))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}

	if msStatus, ok := event.MsBusyStatus(); ok {
		if !msStatus.IsValid() {
			return nil, fmt.Errorf("%w: unknown Microsoft busy status %q", ErrInvalidArgument, msStatus)
		}
		pBusy, err := NewProperty("X-MICROSOFT-CDO-BUSYSTATUS", NewTextValue(msStatus.String()))
		if err != nil {
			return nil, err
		}
		pIntended, err := NewProperty("X-MICROSOFT-CDO-INTENDEDSTATUS", NewTextValue(msStatus.String()))
		if err != nil {
			return nil, err
		}
		props = append(props, pBusy, pIntended)
	}

	for _, att := range event.attachments {
		attProps, err := f.attachmentProperties(att)
		if err != nil {
			return nil, err
		}
		props = append(props, attProps...)
	}

	return props, nil
}

func (f *EventFactory) occurrenceProperties(occ Occurrence) ([]Property, error) {
	switch o := occ.(type) {
	case SingleDay:
		valParam, err := NewParameter("VALUE", NewTextValue("DATE"))
		if err != nil {
			return nil, err
		}
		p, err := NewProperty("DTSTART", NewDateValue(o.Date()), valParam)
		if err != nil {
			return nil, err
		}
		return []Property{p}, nil

	case MultiDay:
		valParam, err := NewParameter("VALUE", NewTextValue("DATE"))
		if err != nil {
			return nil, err
		}
		startProp, err := NewProperty("DTSTART", NewDateValue(o.FirstDay()), valParam)
		if err != nil {
			return nil, err
		}
		endDate, err := o.LastDay().Add(Duration{Days: 1})
		if err != nil {
			return nil, err
		}
		endProp, err := NewProperty("DTEND", NewDateValue(endDate), valParam)
		if err != nil {
			return nil, err
		}
		return []Property{startProp, endProp}, nil

	case TimeSpan:
		startProp, err := f.dateTimeFactory.CreatePropertyFromDateTime("DTSTART", o.Begin())
		if err != nil {
			return nil, err
		}
		endProp, err := f.dateTimeFactory.CreatePropertyFromDateTime("DTEND", o.End())
		if err != nil {
			return nil, err
		}
		return []Property{startProp, endProp}, nil

	default:
		return nil, fmt.Errorf("%w: unsupported occurrence type %T", ErrInvalidArgument, occ)
	}
}

func (*EventFactory) locationProperties(loc Location) ([]Property, error) {
	locProp, err := NewProperty("LOCATION", NewTextValue(loc.String()))
	if err != nil {
		return nil, err
	}
	props := []Property{locProp}
	if geo, ok := loc.GeographicPosition(); ok {
		geoProp, err := NewProperty("GEO", NewGeoValue(geo))
		if err != nil {
			return nil, err
		}
		pVal, err := NewParameter("VALUE", NewTextValue("URI"))
		if err != nil {
			return nil, err
		}
		pAddr, err := NewParameter("X-ADDRESS", NewTextValue(loc.String()))
		if err != nil {
			return nil, err
		}
		pRad, err := NewParameter("X-APPLE-RADIUS", NewIntegerValue(49))
		if err != nil {
			return nil, err
		}
		pTitle, err := NewParameter("X-TITLE", NewTextValue(loc.Title()))
		if err != nil {
			return nil, err
		}
		appleProp, err := NewProperty(
			"X-APPLE-STRUCTURED-LOCATION",
			NewAppleLocationGeoValue(geo),
			pVal, pAddr, pRad, pTitle,
		)
		if err != nil {
			return nil, err
		}
		props = append(props, geoProp, appleProp)
	}
	return props, nil
}

func (*EventFactory) organizerProperty(org Organizer) (Property, error) {
	var params []Parameter
	if cn, ok := org.DisplayName(); ok {
		p, err := NewParameter("CN", NewTextValue(cn))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}
	if dir, ok := org.DirectoryEntry(); ok {
		p, err := NewParameter("DIR", NewQuotedURIValue(dir))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}
	if sentBy, ok := org.SentBy(); ok {
		p, err := NewParameter("SENT-BY", NewQuotedURIValue(sentBy.ToURI()))
		if err != nil {
			return Property{}, err
		}
		params = append(params, p)
	}
	return NewProperty("ORGANIZER", NewURIValue(org.EmailAddress().ToURI()), params...)
}

func (*EventFactory) attachmentProperties(att Attachment) ([]Property, error) {
	var params []Parameter
	if mt, ok := att.MimeType(); ok {
		p, err := NewParameter("FMTTYPE", NewTextValue(mt))
		if err != nil {
			return nil, err
		}
		params = append(params, p)
	}
	var props []Property
	if u, ok := att.URI(); ok {
		p, err := NewProperty("ATTACH", NewURIValue(u), params...)
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}
	if bin, ok := att.BinaryContent(); ok {
		pEnc, err := NewParameter("ENCODING", NewTextValue("BASE64"))
		if err != nil {
			return nil, err
		}
		pVal, err := NewParameter("VALUE", NewTextValue("BINARY"))
		if err != nil {
			return nil, err
		}
		binParams := append(params, pEnc, pVal)
		p, err := NewProperty("ATTACH", NewBinaryValue(bin), binParams...)
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}
	return props, nil
}

// TimeZoneFactory converts [TimeZone] domain entities into VTIMEZONE components
// (Eluceo\iCal\Presentation\Factory\TimeZoneFactory).
type TimeZoneFactory struct{}

// NewTimeZoneFactory creates a [TimeZoneFactory].
func NewTimeZoneFactory() *TimeZoneFactory {
	return &TimeZoneFactory{}
}

// CreateComponents yields a VTIMEZONE [Component] for each timezone in
// timeZones (TimeZoneFactory::createComponents).
func (f *TimeZoneFactory) CreateComponents(timeZones []*TimeZone) iter.Seq2[*Component, error] {
	return func(yield func(*Component, error) bool) {
		for _, tz := range timeZones {
			comp, err := f.CreateComponent(tz)
			if !yield(comp, err) {
				return
			}
			if err != nil {
				return
			}
		}
	}
}

// CreateComponent converts tz into a VTIMEZONE [Component]
// (TimeZoneFactory::createComponent).
func (f *TimeZoneFactory) CreateComponent(tz *TimeZone) (*Component, error) {
	if tz == nil {
		return nil, fmt.Errorf("%w: nil timezone", ErrInvalidArgument)
	}
	tzidProp, err := NewProperty("TZID", NewTextValue(tz.TimeZoneID()))
	if err != nil {
		return nil, err
	}
	subs := make([]*Component, 0, len(tz.transitions))
	for _, tr := range tz.transitions {
		sub, err := f.transitionSubComponent(tr)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return NewComponent("VTIMEZONE", []Property{tzidProp}, subs)
}

func (*TimeZoneFactory) transitionSubComponent(tr TimeZoneTransition) (*Component, error) {
	name := "STANDARD"
	if tr.Type() == TimeZoneTransitionTypeDaylight {
		name = "DAYLIGHT"
	}
	dtStart, err := NewProperty("DTSTART", NewDateTimeValue(NewDateTime(tr.FromDateTime(), false)))
	if err != nil {
		return nil, err
	}
	tzName, err := NewProperty("TZNAME", NewTextValue(tr.TimeZoneName()))
	if err != nil {
		return nil, err
	}
	offTo, err := NewProperty("TZOFFSETTO", UTCOffsetFromSeconds(tr.OffsetTo()))
	if err != nil {
		return nil, err
	}
	offFrom, err := NewProperty("TZOFFSETFROM", UTCOffsetFromSeconds(tr.OffsetFrom()))
	if err != nil {
		return nil, err
	}
	return NewComponent(name, []Property{dtStart, tzName, offTo, offFrom}, nil)
}

// CalendarFactoryOption customizes a [CalendarFactory].
type CalendarFactoryOption func(*CalendarFactory)

// WithEventFactory overrides the [EventFactory] used by [CalendarFactory].
func WithEventFactory(f *EventFactory) CalendarFactoryOption {
	return func(cf *CalendarFactory) {
		if f != nil {
			cf.eventFactory = f
		}
	}
}

// WithTimeZoneFactory overrides the [TimeZoneFactory] used by [CalendarFactory].
func WithTimeZoneFactory(f *TimeZoneFactory) CalendarFactoryOption {
	return func(cf *CalendarFactory) {
		if f != nil {
			cf.timeZoneFactory = f
		}
	}
}

// WithCalendarCustomizer installs a hook called after the VCALENDAR component
// is constructed so applications can attach calendar-level properties such as
// METHOD.
func WithCalendarCustomizer(fn func(cal *Calendar, component *Component) (*Component, error)) CalendarFactoryOption {
	return func(cf *CalendarFactory) {
		cf.customizer = fn
	}
}

// CalendarFactory converts a [Calendar] domain entity into a VCALENDAR
// presentation [Component] (Eluceo\iCal\Presentation\Factory\CalendarFactory).
type CalendarFactory struct {
	eventFactory    *EventFactory
	timeZoneFactory *TimeZoneFactory
	customizer      func(cal *Calendar, component *Component) (*Component, error)
}

// NewCalendarFactory creates a [CalendarFactory] (CalendarFactory::__construct).
func NewCalendarFactory(opts ...CalendarFactoryOption) *CalendarFactory {
	cf := &CalendarFactory{
		eventFactory:    NewEventFactory(),
		timeZoneFactory: NewTimeZoneFactory(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cf)
		}
	}
	return cf
}

// CreateCalendar converts cal into a VCALENDAR [Component]
// (CalendarFactory::createCalendar). Events are yielded first followed by
// VTIMEZONE components, matching eluceo/ical.
func (f *CalendarFactory) CreateCalendar(cal *Calendar) (*Component, error) {
	if cal == nil {
		return nil, fmt.Errorf("%w: nil calendar", ErrInvalidArgument)
	}
	props, err := f.properties(cal)
	if err != nil {
		return nil, err
	}
	subSeq := func(yield func(*Component, error) bool) {
		for comp, err := range f.eventFactory.CreateComponents(cal.Events()) {
			if !yield(comp, err) {
				return
			}
			if err != nil {
				return
			}
		}
		for comp, err := range f.timeZoneFactory.CreateComponents(cal.TimeZones()) {
			if !yield(comp, err) {
				return
			}
			if err != nil {
				return
			}
		}
	}
	comp, err := newStreamingComponent("VCALENDAR", props, subSeq)
	if err != nil {
		return nil, err
	}
	if f.customizer != nil {
		comp, err = f.customizer(cal, comp)
		if err != nil {
			return nil, err
		}
	}
	return comp, nil
}

func (*CalendarFactory) properties(cal *Calendar) ([]Property, error) {
	prodID, err := NewProperty("PRODID", NewTextValue(cal.ProductIdentifier()))
	if err != nil {
		return nil, err
	}
	version, err := NewProperty("VERSION", NewTextValue("2.0"))
	if err != nil {
		return nil, err
	}
	calscale, err := NewProperty("CALSCALE", NewTextValue("GREGORIAN"))
	if err != nil {
		return nil, err
	}
	props := []Property{prodID, version, calscale}

	if name, ok := cal.CalName(); ok {
		p, err := NewProperty("X-WR-CALNAME", NewTextValue(name))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}
	if desc, ok := cal.CalDescription(); ok {
		p, err := NewProperty("X-WR-CALDESC", NewTextValue(desc))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}
	if ttl, ok := cal.PublishedTTL(); ok {
		p, err := NewProperty("X-PUBLISHED-TTL", NewDurationValue(ttl))
		if err != nil {
			return nil, err
		}
		props = append(props, p)
	}
	return props, nil
}
