// Ported from eluceo/ical 2.18.0 (MIT).

package ical

// CalendarUserType identifies the type of calendar user for an attendee
// (Eluceo\iCal\Domain\Enum\CalendarUserType).
type CalendarUserType string

const (
	// CalendarUserTypeIndividual represents an individual person (CalendarUserType::INDIVIDUAL).
	CalendarUserTypeIndividual CalendarUserType = "INDIVIDUAL"
	// CalendarUserTypeGroup represents a group of individuals (CalendarUserType::GROUP).
	CalendarUserTypeGroup CalendarUserType = "GROUP"
	// CalendarUserTypeResource represents a physical resource (CalendarUserType::RESOURCE).
	CalendarUserTypeResource CalendarUserType = "RESOURCE"
	// CalendarUserTypeRoom represents a meeting room (CalendarUserType::ROOM).
	CalendarUserTypeRoom CalendarUserType = "ROOM"
	// CalendarUserTypeUnknown represents an unknown user type (CalendarUserType::UNKNOWN).
	CalendarUserTypeUnknown CalendarUserType = "UNKNOWN"
)

// String returns the RFC 5545 CUTYPE parameter token.
func (c CalendarUserType) String() string {
	return string(c)
}

// IsValid reports whether c is one of the defined CalendarUserType values.
func (c CalendarUserType) IsValid() bool {
	switch c {
	case CalendarUserTypeIndividual,
		CalendarUserTypeGroup,
		CalendarUserTypeResource,
		CalendarUserTypeRoom,
		CalendarUserTypeUnknown:
		return true
	default:
		return false
	}
}

// EventStatus defines the overall status or confirmation for a VEVENT
// (Eluceo\iCal\Domain\Enum\EventStatus).
type EventStatus string

const (
	// EventStatusCancelled indicates the event was cancelled (EventStatus::CANCELLED).
	EventStatusCancelled EventStatus = "CANCELLED"
	// EventStatusConfirmed indicates the event is definite (EventStatus::CONFIRMED).
	EventStatusConfirmed EventStatus = "CONFIRMED"
	// EventStatusTentative indicates the event is tentatively scheduled (EventStatus::TENTATIVE).
	EventStatusTentative EventStatus = "TENTATIVE"
)

// String returns the RFC 5545 STATUS property token.
func (s EventStatus) String() string {
	return string(s)
}

// IsValid reports whether s is one of the defined EventStatus values.
func (s EventStatus) IsValid() bool {
	switch s {
	case EventStatusCancelled, EventStatusConfirmed, EventStatusTentative:
		return true
	default:
		return false
	}
}

// MsBusyStatus defines the Microsoft CDO busy/intended status values for a
// VEVENT (Eluceo\iCal\Domain\Enum\MsBusyStatus).
type MsBusyStatus string

const (
	// MsBusyStatusFree indicates free time (MsBusyStatus::FREE).
	MsBusyStatusFree MsBusyStatus = "FREE"
	// MsBusyStatusTentative indicates tentative busy time (MsBusyStatus::TENTATIVE).
	MsBusyStatusTentative MsBusyStatus = "TENTATIVE"
	// MsBusyStatusBusy indicates busy time (MsBusyStatus::BUSY).
	MsBusyStatusBusy MsBusyStatus = "BUSY"
	// MsBusyStatusOOF indicates out-of-office time (MsBusyStatus::OOF).
	MsBusyStatusOOF MsBusyStatus = "OOF"
)

// String returns the Microsoft CDO status token.
func (s MsBusyStatus) String() string {
	return string(s)
}

// IsValid reports whether s is one of the defined MsBusyStatus values.
func (s MsBusyStatus) IsValid() bool {
	switch s {
	case MsBusyStatusFree, MsBusyStatusTentative, MsBusyStatusBusy, MsBusyStatusOOF:
		return true
	default:
		return false
	}
}

// ParticipationStatus defines the participation status of a calendar user
// (Eluceo\iCal\Domain\Enum\ParticipationStatus).
type ParticipationStatus string

