// Ported from eluceo/ical 2.18.0 (MIT).

package ical

import "fmt"

// Version is the current package version.
const Version = "0.1.0-dev"

// DefaultProductIdentifier is the default PRODID property value used by
// [NewCalendar] (Eluceo\iCal\Domain\Entity\Calendar::$productIdentifier).
const DefaultProductIdentifier = "-//eluceo/ical//2.0/EN"

// RenderCalendar converts cal into a presentation [Component] using a default
// [CalendarFactory] and renders the folded RFC 5545 iCalendar string with CRLF
// line endings.
func RenderCalendar(cal *Calendar) (string, error) {
	if cal == nil {
		return "", fmt.Errorf("%w: nil calendar", ErrInvalidArgument)
	}
	comp, err := NewCalendarFactory().CreateCalendar(cal)
	if err != nil {
		return "", err
	}
	return comp.Render()
}

// RenderComponent renders a presentation [Component] to a folded RFC 5545
// string with CRLF line endings.
func RenderComponent(comp *Component) (string, error) {
	if comp == nil {
		return "", fmt.Errorf("%w: nil component", ErrInvalidArgument)
	}
	return comp.Render()
}
