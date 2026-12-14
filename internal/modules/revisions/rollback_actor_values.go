package revisions

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// Runtime images are separate from retained history and from the plan's source
// values. Source providers still validate all values and compare complete rows.
func (s *commandStore) runtimeHistoryValuesTx(ctx context.Context, tx pgx.Tx, incidentID, changeSetID uuid.UUID, values ...map[string]any) ([]map[string]any, error) {
	actors := map[string]struct{}{}
	for _, value := range values {
		if !walkSnapshotActors(value, func(id string) bool {
			actors[id] = struct{}{}
			return true
		}) {
			return nil, errors.New("revisions: invalid historical actor")
		}
	}
	ids := make([]string, 0, len(actors))
	for id := range actors {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	mapping, err := s.importedAttributions.ResolveImportedHistoryActorsTx(ctx, tx, incidentID, changeSetID, ids)
	if err != nil {
		return nil, err
	}
	if mapping == nil {
		return values, nil
	}
	for _, id := range ids {
		if _, valid := canonicalRevisionsUUID(mapping[id]); !valid {
			return nil, errors.New("revisions: incomplete imported history actor mapping")
		}
	}
	result := make([]map[string]any, len(values))
	for index, value := range values {
		if value != nil {
			result[index] = runtimeHistoryActorValue(value, mapping).(map[string]any)
		}
	}
	return result, nil
}

// runtimeNonRowTargetsTx returns the owner contract targets of targets,
// mutations of one change set, with their retained values in runtime actor
// form, resolving the change set's imported actors once.
func (s *commandStore) runtimeNonRowTargetsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, targets []rollbackMutationTarget) ([]rollbackcontract.NonRowTarget, error) {
	if len(targets) == 0 {
		return nil, nil
	}
	values := make([]map[string]any, 0, 2*len(targets))
	for _, target := range targets {
		values = append(values, target.BeforeValue, target.AfterValue)
	}
	values, err := s.runtimeHistoryValuesTx(ctx, tx, incidentID, targets[0].ChangeSetID, values...)
	if err != nil {
		return nil, err
	}
	result := make([]rollbackcontract.NonRowTarget, len(targets))
	for index, target := range targets {
		result[index] = nonRowContractTarget(incidentID, target)
		result[index].BeforeValue, result[index].AfterValue = values[2*index], values[2*index+1]
	}
	return result, nil
}

func runtimeHistoryActorValue(value any, mapping map[string]string) any {
	switch typed := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(typed))
		for key, member := range typed {
			if id, ok := member.(string); ok && strings.HasSuffix(key, "_user_id") {
				result[key] = mapping[id]
			} else {
				result[key] = runtimeHistoryActorValue(member, mapping)
			}
		}
		return result
	case []any:
		result := make([]any, len(typed))
		for index, item := range typed {
			result[index] = runtimeHistoryActorValue(item, mapping)
		}
		return result
	default:
		return value
	}
}

// walkSnapshotActors visits every non-null member of a snapshot whose name
// ends in _user_id, in member-name order and at any depth, and fails when a
// member is not a string or validate rejects it.
func walkSnapshotActors(value any, validate func(string) bool) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			member := typed[key]
			if strings.HasSuffix(key, "_user_id") && member != nil {
				actorID, ok := member.(string)
				if !ok || !validate(actorID) {
					return false
				}
			}
			if !walkSnapshotActors(member, validate) {
				return false
			}
		}
	case []any:
		for _, item := range typed {
			if !walkSnapshotActors(item, validate) {
				return false
			}
		}
	}
	return true
}
