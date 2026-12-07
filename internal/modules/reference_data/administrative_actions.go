package reference_data

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packstate"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// RegistryUsageReader is implemented by participating source owners. Reads
// occur under the registry usage guard; writers must acquire that same guard
// before changing assignments. Reference Data never reads their tables.
type RegistryUsageReader interface {
	ReferencedRegistryEntriesTx(context.Context, pgx.Tx, string) ([]string, error)
}

// An immediate action runs in two parts. applyAdministrativeAction is the part
// that every kind shares: attribution, the idempotency receipt, admission, the
// attestation, the terminal write and the commit proof. Each kind supplies the
// part that differs: its eligibility rule and its state change (Tables 22-B
// and 22-C).

// admittedAction is what an action receives once its operation is admitted.
type admittedAction struct {
	operation    uuid.UUID
	key, version string
	at           time.Time
	frozen       frozenOperation
	// candidate is the version as admission found it. It is not removed.
	candidate AdministrativeVersion
}

// actionEffect is what an applied action reports.
type actionEffect struct {
	// event is the kind of the action's attestation.
	event string
	// set is the pack set that the action published. It is empty when the
	// action left the current set as it was.
	set string
}

// actionStep is the part of an immediate action that its kind decides.
type actionStep func(context.Context, pgx.Tx, admittedAction) (actionEffect, error)

func (c *Coordinator) Activate(ctx context.Context, p ActionParams) (ActionResult, error) {
	var observed activationObservation
	return c.applyAdministrativeAction(ctx, p, "activate",
		func(ctx context.Context) (err error) {
			observed, err = c.observeActivation(ctx, p.PackKey, p.PackVersion)
			return err
		},
		func(ctx context.Context, tx pgx.Tx, a admittedAction) (actionEffect, error) {
			return c.activateTx(ctx, tx, a, observed)
		})
}

func (c *Coordinator) Disable(ctx context.Context, p ActionParams) (ActionResult, error) {
	return c.applyAdministrativeAction(ctx, p, "disable", nil, disableTx)
}

func (c *Coordinator) Remove(ctx context.Context, p ActionParams) (ActionResult, error) {
	if p.Request.Reason == nil || *p.Request.Reason == "" {
		return ActionResult{}, &requestRejection{Field: "reason", Reason: "missing_required_field"}
	}
	return c.applyAdministrativeAction(ctx, p, "remove", nil, removeTx)
}

