// Ported from eluceo/ical 2.18.0 (MIT).

package ical

import (
	"fmt"
	"iter"
	"slices"
	"time"
)

// Events represents a collection of [*Event] values attached to a [Calendar]
// (Eluceo\iCal\Domain\Collection\Events).
type Events interface {
	// All returns an iterator over all events in the collection
	// (Events::getIterator).
	All() iter.Seq[*Event]
	// AddEvent appends an event to the collection, returning
	// [ErrEventsGeneratorImmutable] for generator-backed collections
	// (Events::addEvent).
	AddEvent(event *Event) error
}

// EventsSlice stores events in a slice
// (Eluceo\iCal\Domain\Collection\EventsArray).
type EventsSlice struct {
	events []*Event
}

// NewEventsSlice creates an [EventsSlice] initialized with events
// (EventsArray::__construct).
func NewEventsSlice(events ...*Event) *EventsSlice {
	return &EventsSlice{events: slices.Clone(events)}
}

// All returns an iterator over the stored events (EventsArray::getIterator).
func (e *EventsSlice) All() iter.Seq[*Event] {
	return func(yield func(*Event) bool) {
		for _, ev := range e.events {
			if !yield(ev) {
				return
			}
		}
	}
}

// AddEvent appends event to the slice (EventsArray::addEvent).
func (e *EventsSlice) AddEvent(event *Event) error {
	if event == nil {
		return fmt.Errorf("%w: nil event", ErrInvalidArgument)
	}
	e.events = append(e.events, event)
	return nil
}

// Slice returns a shallow copy of the stored events.
func (e *EventsSlice) Slice() []*Event {
	return slices.Clone(e.events)
}

// EventsGenerator streams events lazily from an iterator without holding them
// all in memory (Eluceo\iCal\Domain\Collection\EventsGenerator).
type EventsGenerator struct {
	seq iter.Seq[*Event]
}

// NewEventsGenerator creates an [EventsGenerator] backed by seq
// (EventsGenerator::__construct).
func NewEventsGenerator(seq iter.Seq[*Event]) *EventsGenerator {
	return &EventsGenerator{seq: seq}
}

// All returns the underlying event iterator (EventsGenerator::getIterator).
func (g *EventsGenerator) All() iter.Seq[*Event] {
	if g.seq == nil {
		return func(func(*Event) bool) {}
	}
	return g.seq
}

// AddEvent always returns [ErrEventsGeneratorImmutable]
// (EventsGenerator::addEvent).
func (*EventsGenerator) AddEvent(*Event) error {
	return ErrEventsGeneratorImmutable
}

// Calendar represents an RFC 5545 VCALENDAR domain entity
// (Eluceo\iCal\Domain\Entity\Calendar).
type Calendar struct {
	productIdentifier string
	calName           *string
	calDescription    *string
	publishedTTL      *Duration
	events            Events
	timeZones         []*TimeZone
}

// NewCalendar creates a [Calendar] initialized with optional events
// (Calendar::__construct with array).
func NewCalendar(events ...*Event) *Calendar {
	return &Calendar{
		productIdentifier: DefaultProductIdentifier,
		events:            NewEventsSlice(events...),
	}
}

// NewCalendarWithEvents creates a [Calendar] backed by an [Events] collection
// such as [EventsSlice] or [EventsGenerator] (Calendar::__construct).
func NewCalendarWithEvents(events Events) *Calendar {
	if events == nil {
		events = NewEventsSlice()
	}
	return &Calendar{
		productIdentifier: DefaultProductIdentifier,
		events:            events,
	}
}

// ProductIdentifier returns the PRODID string
// (Calendar::getProductIdentifier).
func (c *Calendar) ProductIdentifier() string {
	return c.productIdentifier
}

// SetProductIdentifier sets the PRODID string
// (Calendar::setProductIdentifier).
func (c *Calendar) SetProductIdentifier(prodID string) *Calendar {
	c.productIdentifier = prodID
	return c
}

