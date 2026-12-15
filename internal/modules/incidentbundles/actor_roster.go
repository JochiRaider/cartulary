package incidentbundles

// The actor roster: export collects every referenced actor into
// data/actors.ndjson; import admits the roster and writes it.

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

func (b bundleBuilder) exportActors(ctx context.Context, q incidentportability.Queryer, incidentID uuid.UUID, references *actorReferenceSet) ([]byte, error) {
	if references == nil {
		return nil, errors.New("typed actor references are required")
	}
	actorIDs := references.ids

	if len(actorIDs) == 0 {
		return []byte{}, nil
	}
	ids := make([]string, 0, len(actorIDs))
	for id := range actorIDs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	descriptors := map[string]portableActorDescriptor{}
	var descriptorBytes int
	admitDescriptor := func(descriptor portableActorDescriptor) error {
		if _, exists := descriptors[descriptor.ActorID]; !exists {
			encoded, err := incidentportability.CanonicalJSONString(map[string]any{"actor_id": descriptor.ActorID, "display_name": descriptor.DisplayName, "email_hint": descriptor.EmailHint, "provider_subject_hint": descriptor.ProviderSubjectHint})
			if err != nil {
				return err
			}
			if int64(len(encoded)) > incidentportability.MaxControlMemberBytes-int64(descriptorBytes) {
				return ErrPortabilityLimit
			}
			descriptorBytes += len(encoded)
		}
		return mergePortableActorDescriptor(descriptors, descriptor)
	}

	localRows, err := q.Query(ctx, `
SELECT u.id::text,
       u.display_name,
       u.email::text
  FROM users u
 WHERE u.id IN (SELECT unnest($1::text[])::uuid)
 ORDER BY u.id
`, ids)
	if err != nil {
		return nil, err
	}
	for localRows.Next() {
		var descriptor portableActorDescriptor
		if err := localRows.Scan(&descriptor.ActorID, &descriptor.DisplayName, &descriptor.EmailHint); err != nil {
			localRows.Close()
			return nil, err
		}
		if err := admitDescriptor(descriptor); err != nil {
			localRows.Close()
			return nil, err
		}
	}
	if err := localRows.Err(); err != nil {
		localRows.Close()
		return nil, err
	}
	localRows.Close()

	importedRows, err := q.Query(ctx, `
SELECT source_actor_id,
       display_name,
       email_hint,
       provider_subject_hint
  FROM incident_bundle_imported_actors
 WHERE incident_id = $1
   AND source_actor_id IN (SELECT unnest($2::text[]))
 ORDER BY source_actor_id
`, incidentID, ids)
	if err != nil {
		return nil, err
	}
	for importedRows.Next() {
		var (
			actorID             string
			displayName         sql.NullString
			emailHint           sql.NullString
			providerSubjectHint sql.NullString
		)
		if err := importedRows.Scan(&actorID, &displayName, &emailHint, &providerSubjectHint); err != nil {
			importedRows.Close()
			return nil, err
		}
		if err := admitDescriptor(portableActorDescriptor{
			ActorID:             actorID,
			DisplayName:         displayName.String,
			EmailHint:           emailHint.String,
			ProviderSubjectHint: providerSubjectHint.String,
		}); err != nil {
			importedRows.Close()
			return nil, err
		}
	}
	if err := importedRows.Err(); err != nil {
		importedRows.Close()
		return nil, err
	}
	importedRows.Close()

	var payload bytes.Buffer
	for _, actorID := range ids {
		descriptor, ok := descriptors[actorID]
		if !ok {
			return nil, actorReferenceFailure()
		}
		row := map[string]any{"actor_id": descriptor.ActorID, "display_name": descriptor.DisplayName}
		if descriptor.EmailHint != "" {
			row["email_hint"] = descriptor.EmailHint
		}
		if descriptor.ProviderSubjectHint != "" {
			row["provider_subject_hint"] = descriptor.ProviderSubjectHint
		}
		encoded, err := incidentportability.CanonicalJSONString(row)
		if err != nil {
			return nil, err
		}
		if int64(len(encoded)) > incidentportability.MaxControlMemberBytes-int64(payload.Len()) {
			return nil, ErrPortabilityLimit
		}
		payload.Write(encoded)
	}
	return payload.Bytes(), nil
}

type portableActorDescriptor struct {
	ActorID             string
	DisplayName         string
	EmailHint           string
	ProviderSubjectHint string
}

func mergePortableActorDescriptor(descriptors map[string]portableActorDescriptor, descriptor portableActorDescriptor) error {
	if id, err := uuid.Parse(descriptor.ActorID); err != nil || id == uuid.Nil || id.String() != descriptor.ActorID {
		return actorReferenceFailure()
	}
	if existing, duplicate := descriptors[descriptor.ActorID]; duplicate && existing != descriptor {
		return actorReferenceFailure()
	}
	descriptors[descriptor.ActorID] = descriptor
	return nil
}