// applyAdministrativeAction runs one immediate action. Exact replay comes
// before every eligibility check, and a failure to read is operational
// (RP-REQ-217). observe, when set, runs before the transaction and outside
// every lock; its error is operational and ends the action. apply runs after
// admission, under the publication locks, on a version that is not removed.
func (c *Coordinator) applyAdministrativeAction(ctx context.Context, p ActionParams, kind string, observe func(context.Context) error, apply actionStep) (result ActionResult, resultErr error) {
	ctx, end := observeReferenceOperation(ctx, c.observer, lifecycleOperation(kind))
	defer func() { end(referenceOutcome(resultErr)) }()
	ctx, cancel := context.WithTimeout(ctx, c.limits.verificationTimeout())
	defer cancel()
	at := c.now().UTC()
	if p.ActorUserID == uuid.Nil || p.Request.ClientTxnID == "" {
		return ActionResult{}, errors.New("reference pack: invalid action attribution")
	}
	// The receipt binds the exact path and normalized request, including reason.
	raw, err := actionRequestIdentity(kind, p.PackKey, p.PackVersion, p.Request)
	if err != nil {
		return ActionResult{}, err
	}
	key := receiptKey{RouteKey: "reference_packs." + kind, ActorUserID: p.ActorUserID, ScopeKey: p.PackKey + ":" + p.PackVersion, ClientTxnID: p.Request.ClientTxnID}
	if observe != nil {
		// A committed receipt answers before the observation, so a replay
		// pays for none of it. The transaction repeats the read under the
		// receipt lock, which decides between concurrent first requests.
		if result, replayed, err := replayedAction(ctx, c.pool, key, hashBytes(raw)); replayed || err != nil {
			return result, err
		}
		if err := observe(ctx); err != nil {
			return ActionResult{}, err
		}
	}
	tx, err := c.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return ActionResult{}, err
	}
	defer rollbackTx(ctx, tx)
	if err := lockReceiptTx(ctx, tx, key); err != nil {
		return ActionResult{}, err
	}
	if result, replayed, err := replayedAction(ctx, tx, key, hashBytes(raw)); replayed || err != nil {
		return result, err
	}
	operation := uuid.New()
	frozen, err := admitOperationTx(ctx, tx, operationAdmission{ID: operation, Kind: kind, ActorKind: "user", Actor: &p.ActorUserID, At: at, Keys: []string{p.PackKey}, Version: p.PackVersion, ClockTrusted: c.clockTrusted, TimeoutSeconds: c.limits.ReferencePacks.MaxVerificationSeconds})
	if err != nil {
		return ActionResult{}, err
	}
	v, err := scanAdministrativeVersion(tx.QueryRow(ctx, administrativeVersionSelect+` WHERE c.pack_key=$1 AND c.pack_version=$2`, p.PackKey, p.PackVersion))
	if err != nil {
		return ActionResult{}, err
	}
	if v.Removed {
		return ActionResult{}, &OperationRejection{Reason: "removed"}
	}
	effect, err := apply(ctx, tx, admittedAction{operation: operation, key: p.PackKey, version: p.PackVersion, at: at, frozen: frozen, candidate: v})
	if err != nil {
		return ActionResult{}, err
	}
	if err := bumpKeyRevisionTx(ctx, tx, p.PackKey); err != nil {
		return ActionResult{}, err
	}
	if effect.set == "" {
		if err := tx.QueryRow(ctx, `SELECT pack_set_id FROM reference_pack_current_set WHERE singleton`).Scan(&effect.set); err != nil {
			return ActionResult{}, err
		}
	}
	event, err := appendPackAttestationTx(ctx, tx, attestationInput{Operation: operation, Key: p.PackKey, Version: p.PackVersion, Kind: effect.event, Result: "succeeded", At: at, PreviousSet: frozen.previousSetID(), ResultingSet: &effect.set})
	if err != nil {
		return ActionResult{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE reference_pack_operations SET terminal_at=$2,final_outcome=$3 WHERE operation_id=$1`, operation, at, event); err != nil {
		return ActionResult{}, err
	}
	v, err = scanAdministrativeVersion(tx.QueryRow(ctx, administrativeVersionSelect+` WHERE c.pack_key=$1 AND c.pack_version=$2`, p.PackKey, p.PackVersion))
	if err != nil {
		return ActionResult{}, err
	}
	payload := actionReceipt{Version: v}
	if err := writeReceiptTx(ctx, tx, key, hashBytes(raw), receiptCompleted, payload); err != nil {
		return ActionResult{}, err
	}
	if err := c.finalizer.FinalizeReferencePackAction(ctx, tx, c.actionCommitProof(operation, event, key, hashBytes(raw), payload)); err != nil {
		return ActionResult{}, err
	}
	return ActionResult{Version: payload.Version}, nil
}

// replayedAction returns the recorded result of an exact replay. It reports
// false when the receipt key is new. The same key with another request is a
// conflict.
func replayedAction(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, key receiptKey, requestHash []byte) (result ActionResult, replayed bool, err error) {
	receipt, err := readReceipt(ctx, db, key)
	if errors.Is(err, errNotFound) {
		return ActionResult{}, false, nil
	}
	if err != nil {
		return ActionResult{}, false, err
	}
	if !bytes.Equal(receipt.RequestHash, requestHash) {
		return ActionResult{}, false, errClientTxnConflict
	}
	var payload actionReceipt
	if err := json.Unmarshal(receipt.ResponseJSON, &payload); err != nil {
		return ActionResult{}, false, err
	}
	return ActionResult{Version: payload.Version, Replayed: true}, true, nil
}

// actionCommitProof proves, outside the action's transaction, that the action
// committed: the operation is terminal with this attestation, and the receipt
// holds this request and this response.
func (c *Coordinator) actionCommitProof(operation uuid.UUID, event []byte, key receiptKey, requestHash []byte, payload actionReceipt) func(context.Context) (bool, error) {
	return func(proofCtx context.Context) (bool, error) {
		var terminal bool
		if err := c.pool.QueryRow(proofCtx, `SELECT terminal_at IS NOT NULL AND final_outcome=$2 FROM reference_pack_operations WHERE operation_id=$1`, operation, event).Scan(&terminal); err != nil {
			return false, err
		}
		if !terminal {
			return false, nil
		}
		receipt, err := readReceipt(proofCtx, c.pool, key)
		if err != nil {
			return false, err
		}
		if receipt.Outcome != receiptCompleted || !bytes.Equal(receipt.RequestHash, requestHash) {
			return false, nil
		}
		expected, err := canonicaljson.Marshal(payload)
		if err != nil {
			return false, err
		}
		actual, err := canonicaljson.Canonicalize(receipt.ResponseJSON)
		if err != nil {
			return false, err
		}
		return bytes.Equal(expected, actual), nil
	}
}

// activationObservation is what an activation reads before its transaction:
// the revisions under which it inspected the retained members, and whether
// that inspection found every one of them.
type activationObservation struct {
	keyRevision, setRevision int64
	// intact is false when the inspection found a member lost or altered, and
	// when there was no verified version to inspect.
	intact bool
}

// observeActivation hashes the immutable retained members outside every
// publication lock. activateTx rechecks the revisions after it acquires the
// short boundary. The result has three cases (RP-REQ-217). Intact content
// proceeds. A content finding is definitive loss: the integrity service
// publishes it, and the action proceeds to the rejection that its transaction
// decides on the state it then finds. Any other failure is operational and is
// returned as it is; it says nothing about the pack.
func (c *Coordinator) observeActivation(ctx context.Context, key, version string) (activationObservation, error) {
	var o activationObservation
	err := c.pool.QueryRow(ctx, `SELECT k.revision,s.revision FROM reference_pack_candidates c JOIN reference_pack_key_state k USING(pack_key) CROSS JOIN reference_pack_current_set s WHERE c.pack_key=$1 AND c.pack_version=$2 AND c.current_envelope_id IS NOT NULL AND s.singleton`, key, version).Scan(&o.keyRevision, &o.setRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		// There is no verified version to inspect. Admission and the
		// eligibility rule name the reason.
		return o, nil
	}
	if err != nil {
		return o, err
	}
	err = c.checkRetainedMembers(ctx, frozenMember{Key: key, Version: version})
	var rejected *ContentRejection
	if errors.As(err, &rejected) {
		// The loss is the answer whether or not its publication succeeds, as
		// on a consumer read: Base loss, for one, has no healthy fallback to
		// publish. The integrity operation records its own outcome.
		if err := c.invalidate(ctx, key, version); err != nil && ctx.Err() != nil {
			return o, ctx.Err()
		}
		return o, nil
	}
	if err != nil {
		return o, err
	}
	o.intact = true
	return o, nil
}

// activateTx applies an activation. It returns the attestation kind, which is
// a rollback activation when the version was activated before or replaces a
// later release of its repository, and the set that it published.
func (c *Coordinator) activateTx(ctx context.Context, tx pgx.Tx, a admittedAction, observed activationObservation) (actionEffect, error) {
	v := a.candidate
	if v.Active {
		return actionEffect{}, &activationRejection{Reason: "already_active"}
	}
	if v.Health != "verified_available" || v.LastVerifiedAt == nil {
		return actionEffect{}, &activationRejection{Reason: "not_verified_available"}
	}
	if !observed.intact {
		return actionEffect{}, &activationRejection{Reason: "not_verified_available"}
	}
	var revision int64
	if err := tx.QueryRow(ctx, `SELECT revision FROM reference_pack_key_state WHERE pack_key=$1`, a.key).Scan(&revision); err != nil {
		return actionEffect{}, err
	}
	if revision != observed.keyRevision || a.frozen.SetRevision != observed.setRevision {
		return actionEffect{}, &OperationRejection{Reason: ReasonStaleAdmissionState}
	}
	if v.DistributionKind == packformat.OperatorImported {
		if !c.clockTrusted {
			return actionEffect{}, &OperationRejection{Reason: "clock_untrusted"}
		}
		if v.TrustValidUntil == nil || !a.at.Before(*v.TrustValidUntil) {
			return actionEffect{}, &activationRejection{Reason: "metadata_expired"}
		}
	}
	target, err := loadStateVersionTx(ctx, tx, a.key, a.version)
	if err != nil {
		return actionEffect{}, err
	}
	target.Disabled = false
	selected, base, err := loadSelectionTx(ctx, tx, a.frozen.previousSetID())
	if err != nil {
		return actionEffect{}, err
	}
	previousSelection := slices.Clone(selected)
	event, err := activationEventKindTx(ctx, tx, target, selected)
	if err != nil {
		return actionEffect{}, err
	}
	if err := c.registryReplacementTx(ctx, tx, target, selected, base); err != nil {
		return actionEffect{}, err
	}
	for _, d := range target.Manifest.Dependencies {
		if !slices.ContainsFunc(selected, func(v packstate.Version) bool {
			return v.Member.Key == d.Key && v.Member.Version == d.Version && v.Member.PayloadSHA256 == d.SHA256
		}) {
			return actionEffect{}, &OperationRejection{Reason: "dependency_unsatisfied"}
		}
	}
	selected = slices.DeleteFunc(selected, func(v packstate.Version) bool { return v.Member.Key == a.key })
	selected = append(selected, target)
	effective, _, err := packstate.ResolveEffectiveSet(selected, base)
	if errors.Is(err, packstate.ErrRequiredRegistryUnavailable) {
		return actionEffect{}, &OperationRejection{Reason: "required_registry_gap"}
	}
	if err != nil {
		return actionEffect{}, actionStateError(err)
	}
	if !slices.ContainsFunc(effective, func(v packstate.Version) bool { return v.Member == target.Member }) {
		return actionEffect{}, &OperationRejection{Reason: "dependency_unsatisfied"}
	}
	if _, err := tx.Exec(ctx, `UPDATE reference_pack_candidates SET administratively_disabled=false WHERE pack_key=$1 AND pack_version=$2`, a.key, a.version); err != nil {
		return actionEffect{}, err
	}
	members := make([]PackSetMember, 0, len(effective))
	for _, m := range effective {
		members = append(members, PackSetMember(m.Member))
	}
	next, err := publishSetTx(ctx, tx, members)
	if err != nil {
		return actionEffect{}, err
	}
	if err := publishSelectionConsequencesTx(ctx, tx, a.operation, a.frozen.previousSetID(), next.ID, previousSelection, effective, a.at, false); err != nil {
		return actionEffect{}, err
	}
	return actionEffect{event: event, set: next.ID}, nil
}

// activationEventKindTx names the attestation of an activation. It is a
// rollback activation when the version was activated before, or when it
// replaces a later release of its repository in the selection.
func activationEventKindTx(ctx context.Context, tx pgx.Tx, target packstate.Version, selected []packstate.Version) (string, error) {
	var previouslyActivated bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_pack_events WHERE pack_key=$1 AND pack_version=$2 AND event_kind IN ('activation','rollback_activation') AND convert_from(canonical_attestation,'UTF8')::jsonb->>'result'='succeeded')`, target.Member.Key, target.Member.Version).Scan(&previouslyActivated); err != nil {
		return "", err
	}
	if previouslyActivated {
		return "rollback_activation", nil
	}
	for _, old := range selected {
		if !target.Builtin && target.Manifest.Repository != nil && old.Manifest.Repository != nil && *old.Manifest.Repository == *target.Manifest.Repository && old.Member.Key == target.Member.Key && old.Manifest.Sequence > target.Manifest.Sequence {
			return "rollback_activation", nil
		}
	}
	return "activation", nil
}