// HasCalName reports whether X-WR-CALNAME is set (Calendar::hasCalName).
func (c *Calendar) HasCalName() bool {
	return c.calName != nil
}

// CalName returns X-WR-CALNAME and whether it is set (Calendar::getCalName).
func (c *Calendar) CalName() (string, bool) {
	if c.calName == nil {
		return "", false
	}
	return *c.calName, true
}

// SetCalName sets X-WR-CALNAME (Calendar::setCalName).
func (c *Calendar) SetCalName(name string) *Calendar {
	v := name
	c.calName = &v
	return c
}

// HasCalDescription reports whether X-WR-CALDESC is set
// (Calendar::hasCalDescription).
func (c *Calendar) HasCalDescription() bool {
	return c.calDescription != nil
}

// CalDescription returns X-WR-CALDESC and whether it is set
// (Calendar::getCalDescription).
func (c *Calendar) CalDescription() (string, bool) {
	if c.calDescription == nil {
		return "", false
	}
	return *c.calDescription, true
}

// SetCalDescription sets X-WR-CALDESC (Calendar::setCalDescription).
func (c *Calendar) SetCalDescription(desc string) *Calendar {
	v := desc
	c.calDescription = &v
	return c
}

// PublishedTTL returns X-PUBLISHED-TTL and whether it is set
// (Calendar::getPublishedTTL).
func (c *Calendar) PublishedTTL() (Duration, bool) {
	if c.publishedTTL == nil {
		return Duration{}, false
	}
	return *c.publishedTTL, true
}

// SetPublishedTTL sets or clears X-PUBLISHED-TTL (Calendar::setPublishedTTL).
func (c *Calendar) SetPublishedTTL(ttl *Duration) *Calendar {
	if ttl == nil {
		c.publishedTTL = nil
	} else {
		v := *ttl
		c.publishedTTL = &v
	}
	return c
}

// Events returns the calendar's [Events] collection (Calendar::getEvents).
func (c *Calendar) Events() Events {
	if c.events == nil {
		c.events = NewEventsSlice()
	}
	return c.events
}

// AddEvent appends event to the calendar's collection. If the calendar is
// backed by an [EventsGenerator], use [Calendar.TryAddEvent] to receive
// [ErrEventsGeneratorImmutable]; AddEvent ignores errors for fluent chaining
// on slice-backed calendars and panics only if called on a nil receiver.
// For explicit error handling, prefer [Calendar.TryAddEvent].
func (c *Calendar) AddEvent(event *Event) *Calendar {
	if c.events == nil {
		c.events = NewEventsSlice()
	}
	_ = c.events.AddEvent(event)
	return c
}

// TryAddEvent appends event to the calendar's collection and returns any error
// such as [ErrEventsGeneratorImmutable] (Calendar::addEvent).
func (c *Calendar) TryAddEvent(event *Event) error {
	if c.events == nil {
		c.events = NewEventsSlice()
	}
	return c.events.AddEvent(event)
}

// TimeZones returns a shallow copy of the calendar's [TimeZone] entities
// (Calendar::getTimeZones).
func (c *Calendar) TimeZones() []*TimeZone {
	return slices.Clone(c.timeZones)
}

// AddTimeZone appends tz to the calendar (Calendar::addTimeZone).
func (c *Calendar) AddTimeZone(tz *TimeZone) *Calendar {
	if tz != nil {
		c.timeZones = append(c.timeZones, tz)
	}
	return c
}

// EventOption configures deterministic hooks or explicit identity on
// [NewEvent].
type EventOption func(*eventConfig)

type eventConfig struct {
	uid    *UniqueIdentifier
	clock  func() time.Time
	uidGen func() UniqueIdentifier
}

// WithUID sets an explicit [UniqueIdentifier] on [NewEvent]
// (Event::__construct($uniqueIdentifier)).
func WithUID(uid UniqueIdentifier) EventOption {
	return func(cfg *eventConfig) {
		v := uid
		cfg.uid = &v
	}
}