const (
	// ParticipationStatusNeedsAction indicates the attendee has not responded (ParticipationStatus::NEEDS_ACTION).
	ParticipationStatusNeedsAction ParticipationStatus = "NEEDS-ACTION"
	// ParticipationStatusAccepted indicates the attendee accepted (ParticipationStatus::ACCEPTED).
	ParticipationStatusAccepted ParticipationStatus = "ACCEPTED"
	// ParticipationStatusDeclined indicates the attendee declined (ParticipationStatus::DECLINED).
	ParticipationStatusDeclined ParticipationStatus = "DECLINED"
	// ParticipationStatusTentative indicates tentative acceptance (ParticipationStatus::TENTATIVE).
	ParticipationStatusTentative ParticipationStatus = "TENTATIVE"
	// ParticipationStatusDelegated indicates the attendee delegated attendance (ParticipationStatus::DELEGATED).
	ParticipationStatusDelegated ParticipationStatus = "DELEGATED"
	// ParticipationStatusCompleted indicates completion (ParticipationStatus::COMPLETED).
	ParticipationStatusCompleted ParticipationStatus = "COMPLETED"
	// ParticipationStatusInProcess indicates in-process status (ParticipationStatus::IN_PROCESS).
	ParticipationStatusInProcess ParticipationStatus = "IN-PROCESS"
)

// String returns the RFC 5545 PARTSTAT parameter token.
func (s ParticipationStatus) String() string {
	return string(s)
}

// IsValid reports whether s is one of the defined ParticipationStatus values.
func (s ParticipationStatus) IsValid() bool {
	switch s {
	case ParticipationStatusNeedsAction,
		ParticipationStatusAccepted,
		ParticipationStatusDeclined,
		ParticipationStatusTentative,
		ParticipationStatusDelegated,
		ParticipationStatusCompleted,
		ParticipationStatusInProcess:
		return true
	default:
		return false
	}
}

// RoleType defines the participation role for an attendee
// (Eluceo\iCal\Domain\Enum\RoleType).
type RoleType string

const (
	// RoleTypeChair indicates the chair of the calendar entity (RoleType::CHAIR).
	RoleTypeChair RoleType = "CHAIR"
	// RoleTypeReqParticipant indicates a required participant (RoleType::REQ_PARTICIPANT).
	RoleTypeReqParticipant RoleType = "REQ-PARTICIPANT"
	// RoleTypeOptParticipant indicates an optional participant (RoleType::OPT_PARTICIPANT).
	RoleTypeOptParticipant RoleType = "OPT-PARTICIPANT"
	// RoleTypeNonParticipant indicates an informational non-participant (RoleType::NON_PARTICIPANT).
	RoleTypeNonParticipant RoleType = "NON-PARTICIPANT"
)

// String returns the RFC 5545 ROLE parameter token.
func (r RoleType) String() string {
	return string(r)
}

// IsValid reports whether r is one of the defined RoleType values.
func (r RoleType) IsValid() bool {
	switch r {
	case RoleTypeChair, RoleTypeReqParticipant, RoleTypeOptParticipant, RoleTypeNonParticipant:
		return true
	default:
		return false
	}
}

// TimeZoneTransitionType specifies whether a VTIMEZONE sub-component is
// STANDARD or DAYLIGHT (Eluceo\iCal\Domain\Enum\TimeZoneTransitionType).
type TimeZoneTransitionType string

const (
	// TimeZoneTransitionTypeDaylight represents daylight saving time (TimeZoneTransitionType::DAYLIGHT).
	TimeZoneTransitionTypeDaylight TimeZoneTransitionType = "DAYLIGHT"
	// TimeZoneTransitionTypeStandard represents standard time (TimeZoneTransitionType::STANDARD).
	TimeZoneTransitionTypeStandard TimeZoneTransitionType = "STANDARD"
)

// String returns the RFC 5545 VTIMEZONE sub-component name ("DAYLIGHT" or "STANDARD").
func (t TimeZoneTransitionType) String() string {
	return string(t)
}

// IsValid reports whether t is one of the defined TimeZoneTransitionType values.
func (t TimeZoneTransitionType) IsValid() bool {
	return t == TimeZoneTransitionTypeDaylight || t == TimeZoneTransitionTypeStandard
}