func validateImportedActors(ctx context.Context, members incidentportability.MemberReader) (sourceport.ActorCatalog, error) {
	descriptors := []sourceport.ActorDescriptor{}
	var rosterBytes int64
	var previousActorID string
	err := incidentportability.WalkPath(ctx, members, "data/actors.ndjson", func(row map[string]any) error {
		encoded, err := incidentportability.CanonicalJSONString(row)
		if err != nil {
			return actorReferenceFailure()
		}
		rosterBytes += int64(len(encoded))
		if rosterBytes > incidentportability.MaxControlMemberBytes {
			return actorReferenceFailure()
		}
		descriptor, err := decodePortableActorDescriptor(row)
		if err != nil {
			return err
		}
		if descriptor.ActorID <= previousActorID {
			return actorReferenceFailure()
		}
		previousActorID = descriptor.ActorID
		descriptors = append(descriptors, sourceport.ActorDescriptor{SourceActorID: descriptor.ActorID, DisplayName: descriptor.DisplayName, EmailHint: descriptor.EmailHint, ProviderSubjectHint: descriptor.ProviderSubjectHint})
		return nil
	})
	if err != nil {
		// A roster row that is not strict NDJSON is a verdict on the roster
		// under its declared invariant; a member verdict maps as any other,
		// and a staged-store or context error stays a fault.
		var malformed *incidentportability.StrictNDJSONDecodeError
		if errors.As(err, &malformed) {
			return sourceport.ActorCatalog{}, actorReferenceFailure()
		}
		return sourceport.ActorCatalog{}, verificationErrorFromPort(err)
	}
	catalog, err := sourceport.NewActorCatalog(descriptors)
	if err != nil {
		return sourceport.ActorCatalog{}, actorReferenceFailure()
	}
	for _, member := range members.Members() {
		if member.Path == "data/actors.ndjson" || !strings.HasPrefix(member.Path, "data/") || !strings.HasSuffix(member.Path, ".ndjson") {
			continue
		}
		missingActor := false
		err := incidentportability.WalkMember(ctx, members, member, func(row map[string]any) error {
			for key, value := range row {
				if !strings.HasSuffix(key, "_user_id") || value == nil {
					continue
				}
				id := strings.TrimSpace(incidentportability.StringFromAny(value))
				if id != "" {
					if _, ok := catalog.Lookup(id); !ok {
						missingActor = true
						return actorReferenceFailure()
					}
				}
			}
			return nil
		})
		if missingActor {
			return sourceport.ActorCatalog{}, actorReferenceFailure()
		}
		// The source owner supplies its declared row-shape diagnostic. Stream
		// integrity and cancellation failures must never be swallowed here.
		var malformed *incidentportability.StrictNDJSONDecodeError
		if err != nil && !errors.As(err, &malformed) {
			return sourceport.ActorCatalog{}, err
		}
	}
	return catalog, nil
}

// importActors writes the actor roster preparation admitted, from the
// in-memory catalog, with one set-based statement; it reopens no bundle member
// (Core 01 REQ-01-641).
func (i importer) importActors(ctx context.Context, tx pgx.Tx, actors sourceport.ActorCatalog, incidentID uuid.UUID) error {
	descriptors := actors.Descriptors()
	if len(descriptors) == 0 {
		return nil
	}
	ids, names := make([]string, len(descriptors)), make([]string, len(descriptors))
	emails, subjects := make([]*string, len(descriptors)), make([]*string, len(descriptors))
	for index, descriptor := range descriptors {
		ids[index], names[index] = descriptor.SourceActorID, descriptor.DisplayName
		if descriptor.EmailHint != "" {
			emails[index] = &descriptors[index].EmailHint
		}
		if descriptor.ProviderSubjectHint != "" {
			subjects[index] = &descriptors[index].ProviderSubjectHint
		}
	}
	tag, err := tx.Exec(ctx, `INSERT INTO incident_bundle_imported_actors (incident_id, source_actor_id, display_name, email_hint, provider_subject_hint)
 SELECT $1, actor.source_actor_id, actor.display_name, actor.email_hint, actor.provider_subject_hint
 FROM unnest($2::text[], $3::text[], $4::text[], $5::text[]) AS actor(source_actor_id, display_name, email_hint, provider_subject_hint)`, incidentID, ids, names, emails, subjects)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != int64(len(descriptors)) {
		return actorReferenceFailure()
	}
	return nil
}

func decodePortableActorDescriptor(row map[string]any) (portableActorDescriptor, error) {
	for key := range row {
		switch key {
		case "actor_id", "display_name", "email_hint", "provider_subject_hint":
		default:
			return portableActorDescriptor{}, &verificationError{ReasonCode: "source_family_invalid", SourceFamilyID: "actors", InvariantID: "actors.inert"}
		}
	}
	actorID, ok := row["actor_id"].(string)
	id, err := uuid.Parse(actorID)
	if !ok || err != nil || id == uuid.Nil || id.String() != actorID {
		return portableActorDescriptor{}, actorReferenceFailure()
	}
	displayName, ok := row["display_name"].(string)
	if !ok {
		return portableActorDescriptor{}, actorReferenceFailure()
	}
	descriptor := portableActorDescriptor{ActorID: actorID, DisplayName: displayName}
	for _, hint := range []struct {
		key    string
		target *string
	}{
		{"email_hint", &descriptor.EmailHint},
		{"provider_subject_hint", &descriptor.ProviderSubjectHint},
	} {
		if value, present := row[hint.key]; present {
			text, ok := value.(string)
			if !ok || text == "" {
				return portableActorDescriptor{}, actorReferenceFailure()
			}
			*hint.target = text
		}
	}
	return descriptor, nil
}

func actorReferenceFailure() error {
	return &verificationError{
		ReasonCode:     "source_family_invalid",
		SourceFamilyID: "actors",
		InvariantID:    "actors.reference_complete",
	}
}