// WithClock overrides the clock used to initialize DTSTAMP on [NewEvent].
// Intended for deterministic tests without mutating global state.
func WithClock(clock func() time.Time) EventOption {
	return func(cfg *eventConfig) {
		cfg.clock = clock
	}
}

// WithUIDGenerator overrides the random UID generator used when [WithUID] is
// not supplied. Intended for deterministic tests without mutating global state.
func WithUIDGenerator(gen func() UniqueIdentifier) EventOption {
	return func(cfg *eventConfig) {
		cfg.uidGen = gen
	}
}

// Event represents an RFC 5545 VEVENT domain entity
// (Eluceo\iCal\Domain\Entity\Event).
type Event struct {
	uniqueIdentifier UniqueIdentifier
	touchedAt        Timestamp
	clock            func() time.Time
	summary          *string
	description      *string
	htmlDescription  *string
	url              *URI
	occurrence       Occurrence
	location         *Location
	organizer        *Organizer
	lastModified     *Timestamp
	status           *EventStatus
	msBusyStatus     *MsBusyStatus
	attendees        []*Attendee
	alarms           []*Alarm
	attachments      []Attachment
	categories       []Category
}

// NewEvent creates an [Event] with a cryptographically random UID and current
// UTC DTSTAMP (Event::__construct). Pass [WithUID], [WithClock], or
// [WithUIDGenerator] to control UID and DTSTAMP deterministically.
func NewEvent(opts ...EventOption) *Event {
	var cfg eventConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	var uid UniqueIdentifier
	switch {
	case cfg.uid != nil:
		uid = *cfg.uid
	case cfg.uidGen != nil:
		uid = cfg.uidGen()
	default:
		uid = NewRandomUniqueIdentifier()
	}
	var now Timestamp
	if cfg.clock != nil {
		now = NewTimestamp(cfg.clock())
	} else {
		now = NewTimestampNow()
	}
	return &Event{
		uniqueIdentifier: uid,
		touchedAt:        now,
		clock:            cfg.clock,
	}
}

// UniqueIdentifier returns the event's UID (Event::getUniqueIdentifier).
func (e *Event) UniqueIdentifier() UniqueIdentifier {
	return e.uniqueIdentifier
}

// TouchedAt returns the event's DTSTAMP (Event::getTouchedAt).
func (e *Event) TouchedAt() Timestamp {
	return e.touchedAt
}

// Touch updates the event's DTSTAMP to ts if provided, or to the event's clock
// / current UTC time otherwise (Event::touch).
func (e *Event) Touch(ts ...Timestamp) *Event {
	if len(ts) > 0 {
		e.touchedAt = ts[0]
		return e
	}
	if e.clock != nil {
		e.touchedAt = NewTimestamp(e.clock())
		return e
	}
	e.touchedAt = NewTimestampNow()
	return e
}

// HasSummary reports whether SUMMARY is set (Event::hasSummary).
func (e *Event) HasSummary() bool { return e.summary != nil }

// Summary returns SUMMARY and whether it is set (Event::getSummary).
func (e *Event) Summary() (string, bool) {
	if e.summary == nil {
		return "", false
	}
	return *e.summary, true
}

// SetSummary sets SUMMARY (Event::setSummary).
func (e *Event) SetSummary(summary string) *Event {
	v := summary
	e.summary = &v
	return e
}

// UnsetSummary clears SUMMARY (Event::unsetSummary).
func (e *Event) UnsetSummary() *Event {
	e.summary = nil
	return e
}

// HasDescription reports whether DESCRIPTION is set (Event::hasDescription).
func (e *Event) HasDescription() bool { return e.description != nil }

// Description returns DESCRIPTION and whether it is set (Event::getDescription).
func (e *Event) Description() (string, bool) {
	if e.description == nil {
		return "", false
	}
	return *e.description, true
}

// SetDescription sets DESCRIPTION (Event::setDescription).
func (e *Event) SetDescription(description string) *Event {
	v := description
	e.description = &v
	return e
}

// UnsetDescription clears DESCRIPTION (Event::unsetDescription).
func (e *Event) UnsetDescription() *Event {
	e.description = nil
	return e
}

