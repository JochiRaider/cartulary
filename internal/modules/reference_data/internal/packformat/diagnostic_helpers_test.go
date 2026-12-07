package packformat

import (
	"context"
	"errors"
	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
	"github.com/JochiRaider/cartulary/referencepacks/format/schema"
	"io"
	"time"
)

// rangeFailure is the verdict of runDiagnosticRange: the failure of the winning
// check together with that check's complete diagnostic summary.
type rangeFailure struct {
	*Failure
	Summary *ValidationSummary
}

func (e *rangeFailure) Unwrap() error { return e.Failure }

// runDiagnosticRange runs one complete contiguous registry range and keeps the
// winning check's full diagnostic summary. Production admission reaches the
// same programs through the format library's boolean runner or RunChecks;
// tests use this runner to observe the summary of each rank.
func runDiagnosticRange(ctx context.Context, first, last string, scratch DiagnosticScratch, program map[string]CheckFunc) error {
	selected := []Check{}
	active := false
	for _, check := range checks {
		if check.ID == first {
			active = true
		}
		if active {
			selected = append(selected, check)
		}
		if check.ID == last && active {
			active = false
			break
		}
	}
	if active || len(selected) == 0 || selected[len(selected)-1].ID != last || len(selected) != len(program) {
		return errors.New("reference pack: incomplete check range")
	}
	for _, check := range selected {
		if program[check.ID] == nil {
			return errors.New("reference pack: missing range check")
		}
	}
	for _, check := range selected {
		if err := ctx.Err(); err != nil {
			return err
		}
		summary, err := checkSummary(ctx, check.ID, scratch, program[check.ID])
		if err != nil {
			return err
		}
		if summary.Result == "failed" {
			return &rangeFailure{Failure: &Failure{Code: check.Code, CheckID: check.ID}, Summary: summary}
		}
	}
	return nil
}

// Test composition uses the production registry and check builders.
func extractWithDiagnostics(ctx context.Context, source io.ReaderAt, size int64, limits ArchiveLimits, destination Destination, scratch DiagnosticScratch) (Inventory, error) {
	program, extract, err := ArchiveChecks(ctx, source, size, limits)
	if err != nil {
		return nil, err
	}
	if err := runDiagnosticRange(ctx, "container_format", "archive_member_type", scratch, program); err != nil {
		return nil, err
	}
	return extract(destination)
}

// decodeManifestWithDiagnostics uses the same admission rules as every
// retained/built-in reader. Only the execution boundary needs the complete
// winning-check diagnostic stream and its confined external merge workspace.
func decodeManifestWithDiagnostics(ctx context.Context, data []byte, operator bool, scratch DiagnosticScratch) (Manifest, error) {
	program, result := ManifestChecks(data, int64(len(data)), operator)
	if err := runDiagnosticRange(ctx, "manifest_encoding", "manifest_canonical", scratch, program); err != nil {
		return Manifest{}, err
	}
	return result(), nil
}

// Hint shape admission is separate from canonical bytes, matching the registry.
func decodeHintWithDiagnostics(ctx context.Context, data []byte, scratch DiagnosticScratch) (string, error) {
	program, result := HintChecks(data, int64(len(data)))
	if err := runDiagnosticRange(ctx, "bundle_shape", "bundle_canonical", scratch, program); err != nil {
		return "", err
	}
	return result(), nil
}

// contentSchemaSummary enumerates the schema check across every bounded row.
// Schema evaluation and ordinary admission share shape.walk. No semantic,
// licensing, dependency or compatibility check executes in this pass.
func contentSchemaSummary(ctx context.Context, m Manifest, source ContentSource, scratch DiagnosticScratch) (*ValidationSummary, error) {
	return checkSummary(ctx, "content_schema", scratch, func(ctx context.Context, emit FindingSink) error {
		return ContentSchemaFindings(ctx, m, source, emit)
	})
}

// verifyDependencies executes all three dependency ranks before registry
// compatibility or indexing. Reachable state is already retained trusted
// content; hostile candidate declarations never supply recursive manifests.
func verifyDependencies(ctx context.Context, candidate Manifest, resolve DependencyResolver, scratch DiagnosticScratch) error {
	program, err := DependencyChecks(candidate, resolve)
	if err != nil {
		return err
	}
	return runDiagnosticRange(ctx, "dependencies", "conflicts", scratch, program)
}

// Schema diagnostics enumerate files in canonical path order. Dynamic member
// names are always represented by the declared unknown-member segment; the
// metadata ordinal names the bounded sorted input without echoing hostile paths.
func trustSchemaSummary(ctx context.Context, files map[string][]byte, scratch DiagnosticScratch) (*ValidationSummary, error) {
	return checkSummary(ctx, "tuf_schema", scratch, func(ctx context.Context, emit FindingSink) error {
		return fixtureTrustSchemaFindings(ctx, files, emit)
	})
}

func verifyTrustWithDiagnostics(ctx context.Context, metadataFiles map[string][]byte, inventory Inventory, repository string, at time.Time, snapshot TrustSnapshot, scratch DiagnosticScratch) (TrustProposal, error) {
	program, result := TrustChecks(metadataFiles, inventory, repository, at, snapshot)
	if err := runDiagnosticRange(ctx, "tuf_schema", "target_hash", scratch, program); err != nil {
		return TrustProposal{}, err
	}
	return result(), nil
}

func compileShape(value map[string]any, ancestors map[string]bool) *shape {
	raw, err := canonicaljson.Marshal(value)
	if err != nil {
		panic(err)
	}
	resources := projectionResources()
	resources["inline.schema.json"] = raw
	return &shape{schema.Compile(resources, fixedShapeLimits, "inline.schema.json")}
}
