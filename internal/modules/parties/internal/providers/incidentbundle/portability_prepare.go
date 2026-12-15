package incidentbundle

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

func preparePartyImport(
	ctx context.Context,
	bundle incidentportability.MemberReader,
	importContext sourceport.ImportContext,
	descriptor sourceport.Descriptor,
) (preparedPartyImport, error) {
	if err := ctx.Err(); err != nil {
		return preparedPartyImport{}, err
	}
	if bundle == nil {
		return preparedPartyImport{}, sourceport.ErrPreparedBinding
	}

	if importContext.Preparation == nil {
		return preparedPartyImport{}, errors.New("parties: incident bundle preparation staging is required")
	}
	members, err := incidentportability.BindMembers(bundle, []string{partyIncidentBundlePath})
	if err != nil {
		return preparedPartyImport{}, err
	}
	var prepared preparedPartyImport
	previous := ""
	err = incidentportability.WalkPath(ctx, members, partyIncidentBundlePath, func(raw map[string]any) error {
		recordID, ok := canonicalPartyPortableUUID(raw["record_id"])
		incidentID, inScope := canonicalPartyPortableUUID(raw["incident_id"])
		if !ok || !inScope || incidentID != importContext.IncidentID || recordID.String() <= previous {
			return descriptor.DeclaredFailure(invariantSourceIdentity)
		}
		previous = recordID.String()
		return nil
	})
	if err != nil {
		return preparedPartyImport{}, partyStreamFailure(descriptor, err)
	}
	// Each bounded pass preserves the owner's semantic precedence without sorting
	// or retaining the complete source collection. The last pass stages the
	// admitted rows.
	if err := walkPartyMembers(ctx, members, descriptor, func(partyPortableRow) error { return nil }); err != nil {
		return preparedPartyImport{}, err
	}
	if err := walkPartyMembers(ctx, members, descriptor, func(row partyPortableRow) error {
		if !partyPortableLifecycleAdmitted(row.Values) {
			return descriptor.DeclaredFailure(invariantIdentityLifecycle)
		}
		return nil
	}); err != nil {
		return preparedPartyImport{}, err
	}
	prepared.rows, err = incidentportability.StagePreparedRows(ctx, importContext.Preparation, preparedPartyRows, partyRowCodec{}, func(emit func(partyPortableRow) error) error {
		return walkPartyMembers(ctx, members, descriptor, func(row partyPortableRow) error {
			if !partyPortableNormalizationExact(row.Values) {
				return descriptor.DeclaredFailure(invariantNormalizationExact)
			}
			return emit(row)
		})
	})
	if err != nil {
		return preparedPartyImport{}, err
	}
	prepared.staged = true
	return prepared, nil
}

func walkPartyMembers(ctx context.Context, members *incidentportability.BoundMembers, descriptor sourceport.Descriptor, visit func(partyPortableRow) error) error {
	err := incidentportability.WalkPath(ctx, members, partyIncidentBundlePath, func(raw map[string]any) error {
		row, valid := partyPortableRowShape(raw)
		if !valid {
			return descriptor.DeclaredFailure(invariantVersionShape)
		}
		return visit(row)
	})
	return partyStreamFailure(descriptor, err)
}

func partyStreamFailure(descriptor sourceport.Descriptor, err error) error {
	var malformed *incidentportability.StrictNDJSONDecodeError
	if errors.As(err, &malformed) {
		return descriptor.DeclaredFailure(invariantVersionShape)
	}
	return err
}