// HasHTMLDescription reports whether X-ALT-DESC HTML description is set
// (Event::hasHtmlDescription).
func (e *Event) HasHTMLDescription() bool { return e.htmlDescription != nil }

// HTMLDescription returns the HTML description and whether it is set
// (Event::getHtmlDescription).
func (e *Event) HTMLDescription() (string, bool) {
	if e.htmlDescription == nil {
		return "", false
	}
	return *e.htmlDescription, true
}

// SetHTMLDescription sets the HTML description rendered as
// X-ALT-DESC;FMTTYPE=text/html (Event::setHtmlDescription).
func (e *Event) SetHTMLDescription(htmlDescription string) *Event {
	v := htmlDescription
	e.htmlDescription = &v
	return e
}

// UnsetHTMLDescription clears the HTML description
// (Event::unsetHtmlDescription).
func (e *Event) UnsetHTMLDescription() *Event {
	e.htmlDescription = nil
	return e
}

// HasURL reports whether URL is set (Event::hasUrl).
func (e *Event) HasURL() bool { return e.url != nil }

// URL returns the event URL and whether it is set (Event::getUrl).
func (e *Event) URL() (URI, bool) {
	if e.url == nil {
		return URI{}, false
	}
	return *e.url, true
}

// SetURL sets URL (Event::setUrl).
func (e *Event) SetURL(u URI) *Event {
	v := u
	e.url = &v
	return e
}

// UnsetURL clears URL (Event::unsetUrl).
func (e *Event) UnsetURL() *Event {
	e.url = nil
	return e
}

// HasOccurrence reports whether an [Occurrence] is set (Event::hasOccurrence).
func (e *Event) HasOccurrence() bool { return e.occurrence != nil }

// Occurrence returns the [Occurrence] and whether it is set
// (Event::getOccurrence).
func (e *Event) Occurrence() (Occurrence, bool) {
	if e.occurrence == nil {
		return nil, false
	}
	return e.occurrence, true
}

// SetOccurrence sets the event's [Occurrence] (Event::setOccurrence).
func (e *Event) SetOccurrence(o Occurrence) *Event {
	e.occurrence = o
	return e
}

// HasLocation reports whether a [Location] is set (Event::hasLocation).
func (e *Event) HasLocation() bool { return e.location != nil }

// Location returns the [Location] and whether it is set (Event::getLocation).
func (e *Event) Location() (Location, bool) {
	if e.location == nil {
		return Location{}, false
	}
	return *e.location, true
}

// SetLocation sets or clears the event's [Location] (Event::setLocation).
func (e *Event) SetLocation(loc *Location) *Event {
	if loc == nil {
		e.location = nil
	} else {
		v := *loc
		e.location = &v
	}
	return e
}

// HasOrganizer reports whether an [Organizer] is set (Event::hasOrganizer).
func (e *Event) HasOrganizer() bool { return e.organizer != nil }

// Organizer returns the [Organizer] and whether it is set (Event::getOrganizer).
func (e *Event) Organizer() (Organizer, bool) {
	if e.organizer == nil {
		return Organizer{}, false
	}
	return *e.organizer, true
}

// SetOrganizer sets or clears the event's [Organizer] (Event::setOrganizer).
func (e *Event) SetOrganizer(org *Organizer) *Event {
	if org == nil {
		e.organizer = nil
	} else {
		v := *org
		e.organizer = &v
	}
	return e
}

// Alarms returns a shallow copy of attached alarms (Event::getAlarms).
func (e *Event) Alarms() []*Alarm {
	return slices.Clone(e.alarms)
}

// AddAlarm appends alarm to the event (Event::addAlarm).
func (e *Event) AddAlarm(alarm *Alarm) *Event {
	if alarm != nil {
		e.alarms = append(e.alarms, alarm)
	}
	return e
}

// Attachments returns a shallow copy of attached [Attachment] values
// (Event::getAttachments).
func (e *Event) Attachments() []Attachment {
	return slices.Clone(e.attachments)
}

