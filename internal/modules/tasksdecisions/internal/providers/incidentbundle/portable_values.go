package incidentbundle

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
)

type portableTaskRequest struct {
	RecordID            uuid.UUID
	IncidentID          uuid.UUID
	Title               string
	Status              string
	PortableOwnerUserID *uuid.UUID
	Priority            string
	TaskKind            string
	Workstream          *string
	DueAt               *time.Time
	RequesterPartyText  *string
	RequesterPartyID    *uuid.UUID
	BlockedReason       *string
	CompletedAt         *time.Time
	ExternalTicketRef   *string
	ClosureSummary      *string
	DecisionRecordID    *uuid.UUID
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type portableDecision struct {
	RecordID            uuid.UUID
	IncidentID          uuid.UUID
	Summary             string
	Status              string
	PortableOwnerUserID uuid.UUID
	DecisionType        string
	DecidedAt           time.Time
	Rationale           string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func exactPortableMembers(row map[string]any, required []string) bool {
	if len(row) != len(required) {
		return false
	}
	for _, member := range required {
		if _, ok := row[member]; !ok {
			return false
		}
	}
	return true
}

func canonicalPortableUUID(value any) (uuid.UUID, bool) {
	text, ok := value.(string)
	if !ok {
		return uuid.Nil, false
	}
	parsed, err := uuid.Parse(text)
	return parsed, err == nil && parsed != uuid.Nil && parsed.String() == text
}

func nullableCanonicalPortableUUID(value any) (*uuid.UUID, bool) {
	if value == nil {
		return nil, true
	}
	parsed, ok := canonicalPortableUUID(value)
	if !ok {
		return nil, false
	}
	return &parsed, true
}

// rosteredOwner reports whether a well-formed owner names an actor in the
// admitted roster. A null or malformed owner is not attribution's to judge:
// the dependent-field check rejects a malformed one.
func rosteredOwner(value any, importContext sourceport.ImportContext) bool {
	actorID, ok := canonicalPortableUUID(value)
	if !ok {
		return true
	}
	_, admitted := importContext.Actors.Lookup(actorID.String())
	return admitted
}

func portableString(value any) (string, bool) {
	text, ok := value.(string)
	return text, ok
}

func nullablePortableString(value any) (*string, bool) {
	if value == nil {
		return nil, true
	}
	text, ok := portableString(value)
	if !ok {
		return nil, false
	}
	return &text, true
}

func canonicalPortableTime(value any) (time.Time, bool) {
	text, ok := value.(string)
	if !ok {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		return time.Time{}, false
	}
	_, offset := parsed.Zone()
	canonicalText := text
	if strings.HasSuffix(canonicalText, "+00:00") {
		canonicalText = strings.TrimSuffix(canonicalText, "+00:00") + "Z"
	}
	if offset != 0 || parsed.Year() < 1 || parsed.Year() > 9999 || parsed.Nanosecond()%1000 != 0 ||
		parsed.UTC().Format(time.RFC3339Nano) != canonicalText {
		return time.Time{}, false
	}
	return parsed.UTC(), true
}

func nullableCanonicalPortableTime(value any) (*time.Time, bool) {
	if value == nil {
		return nil, true
	}
	parsed, ok := canonicalPortableTime(value)
	if !ok {
		return nil, false
	}
	return &parsed, true
}
