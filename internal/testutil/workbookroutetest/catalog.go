package workbookroutetest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

// CreateWorkbookRow admits the caller's bytes as platform body admission does
// (Core 01 REQ-01-715) and passes the members to the registered production
// decoder. The catalog, command and payload are explicit; member admission and
// outcomes remain owner-owned.
func CreateWorkbookRow(catalog *workbook.WorkbookContributionCatalog, ctx context.Context, command workbook.CreateCommand, payload io.Reader) (workbook.MutationOutcome, error) {
	if catalog == nil {
		return workbook.MutationOutcome{}, fmt.Errorf("workbook contribution catalog is required")
	}
	provider, ok := catalog.CreateFor(command.ViewSchemaID)
	if !ok {
		return workbook.MutationOutcome{}, fmt.Errorf("create provider missing for %q", command.ViewSchemaID)
	}
	members, err := admitPayload(payload)
	if err != nil {
		return workbook.MutationOutcome{}, err
	}
	operation, failure, err := provider.DecodeCreate(members)
	if err != nil {
		return workbook.MutationOutcome{}, err
	}
	if failure != nil {
		return workbook.RejectedMutation(failure), nil
	}
	return operation.Execute(ctx, command)
}

// PatchWorkbookRow uses the authoritative record type supplied by the caller.
func PatchWorkbookRow(catalog *workbook.WorkbookContributionCatalog, ctx context.Context, command workbook.PatchCommand, payload io.Reader) (workbook.MutationOutcome, error) {
	if catalog == nil {
		return workbook.MutationOutcome{}, fmt.Errorf("workbook contribution catalog is required")
	}
	provider, ok := catalog.PatchFor(command.AuthoritativeRecordType)
	if !ok {
		return workbook.MutationOutcome{}, fmt.Errorf("patch provider missing for %q", command.AuthoritativeRecordType)
	}
	members, err := admitPayload(payload)
	if err != nil {
		return workbook.MutationOutcome{}, err
	}
	operation, failure, err := provider.DecodePatch(members)
	if err != nil {
		return workbook.MutationOutcome{}, err
	}
	if failure != nil {
		return workbook.RejectedMutation(failure), nil
	}
	return operation.Execute(ctx, command)
}

// admitPayload decodes a fixture body as platform body admission does for the
// Workbook row operations, which declare no bound and no strict Unicode. A
// body that is not one object is a fixture error: framing is platform
// admission's to test.
func admitPayload(payload io.Reader) (map[string]json.RawMessage, error) {
	members, err := strictjson.DecodeObject(payload)
	if err != nil {
		return nil, fmt.Errorf("workbook fixture body is not one JSON object: %w", err)
	}
	return members, nil
}