// AddAttachment appends attachment to the event (Event::addAttachment).
func (e *Event) AddAttachment(attachment Attachment) *Event {
	e.attachments = append(e.attachments, attachment)
	return e
}

// HasLastModified reports whether LAST-MODIFIED is set (Event::hasLastModified).
func (e *Event) HasLastModified() bool { return e.lastModified != nil }

// LastModified returns LAST-MODIFIED and whether it is set
// (Event::getLastModified).
func (e *Event) LastModified() (Timestamp, bool) {
	if e.lastModified == nil {
		return Timestamp{}, false
	}
	return *e.lastModified, true
}

// SetLastModified sets or clears LAST-MODIFIED (Event::setLastModified).
func (e *Event) SetLastModified(ts *Timestamp) *Event {
	if ts == nil {
		e.lastModified = nil
	} else {
		v := *ts
		e.lastModified = &v
	}
	return e
}

// HasAttendee reports whether at least one attendee is attached
// (Event::hasAttendee).
func (e *Event) HasAttendee() bool { return len(e.attendees) > 0 }

// AddAttendee appends attendee to the event (Event::addAttendee).
func (e *Event) AddAttendee(attendee *Attendee) *Event {
	if attendee != nil {
		e.attendees = append(e.attendees, attendee)
	}
	return e
}

// SetAttendees replaces the event's attendee list (Event::setAttendees).
func (e *Event) SetAttendees(attendees []*Attendee) *Event {
	e.attendees = slices.Clone(attendees)
	return e
}

// Attendees returns a shallow copy of the event's attendees
// (Event::getAttendees).
func (e *Event) Attendees() []*Attendee {
	return slices.Clone(e.attendees)
}

// HasCategories reports whether at least one category is attached
// (Event::hasCategories).
func (e *Event) HasCategories() bool { return len(e.categories) > 0 }

// AddCategory appends category to the event (Event::addCategory).
func (e *Event) AddCategory(category Category) *Event {
	e.categories = append(e.categories, category)
	return e
}

// SetCategories replaces the event's category list (Event::setCategories).
func (e *Event) SetCategories(categories []Category) *Event {
	e.categories = slices.Clone(categories)
	return e
}

// Categories returns a shallow copy of the event's categories
// (Event::getCategories).
func (e *Event) Categories() []Category {
	return slices.Clone(e.categories)
}

// HasStatus reports whether STATUS is set (Event::hasStatus).
func (e *Event) HasStatus() bool { return e.status != nil }

// Status returns STATUS and whether it is set (Event::getStatus).
func (e *Event) Status() (EventStatus, bool) {
	if e.status == nil {
		return "", false
	}
	return *e.status, true
}

// SetStatus sets STATUS (Event::setStatus).
func (e *Event) SetStatus(status EventStatus) *Event {
	v := status
	e.status = &v
	return e
}

// UnsetStatus clears STATUS (Event::unsetStatus).
func (e *Event) UnsetStatus() *Event {
	e.status = nil
	return e
}

// HasMsBusyStatus reports whether Microsoft CDO busy status is set
// (Event::hasMsBusyStatus).
func (e *Event) HasMsBusyStatus() bool { return e.msBusyStatus != nil }

// MsBusyStatus returns the Microsoft CDO busy status and whether it is set
// (Event::getMsBusyStatus).
func (e *Event) MsBusyStatus() (MsBusyStatus, bool) {
	if e.msBusyStatus == nil {
		return "", false
	}
	return *e.msBusyStatus, true
}

// SetMsBusyStatus sets the Microsoft CDO busy and intended status
// (Event::setMsBusyStatus).
func (e *Event) SetMsBusyStatus(status MsBusyStatus) *Event {
	v := status
	e.msBusyStatus = &v
	return e
}

// UnsetMsBusyStatus clears the Microsoft CDO busy status
// (Event::unsetMsBusyStatus).
func (e *Event) UnsetMsBusyStatus() *Event {
	e.msBusyStatus = nil
	return e
}

