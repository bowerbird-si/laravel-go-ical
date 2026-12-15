// Ported from eluceo/ical 2.18.0 (MIT).

package ical

import "errors"

// Sentinel errors returned by constructors, validators, and renderers in this
// package. Callers should inspect errors with [errors.Is].
var (
	// ErrInvalidArgument indicates a nil or malformed argument was passed to a
	// constructor or builder.
	ErrInvalidArgument = errors.New("ical: invalid argument")

	// ErrInvalidEmail indicates an e-mail address failed validation
	// (Eluceo\iCal\Domain\ValueObject\EmailAddress).
	ErrInvalidEmail = errors.New("ical: invalid email address")

	// ErrInvalidURI indicates a URI failed validation or contained disallowed
	// control or delimiter characters (Eluceo\iCal\Domain\ValueObject\Uri).
	ErrInvalidURI = errors.New("ical: invalid URI")

	// ErrInvalidCoordinate indicates a latitude outside [-90, 90], a longitude
	// outside [-180, 180], or a non-finite floating-point value
	// (Eluceo\iCal\Domain\ValueObject\GeographicPosition).
	ErrInvalidCoordinate = errors.New("ical: invalid geographic coordinate")

	// ErrInvalidDuration indicates a malformed ISO 8601 / RFC 5545 duration
	// specification.
	ErrInvalidDuration = errors.New("ical: invalid duration")

	// ErrInvalidDateArithmetic indicates a time-of-day duration component was
	// added to a Date value (Eluceo\iCal\Domain\ValueObject\Date::add).
	ErrInvalidDateArithmetic = errors.New("ical: cannot add time interval to a date")

	// ErrInvalidIdentifier indicates an empty or syntactically invalid RFC 5545
	// component, property, or parameter name.
	ErrInvalidIdentifier = errors.New("ical: invalid RFC 5545 identifier")

	// ErrInvalidContentLine indicates a raw content line contains forbidden
	// control characters such as CR, LF, or NUL.
	ErrInvalidContentLine = errors.New("ical: invalid content line")

	// ErrInvalidParameterValue indicates a parameter value contains characters
	// that cannot be represented safely in an RFC 5545 parameter.
	ErrInvalidParameterValue = errors.New("ical: invalid parameter value")

	// ErrEventsGeneratorImmutable indicates an attempt to append an event to a
	// generator-backed event collection
	// (Eluceo\iCal\Domain\Collection\EventsGenerator::addEvent).
	ErrEventsGeneratorImmutable = errors.New("ical: events cannot be added to an EventsGenerator")

	// ErrInvalidTimeZone indicates a nil or invalid timezone or transition range
	// (Eluceo\iCal\Domain\Entity\TimeZone::createFromPhpDateTimeZone).
	ErrInvalidTimeZone = errors.New("ical: invalid timezone")
)
