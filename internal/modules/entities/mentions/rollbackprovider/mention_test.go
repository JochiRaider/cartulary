package rollbackprovider

import (
	"context"
	"errors"
	"maps"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/mentions/historyvalue"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

func TestParseMentionTargetRejectsMalformedIdentity(t *testing.T) {
	t.Parallel()
	mentionID := uuid.New()
	before := completeMentionHistoryValue(mentionID, uuid.New())
	after := maps.Clone(before)
	after["resolution_status"], after["row_version"] = "dismissed", int64(2)
	before["entity_mention_id"] = uuid.NewString()
	target := rollbackcontract.NonRowTarget{
		TargetKind: "entity_mention", TargetID: mentionID.String(), OperationKind: "patch",
		BeforeValue: before, AfterValue: after,
	}
	if _, err := parseMentionTarget(target); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
		t.Fatalf("parseMentionTarget error = %v", err)
	}
}

func TestParseMentionTargetAcceptsRetainedMention(t *testing.T) {
	t.Parallel()
	mentionID, sourceID := uuid.New(), uuid.New()
	before := completeMentionHistoryValue(mentionID, sourceID)
	after := maps.Clone(before)
	after["resolution_status"], after["row_version"] = "dismissed", int64(2)
	target := rollbackcontract.NonRowTarget{
		TargetKind: "entity_mention", TargetID: mentionID.String(), OperationKind: "patch",
		BeforeValue: before, AfterValue: after,
	}
	identity, err := parseMentionTarget(target)
	if err != nil || identity.sourceRecordID != sourceID {
		t.Fatalf("parseMentionTarget = %#v, %v", identity, err)
	}
	creation := rollbackcontract.NonRowTarget{
		TargetKind: "entity_mention", TargetID: mentionID.String(), OperationKind: "create", AfterValue: before,
	}
	if created, err := parseMentionTarget(creation); err != nil || !created.creation || created.sourceRecordID != sourceID || created.mentionID != mentionID {
		t.Fatalf("parseMentionTarget(create) = %#v, %v", created, err)
	}
	// Only an inverse that restores a resolved Mention leaves a live
	// resolution: it names the record of the retained before value. The
	// inverse of a creation deletes the Mention, resolved or not.
	if identity.restoredResolution != nil {
		t.Fatalf("restored resolution of an unresolved before value = %v", identity.restoredResolution)
	}
	resolvedTo := uuid.New()
	resolved := maps.Clone(before)
	resolved["resolution_status"], resolved["resolved_record_id"] = "resolved", resolvedTo.String()
	resolved["resolved_by_user_id"], resolved["resolved_at"] = uuid.NewString(), "2026-11-11T12:00:00Z"
	resolved["resolution_method"] = "explicit_resolve_route"
	unresolve := rollbackcontract.NonRowTarget{
		TargetKind: "entity_mention", TargetID: mentionID.String(), OperationKind: "patch",
		BeforeValue: resolved, AfterValue: after,
	}
	if restored, err := parseMentionTarget(unresolve); err != nil || restored.restoredResolution == nil || *restored.restoredResolution != resolvedTo {
		t.Fatalf("restored resolution of a resolved before value = %#v, %v; want %s", restored, err, resolvedTo)
	}
	creation.AfterValue = resolved
	if created, err := parseMentionTarget(creation); err != nil || created.restoredResolution != nil {
		t.Fatalf("restored resolution of a creation = %#v, %v; want none", created, err)
	}
	creation.OperationKind, creation.BeforeValue, creation.AfterValue = "rollback", before, nil
	if _, err := parseMentionTarget(creation); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
		t.Fatalf("parseMentionTarget(deleting rollback) error = %v", err)
	}
	for _, status := range []string{"unresolved", "dismissed"} {
		t.Run(status, func(t *testing.T) {
			identity.status = status
			if err := validateResolvedTargetsTx(t.Context(), nil, []mentionTarget{{target: target, identity: identity}}); err != nil {
				t.Fatalf("empty resolution metadata: %v", err)
			}
		})
	}
	for _, test := range []struct {
		name   string
		method any
		valid  bool
	}{
		{"valid method", "explicit_resolve_route", true},
		{"missing method", nil, false},
		{"empty method", "", false},
		{"blank method", " \t", false},
		{"wrong type", 42, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			value := map[string]any{
				"resolved_record_id": uuid.NewString(), "resolved_by_user_id": uuid.NewString(),
				"resolved_at": "2026-11-11T12:00:00Z",
			}
			if test.method != nil {
				value["resolution_method"] = test.method
			}
			identity.status = "resolved"
			tx := &mentionTargetProbe{}
			err := validateResolvedTargetsTx(t.Context(), tx, []mentionTarget{{
				target:   rollbackcontract.NonRowTarget{IncidentID: uuid.New(), BeforeValue: value},
				identity: identity,
			}})
			if test.valid {
				if err != nil || tx.queries != 1 {
					t.Fatalf("valid resolution: queries=%d error=%v", tx.queries, err)
				}
			} else if !errors.Is(err, rollbackcontract.ErrTargetNotReversible) || tx.queries != 0 {
				t.Fatalf("malformed resolution: queries=%d error=%v", tx.queries, err)
			}
		})
	}
}

func completeMentionHistoryValue(mentionID, sourceID uuid.UUID) map[string]any {
	return (historyvalue.Value{MentionID: mentionID, SourceRecordID: sourceID,
		SourceFieldKey: "timeline.host_refs", EntityType: "host", OriginKind: "manual_entry",
		OriginLocator: "cell", RawText: "HOST-1", NormalizedText: "host-1",
		ResolutionStatus: "unresolved", RowVersion: 1, Ordinal: 1,
		CreatedByUserID: uuid.New(), CreatedAt: time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)}).Map()
}

type mentionTargetProbe struct {
	pgx.Tx
	queries int
}

func (tx *mentionTargetProbe) QueryRow(context.Context, string, ...any) pgx.Row {
	tx.queries++
	return mentionTargetPresent{}
}

type mentionTargetPresent struct{}

// Scan reports that no resolved record is missing.
func (mentionTargetPresent) Scan(dest ...any) error {
	*dest[0].(*int) = 0
	return nil
}