// Attendee represents an RFC 5545 ATTENDEE entity
// (Eluceo\iCal\Domain\Entity\Attendee).
type Attendee struct {
	email               EmailAddress
	calendarUserType    *CalendarUserType
	role                *RoleType
	participationStatus *ParticipationStatus
	rsvp                *bool
	displayName         *string
	directoryEntry      *URI
	language            *string
	members             []Member
	delegatedTo         []EmailAddress
	delegatedFrom       []EmailAddress
	sentBy              []EmailAddress
}

// NewAttendee creates an [Attendee] for email (Attendee::__construct).
func NewAttendee(email EmailAddress) *Attendee {
	return &Attendee{email: email}
}

// EmailAddress returns the attendee's e-mail address
// (Attendee::getEmailAddress).
func (a *Attendee) EmailAddress() EmailAddress { return a.email }

// SetCalendarUserType sets CUTYPE (Attendee::setCalendarUserType).
func (a *Attendee) SetCalendarUserType(t CalendarUserType) *Attendee {
	v := t
	a.calendarUserType = &v
	return a
}

// HasCalendarUserType reports whether CUTYPE is set
// (Attendee::hasCalendarUserType).
func (a *Attendee) HasCalendarUserType() bool { return a.calendarUserType != nil }

// CalendarUserType returns CUTYPE and whether it is set
// (Attendee::getCalendarUserType).
func (a *Attendee) CalendarUserType() (CalendarUserType, bool) {
	if a.calendarUserType == nil {
		return "", false
	}
	return *a.calendarUserType, true
}

// HasMembers reports whether MEMBER addresses are present
// (Attendee::hasMembers).
func (a *Attendee) HasMembers() bool { return len(a.members) > 0 }

// AddMember appends a group [Member] (Attendee::addMember).
func (a *Attendee) AddMember(m Member) *Attendee {
	a.members = append(a.members, m)
	return a
}

// Members returns a shallow copy of the attendee's group members
// (Attendee::getMembers).
func (a *Attendee) Members() []Member { return slices.Clone(a.members) }

// SetRole sets ROLE (Attendee::setRole).
func (a *Attendee) SetRole(r RoleType) *Attendee {
	v := r
	a.role = &v
	return a
}

// HasRole reports whether ROLE is set (Attendee::hasRole).
func (a *Attendee) HasRole() bool { return a.role != nil }

// Role returns ROLE and whether it is set (Attendee::getRole).
func (a *Attendee) Role() (RoleType, bool) {
	if a.role == nil {
		return "", false
	}
	return *a.role, true
}

// SetParticipationStatus sets PARTSTAT (Attendee::setParticipationStatus).
func (a *Attendee) SetParticipationStatus(s ParticipationStatus) *Attendee {
	v := s
	a.participationStatus = &v
	return a
}

// HasParticipationStatus reports whether PARTSTAT is set
// (Attendee::hasParticipationStatus).
func (a *Attendee) HasParticipationStatus() bool { return a.participationStatus != nil }

// ParticipationStatus returns PARTSTAT and whether it is set
// (Attendee::getParticipationStatus).
func (a *Attendee) ParticipationStatus() (ParticipationStatus, bool) {
	if a.participationStatus == nil {
		return "", false
	}
	return *a.participationStatus, true
}

// SetResponseNeededFromAttendee sets whether RSVP=TRUE is emitted on the
// attendee (Attendee::setResponseNeededFromAttendee). Unlike eluceo/ical
// 2.18.0, setting needed to false omits the RSVP parameter (matching the RFC
// 5545 default of FALSE).
func (a *Attendee) SetResponseNeededFromAttendee(needed bool) *Attendee {
	v := needed
	a.rsvp = &v
	return a
}

// IsRSVPEnabled reports whether RSVP is enabled (true) on the attendee
// (Attendee::isRSVPenabled).
func (a *Attendee) IsRSVPEnabled() bool { return a.rsvp != nil && *a.rsvp }