// disableTx applies an administrative disablement and publishes the fallback
// selection.
func disableTx(ctx context.Context, tx pgx.Tx, a admittedAction) (actionEffect, error) {
	v := a.candidate
	if v.DistributionKind == packformat.PackagedBuiltin {
		return actionEffect{}, &OperationRejection{Reason: "packaged_builtin"}
	}
	if v.Health != "verified_available" || v.AdministrativelyDisabled {
		return actionEffect{}, &OperationRejection{Reason: "not_disableable"}
	}
	if _, err := tx.Exec(ctx, `UPDATE reference_pack_candidates SET administratively_disabled=true WHERE pack_key=$1 AND pack_version=$2`, a.key, a.version); err != nil {
		return actionEffect{}, err
	}
	if err := publishFallbackTx(ctx, tx, executionAttempt{OperationID: a.operation, Frozen: a.frozen}, a.at); err != nil {
		return actionEffect{}, err
	}
	return actionEffect{event: "disablement"}, nil
}

// removeTx applies an administrative removal. An active or pinned version
// cannot be removed.
func removeTx(ctx context.Context, tx pgx.Tx, a admittedAction) (actionEffect, error) {
	v := a.candidate
	if v.DistributionKind == packformat.PackagedBuiltin {
		return actionEffect{}, &OperationRejection{Reason: "packaged_builtin"}
	}
	if v.Active {
		return actionEffect{}, &OperationRejection{Reason: "active"}
	}
	var pinned bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_pack_pins p JOIN reference_pack_set_members m USING(pack_set_id) WHERE m.pack_key=$1 AND m.pack_version=$2) OR EXISTS(SELECT 1 FROM reference_pack_version_pins WHERE pack_key=$1 AND pack_version=$2)`, a.key, a.version).Scan(&pinned); err != nil {
		return actionEffect{}, err
	}
	if pinned {
		return actionEffect{}, &OperationRejection{Reason: "pinned"}
	}
	if _, err := tx.Exec(ctx, `UPDATE reference_pack_candidates SET health='missing',removed=true,missing_reason='administrative_removal',current_index_id=NULL WHERE pack_key=$1 AND pack_version=$2`, a.key, a.version); err != nil {
		return actionEffect{}, err
	}
	return actionEffect{event: "removal"}, nil
}

func actionStateError(err error) error {
	var r *packstate.Rejection
	if errors.As(err, &r) {
		return &OperationRejection{Reason: r.Reason}
	}
	return err
}

func (c *Coordinator) registryReplacementTx(ctx context.Context, tx pgx.Tx, target packstate.Version, selected, base []packstate.Version) error {
	if !packformat.IsTypeRegistry(target.Member.Key) {
		return nil
	}
	used, err := c.registryUsage.ReferencedRegistryEntriesTx(ctx, tx, target.Member.Key)
	if err != nil {
		return err
	}
	var targetIndex uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT current_index_id FROM reference_pack_candidates WHERE pack_key=$1 AND pack_version=$2`, target.Member.Key, target.Member.Version).Scan(&targetIndex); err != nil {
		return err
	}
	var missing bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM unnest($2::text[]) u(id) WHERE NOT EXISTS(SELECT 1 FROM reference_pack_indexes i WHERE i.index_id=$1 AND i.entry_kind='entry' AND i.entry_id=u.id))`, targetIndex, used).Scan(&missing); err != nil {
		return err
	}
	if missing {
		return &OperationRejection{Reason: "type_registry_incompatible"}
	}
	// Required Base entries and entries retained by pinned predecessor sets
	// must still resolve. Existing identities keep their semantic descriptors.
	for _, previous := range append(slices.Clone(selected), base...) {
		if previous.Member.Key != target.Member.Key {
			continue
		}
		var index uuid.UUID
		var pinned bool
		if err := tx.QueryRow(ctx, `SELECT current_index_id,EXISTS(SELECT 1 FROM reference_pack_pins p JOIN reference_pack_set_members m USING(pack_set_id) WHERE m.pack_key=c.pack_key AND m.pack_version=c.pack_version) FROM reference_pack_candidates c WHERE c.pack_key=$1 AND c.pack_version=$2`, previous.Member.Key, previous.Member.Version).Scan(&index, &pinned); err != nil {
			return err
		}
		var incompatible bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_pack_indexes old LEFT JOIN reference_pack_indexes new ON new.index_id=$1 AND new.entry_kind='entry' AND new.entry_id=old.entry_id WHERE old.index_id=$2 AND old.entry_kind='entry' AND ((new.entry_id IS NULL AND $3) OR (new.entry_id IS NOT NULL AND (
convert_from(old.canonical_item,'UTF8')::jsonb->'category' IS DISTINCT FROM convert_from(new.canonical_item,'UTF8')::jsonb->'category' OR
(convert_from(old.canonical_item,'UTF8')::jsonb->>'replacement_entry_id' IS NOT NULL AND convert_from(old.canonical_item,'UTF8')::jsonb->'replacement_entry_id' IS DISTINCT FROM convert_from(new.canonical_item,'UTF8')::jsonb->'replacement_entry_id') OR
NOT (coalesce(convert_from(new.canonical_item,'UTF8')::jsonb->'allowed_value_kinds','[]'::jsonb) @> coalesce(convert_from(old.canonical_item,'UTF8')::jsonb->'allowed_value_kinds','[]'::jsonb)) OR
(convert_from(old.canonical_item,'UTF8')::jsonb - ARRAY['entry_id','display_label','description','category','aliases','deprecated','replacement_entry_id','allowed_value_kinds','stix_mapping','icon_key','extensions']) IS DISTINCT FROM (convert_from(new.canonical_item,'UTF8')::jsonb - ARRAY['entry_id','display_label','description','category','aliases','deprecated','replacement_entry_id','allowed_value_kinds','stix_mapping','icon_key','extensions'])
))))`, targetIndex, index, previous.Builtin || pinned).Scan(&incompatible); err != nil {
			return err
		}
		if incompatible {
			return &OperationRejection{Reason: "type_registry_incompatible"}
		}
	}
	return nil
}
