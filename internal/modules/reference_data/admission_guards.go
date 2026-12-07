package reference_data

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// This file holds the publication guards that an admission freezes
// (RP-REQ-217). Operation admission and portable admission freeze the same
// facts through these steps and in one lock order: repositories, then pack
// keys. lockPublicationDependenciesTx compares at publication what recordTx
// stored at admission.

// repositoryRevision is the state of a trust repository under its lock.
type repositoryRevision struct {
	id                    string
	revision, rootVersion int64
}

// lockRepositoryTx locks one trust repository and returns its state. recorded
// is false when the repository has no row.
func lockRepositoryTx(ctx context.Context, tx pgx.Tx, id string) (state repositoryRevision, recorded bool, err error) {
	state.id = id
	err = tx.QueryRow(ctx, `SELECT revision,root_version FROM reference_pack_repositories WHERE repository_id=$1 FOR UPDATE`, id).Scan(&state.revision, &state.rootVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return state, false, nil
	}
	return state, err == nil, err
}

// guardedKey is the state of a pack key that a transaction locked.
type guardedKey struct {
	revision int64
	// created reports that this transaction created the key's state row.
	created bool
}

// lockGuardKeysTx creates the state row of each key that has none, locks the
// rows in the given order and returns their revisions.
func lockGuardKeysTx(ctx context.Context, tx pgx.Tx, keys []string) (map[string]guardedKey, error) {
	guarded := make(map[string]guardedKey, len(keys))
	for _, key := range keys {
		inserted, err := tx.Exec(ctx, `INSERT INTO reference_pack_key_state(pack_key) VALUES($1) ON CONFLICT DO NOTHING`, key)
		if err != nil {
			return nil, err
		}
		revision, err := lockKeyRevisionTx(ctx, tx, key)
		if err != nil {
			return nil, err
		}
		guarded[key] = guardedKey{revision: revision, created: inserted.RowsAffected() == 1}
	}
	return guarded, nil
}

// confirmSelectedRevisions requires that each version selected before the
// transaction still has the key revision its selection read. A selection that
// read no key state holds revision zero, and then this transaction must be the
// one that created the state.
func confirmSelectedRevisions(versions []importedReferenceVersion, keys map[string]guardedKey) error {
	for _, v := range versions {
		key := keys[v.reference.Key]
		if v.revision == 0 && !key.created || v.revision != 0 && v.revision != key.revision {
			return &OperationRejection{Reason: ReasonStaleAdmissionState}
		}
	}
	return nil
}

// admissionGuards are the facts that an admission froze under its locks.
type admissionGuards struct {
	// repositories are the recorded trust repositories of the selection.
	repositories []repositoryRevision
	// dependencies are the retained dependency keys with their revisions.
	dependencies []dependencyRevision
	// keys are the selected keys and the dependency keys.
	keys map[string]guardedKey
}

// lockAdmissionGuardsTx locks the repositories and then the selected keys and
// the dependency keys, in that order, and returns what it froze. a names the
// kind, the version and the import dependencies that decide the dependency
// inventory. repositories and selected are sorted and distinct.
//
// The dependency inventory is read before the key locks, because it decides
// which keys to lock. It is confirmed under them: each dependency key still
// has the revision that the inventory read, and a second read returns the same
// inventory.
func lockAdmissionGuardsTx(ctx context.Context, tx pgx.Tx, a operationAdmission, selected, repositories []string) (admissionGuards, error) {
	guards := admissionGuards{repositories: []repositoryRevision{}}
	for _, id := range repositories {
		state, recorded, err := lockRepositoryTx(ctx, tx, id)
		if err != nil {
			return guards, err
		}
		if recorded {
			guards.repositories = append(guards.repositories, state)
		}
	}
	var err error
	if guards.dependencies, err = admissionDependencyRevisions(ctx, tx, a, selected); err != nil {
		return guards, err
	}
	if guards.keys, err = lockGuardKeysTx(ctx, tx, admissionGuardKeys(selected, guards.dependencies)); err != nil {
		return guards, err
	}
	for _, d := range guards.dependencies {
		if guards.keys[d.key].revision != d.revision {
			return guards, &OperationRejection{Reason: ReasonStaleAdmissionState}
		}
	}
	confirmed, err := admissionDependencyRevisions(ctx, tx, a, selected)
	if err != nil {
		return guards, err
	}
	if !slices.Equal(guards.dependencies, confirmed) {
		return guards, &OperationRejection{Reason: ReasonStaleAdmissionState}
	}
	return guards, nil
}

// recordTx stores the guards with the operation, so that publication can
// compare them: the selected keys with their revisions, the dependency keys
// and the repositories. An activation also stores the registry-usage revision
// of each selected key. selected is sorted and distinct.
func (g admissionGuards) recordTx(ctx context.Context, tx pgx.Tx, operation uuid.UUID, kind string, selected []string) error {
	for _, key := range selected {
		if _, err := tx.Exec(ctx, `INSERT INTO reference_pack_operation_keys(operation_id,pack_key,admitted_revision,usage_revision) SELECT $1,k.pack_key,k.revision,CASE WHEN $3='activate' THEN u.revision END FROM reference_pack_key_state k LEFT JOIN reference_pack_registry_usage u USING(pack_key) WHERE k.pack_key=$2`, operation, key, kind); err != nil {
			return err
		}
	}
	for _, d := range g.dependencies {
		if _, err := tx.Exec(ctx, `INSERT INTO reference_pack_operation_dependency_keys(operation_id,pack_key,admitted_revision) VALUES($1,$2,$3)`, operation, d.key, d.revision); err != nil {
			return err
		}
	}
	for _, r := range g.repositories {
		if _, err := tx.Exec(ctx, `INSERT INTO reference_pack_operation_repositories(operation_id,repository_id,admitted_revision,root_version) VALUES($1,$2,$3,$4)`, operation, r.id, r.revision, r.rootVersion); err != nil {
			return err
		}
	}
	return nil
}

// pendingWorkTx reports whether an unfinished operation holds any of the keys.
// Pending work wins over eligibility, including work on another version.
func pendingWorkTx(ctx context.Context, tx pgx.Tx, keys []string) (bool, error) {
	var pending bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_pack_operation_keys k JOIN reference_pack_operations o USING(operation_id) WHERE k.pack_key=ANY($1) AND o.terminal_at IS NULL)`, keys).Scan(&pending)
	return pending, err
}

// registerOperationObjectTx records an immutable byte object and the
// operation's reference to it under the logical path. The reference makes the
// object a backup and cleanup input; it is no evidence about its content.
func registerOperationObjectTx(ctx context.Context, tx pgx.Tx, operation uuid.UUID, path string, object preparedObject) error {
	if _, err := tx.Exec(ctx, `INSERT INTO reference_pack_objects(object_id,sha256,storage_ref,size_bytes) VALUES($1,$2,$3,$4)`, object.ID, object.Digest, object.Reference.String(), object.Size); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO reference_pack_object_refs(owner_kind,owner_id,logical_path,object_id) VALUES('operation',$1,$2,$3)`, operation.String(), path, object.ID)
	return err
}