// SetDisplayName sets CN (Attendee::setDisplayName).
func (a *Attendee) SetDisplayName(name string) *Attendee {
	v := name
	a.displayName = &v
	return a
}

// HasDisplayName reports whether CN is set (Attendee::hasDisplayName).
func (a *Attendee) HasDisplayName() bool { return a.displayName != nil }

// DisplayName returns CN and whether it is set (Attendee::getDisplayName).
func (a *Attendee) DisplayName() (string, bool) {
	if a.displayName == nil {
		return "", false
	}
	return *a.displayName, true
}

// AddDelegatedTo appends a DELEGATED-TO address (Attendee::addDelegatedTo).
func (a *Attendee) AddDelegatedTo(email EmailAddress) *Attendee {
	a.delegatedTo = append(a.delegatedTo, email)
	return a
}

// HasDelegatedTo reports whether DELEGATED-TO addresses are present
// (Attendee::hasDelegatedTo).
func (a *Attendee) HasDelegatedTo() bool { return len(a.delegatedTo) > 0 }

// DelegatedTo returns a shallow copy of DELEGATED-TO addresses
// (Attendee::getDelegatedTo).
func (a *Attendee) DelegatedTo() []EmailAddress { return slices.Clone(a.delegatedTo) }

// AddDelegatedFrom appends a DELEGATED-FROM address
// (Attendee::addDelegatedFrom).
func (a *Attendee) AddDelegatedFrom(email EmailAddress) *Attendee {
	a.delegatedFrom = append(a.delegatedFrom, email)
	return a
}

// HasDelegatedFrom reports whether DELEGATED-FROM addresses are present
// (Attendee::hasDelegatedFrom).
func (a *Attendee) HasDelegatedFrom() bool { return len(a.delegatedFrom) > 0 }

// DelegatedFrom returns a shallow copy of DELEGATED-FROM addresses
// (Attendee::getDelegatedFrom).
func (a *Attendee) DelegatedFrom() []EmailAddress { return slices.Clone(a.delegatedFrom) }

// AddSentBy appends a SENT-BY address (Attendee::addSentBy).
func (a *Attendee) AddSentBy(email EmailAddress) *Attendee {
	a.sentBy = append(a.sentBy, email)
	return a
}

// HasSentBy reports whether SENT-BY addresses are present (Attendee::hasSentBy).
func (a *Attendee) HasSentBy() bool { return len(a.sentBy) > 0 }

// SentBy returns a shallow copy of SENT-BY addresses (Attendee::getSentBy).
func (a *Attendee) SentBy() []EmailAddress { return slices.Clone(a.sentBy) }

// HasDirectoryEntryReference reports whether DIR is set
// (Attendee::hasDirectoryEntryReference).
func (a *Attendee) HasDirectoryEntryReference() bool { return a.directoryEntry != nil }

// DirectoryEntryReference returns DIR and whether it is set
// (Attendee::getDirectoryEntryReference).
func (a *Attendee) DirectoryEntryReference() (URI, bool) {
	if a.directoryEntry == nil {
		return URI{}, false
	}
	return *a.directoryEntry, true
}

// SetDirectoryEntryReference sets DIR (Attendee::setDirectoryEntryReference).
func (a *Attendee) SetDirectoryEntryReference(u URI) *Attendee {
	v := u
	a.directoryEntry = &v
	return a
}

// HasLanguage reports whether LANGUAGE is set (Attendee::hasLanguage).
func (a *Attendee) HasLanguage() bool { return a.language != nil }

// Language returns LANGUAGE and whether it is set (Attendee::getLanguage).
func (a *Attendee) Language() (string, bool) {
	if a.language == nil {
		return "", false
	}
	return *a.language, true
}

// SetLanguage sets LANGUAGE (Attendee::setLanguage).
func (a *Attendee) SetLanguage(lang string) *Attendee {
	v := lang
	a.language = &v
	return a
}

// TimeZone represents an RFC 5545 VTIMEZONE domain entity
// (Eluceo\iCal\Domain\Entity\TimeZone).
type TimeZone struct {
	timeZoneID  string
	transitions []TimeZoneTransition
}

