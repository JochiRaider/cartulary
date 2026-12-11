package revisions

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	ErrDuplicateRecordViewRoute  = errors.New("revisions: duplicate record/view route")
	ErrMissingRecordViewRoute    = errors.New("revisions: missing record/view route")
	ErrUnexpectedRecordViewRoute = errors.New("revisions: unexpected record/view route")
	ErrUnknownRecordViewSchema   = errors.New("revisions: unknown record/view schema")
	ErrUnsupportedRecordVariant  = errors.New("revisions: unsupported record variant")
	ErrAmbiguousRecordViewRoute  = errors.New("revisions: ambiguous record/view route")
)

// RecordViewSurface is the owner-neutral public view fact consumed by the
// Revisions catalog. Projection runtime capabilities are intentionally absent.
type RecordViewSurface struct {
	SourceRecordTypes []string
	ViewSchemaID      string
}

type recordViewRoute struct {
	contributionID string
	recordType     string
	selector       string
	viewSchemaID   string
}

// ValidateRecordViewRoutes admits the complete record/view route declarations
// of the source-owner contributions against the public view surfaces before
// runtime construction. It retains nothing: each source owner's
// DeleteRestoreSource.ViewSchemaID remains the only runtime view consequence
// (Core 01 REQ-01-650), so Revisions never infers a view from row shape.
func ValidateRecordViewRoutes(
	contributions []ProviderContribution,
	surfaces []RecordViewSurface,
	knownViewSchemaIDs []string,
) error {
	knownViews := make(map[string]struct{}, len(knownViewSchemaIDs))
	for _, viewSchemaID := range knownViewSchemaIDs {
		if viewSchemaID != "" {
			knownViews[viewSchemaID] = struct{}{}
		}
	}
	expected, err := expectedRecordViews(surfaces, knownViews)
	if err != nil {
		return err
	}
	seenContributionIDs := map[string]struct{}{}
	seenViews := map[string]string{}
	seenSelectors := map[string]string{}

	for _, contribution := range contributions {
		for _, record := range contribution.Records {
			if len(record.RecordViewRoutes) == 0 {
				return fmt.Errorf("%w: record type %q has no live record/view route", ErrMissingRecordViewRoute, record.RecordType)
			}
			for _, contributed := range record.RecordViewRoutes {
				route, err := normalizeRecordViewRoute(contribution.SourceOwnerModule, record.RecordType, contributed)
				if err != nil {
					return err
				}
				if _, exists := seenContributionIDs[route.contributionID]; exists {
					return fmt.Errorf("%w: contribution id %q", ErrDuplicateRecordViewRoute, route.contributionID)
				}
				seenContributionIDs[route.contributionID] = struct{}{}
				if existing, exists := seenSelectors[route.selector]; exists {
					return fmt.Errorf("%w: selector %q is declared by %q and %q", ErrAmbiguousRecordViewRoute, route.selector, existing, route.contributionID)
				}
				seenSelectors[route.selector] = route.contributionID

				if _, exists := knownViews[route.viewSchemaID]; !exists {
					return fmt.Errorf("%w: %q", ErrUnknownRecordViewSchema, route.viewSchemaID)
				}
				expectedForRecord, expectedRecord := expected[route.recordType]
				if !expectedRecord {
					return fmt.Errorf("%w: record type %q", ErrUnexpectedRecordViewRoute, route.recordType)
				}
				if _, exists := expectedForRecord[route.viewSchemaID]; !exists {
					return fmt.Errorf("%w: record type %q view %q", ErrUnexpectedRecordViewRoute, route.recordType, route.viewSchemaID)
				}
				if existing, exists := seenViews[route.viewSchemaID]; exists {
					return fmt.Errorf("%w: view %q is declared by %q and %q", ErrDuplicateRecordViewRoute, route.viewSchemaID, existing, route.contributionID)
				}
				seenViews[route.viewSchemaID] = route.contributionID
			}
		}
	}

	missing := make([]string, 0)
	for recordType, expectedViews := range expected {
		for viewSchemaID := range expectedViews {
			if _, exists := seenViews[viewSchemaID]; !exists {
				missing = append(missing, recordType+":"+viewSchemaID)
			}
		}
	}
	if len(missing) != 0 {
		sort.Strings(missing)
		return fmt.Errorf("%w: %v", ErrMissingRecordViewRoute, missing)
	}
	return nil
}

func normalizeRecordViewRoute(
	owner SourceOwnerModule,
	recordType string,
	contributed RecordViewRouteContribution,
) (recordViewRoute, error) {
	contributionID := strings.TrimSpace(contributed.ContributionID)
	if contributionID == "" || strings.TrimSpace(recordType) == "" || owner == "" {
		return recordViewRoute{}, fmt.Errorf("%w: incomplete route contribution", ErrUnexpectedRecordViewRoute)
	}
	if len(contributed.ViewSchemaIDs) != 1 || strings.TrimSpace(contributed.ViewSchemaIDs[0]) == "" {
		return recordViewRoute{}, fmt.Errorf("%w: contribution %q must identify exactly one view", ErrAmbiguousRecordViewRoute, contributionID)
	}
	variantKind, variantValue := "", ""
	if contributed.Variant != nil {
		if contributed.Variant.Kind != "artifact_type" ||
			strings.TrimSpace(contributed.Variant.Value) == "" ||
			recordType != "artifact" {
			return recordViewRoute{}, fmt.Errorf("%w: contribution %q variant %#v", ErrUnsupportedRecordVariant, contributionID, contributed.Variant)
		}
		variantKind, variantValue = contributed.Variant.Kind, contributed.Variant.Value
	}
	return recordViewRoute{
		contributionID: contributionID,
		recordType:     recordType,
		selector:       recordType + "\x00" + variantKind + "\x00" + variantValue,
		viewSchemaID:   contributed.ViewSchemaIDs[0],
	}, nil
}

func expectedRecordViews(
	surfaces []RecordViewSurface,
	knownViews map[string]struct{},
) (map[string]map[string]struct{}, error) {
	expected := map[string]map[string]struct{}{}
	seenViews := map[string]struct{}{}
	for _, surface := range surfaces {
		if _, known := knownViews[surface.ViewSchemaID]; !known {
			return nil, fmt.Errorf("%w: %q", ErrUnknownRecordViewSchema, surface.ViewSchemaID)
		}
		if _, duplicate := seenViews[surface.ViewSchemaID]; duplicate {
			return nil, fmt.Errorf("%w: public surface %q", ErrDuplicateRecordViewRoute, surface.ViewSchemaID)
		}
		seenViews[surface.ViewSchemaID] = struct{}{}
		if len(surface.SourceRecordTypes) == 0 {
			return nil, fmt.Errorf("%w: public surface %q has no source record types", ErrUnexpectedRecordViewRoute, surface.ViewSchemaID)
		}
		for _, recordType := range surface.SourceRecordTypes {
			if strings.TrimSpace(recordType) == "" {
				return nil, fmt.Errorf("%w: public surface %q has an empty source record type", ErrUnexpectedRecordViewRoute, surface.ViewSchemaID)
			}
			if expected[recordType] == nil {
				expected[recordType] = map[string]struct{}{}
			}
			expected[recordType][surface.ViewSchemaID] = struct{}{}
		}
	}
	return expected, nil
}