// NewTimeZone creates a [TimeZone] with tzid (TimeZone::__construct).
func NewTimeZone(tzid string) *TimeZone {
	return &TimeZone{timeZoneID: tzid}
}

// NewTimeZoneFromLocation builds a [TimeZone] populated with the initial state
// at begin plus every real IANA standard/daylight transition for loc in the
// half-open interval [begin, end) (TimeZone::createFromPhpDateTimeZone).
//
// Per RFC 5545 Section 3.6.5, each transition's DTSTART is expressed in the
// pre-transition local wall clock (TZOFFSETFROM). Synthetic tzdata range
// boundaries where offset, abbreviation, and DST state do not change are
// omitted.
func NewTimeZoneFromLocation(loc *time.Location, begin, end time.Time) (*TimeZone, error) {
	if loc == nil {
		return nil, fmt.Errorf("%w: nil location", ErrInvalidTimeZone)
	}
	if end.Before(begin) {
		return nil, fmt.Errorf("%w: end time precedes begin time", ErrInvalidTimeZone)
	}

	tz := NewTimeZone(loc.String())
	var lastAbbr string
	var lastOffset int
	var lastDST bool
	hasLast := false

	appendTransition := func(instant time.Time, force bool) {
		localAfter := instant.In(loc)
		abbr, offsetTo := localAfter.Zone()
		isDST := localAfter.IsDST()
		if !force && hasLast && abbr == lastAbbr && offsetTo == lastOffset && isDST == lastDST {
			return
		}
		_, offsetFrom := instant.Add(-time.Second).In(loc).Zone()
		onsetWall := instant.In(time.FixedZone("", offsetFrom))
		typ := TimeZoneTransitionTypeStandard
		if isDST {
			typ = TimeZoneTransitionTypeDaylight
		}
		tz.AddTransition(NewTimeZoneTransition(typ, onsetWall, offsetFrom, offsetTo, abbr))
		lastAbbr = abbr
		lastOffset = offsetTo
		lastDST = isDST
		hasLast = true
	}

	cur := begin.In(loc)
	appendTransition(cur, true)

	for {
		_, next := cur.ZoneBounds()
		if next.IsZero() || !next.Before(end) {
			break
		}
		if !next.After(cur) {
			// Guard against Go stdlib leap-year POSIX ZoneBounds stalls where
			// ZoneBounds returns an end equal to cur (e.g. 2040-12-31 on go1.27.0).
			probe := cur.Add(24 * time.Hour).In(loc)
			if !probe.Before(end) {
				beforeEnd := end.Add(-time.Nanosecond).In(loc)
				if beforeEnd.After(cur) {
					start, _ := beforeEnd.ZoneBounds()
					if start.After(cur) && start.Before(end) {
						appendTransition(start, false)
					}
					appendTransition(beforeEnd, false)
				}
				break
			}
			start, _ := probe.ZoneBounds()
			if start.After(cur) && start.Before(end) {
				appendTransition(start, false)
			}
			appendTransition(probe, false)
			cur = probe
			continue
		}
		appendTransition(next, false)
		cur = next.In(loc)
	}

	return tz, nil
}

// TimeZoneID returns the TZID identifier (TimeZone::getTimeZoneId).
func (tz *TimeZone) TimeZoneID() string {
	return tz.timeZoneID
}

// AddTransition appends transition to tz (TimeZone::addTransition).
func (tz *TimeZone) AddTransition(transition TimeZoneTransition) *TimeZone {
	tz.transitions = append(tz.transitions, transition)
	return tz
}

// Transitions returns a shallow copy of tz's transitions
// (TimeZone::getTransitions).
func (tz *TimeZone) Transitions() []TimeZoneTransition {
	return slices.Clone(tz.transitions)
}

// SetTransitions replaces tz's transitions (TimeZone::setTransitions).
func (tz *TimeZone) SetTransitions(transitions []TimeZoneTransition) *TimeZone {
	tz.transitions = slices.Clone(transitions)
	return tz
}
