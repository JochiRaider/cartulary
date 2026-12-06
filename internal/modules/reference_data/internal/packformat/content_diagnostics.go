package packformat

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"strconv"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
	"github.com/JochiRaider/cartulary/referencepacks/format/dataset"
)

// ContentSemanticsFindings visits every admitted row even after a semantic
// failure. It emits no source values and never starts index construction.
func ContentSemanticsFindings(ctx context.Context, m Manifest, source ContentSource, emit FindingSink) error {
	if m.ProfileID == dataset.ProfileID {
		expected, err := datasetExpected(m)
		if err != nil {
			return err
		}
		return datasetError(dataset.SemanticsFindings(ctx, source, expected, datasetFindings(emit)))
	}
	if emit == nil {
		return errors.New("reference pack: missing semantic findings sink")
	}
	return validateContentPhase(ctx, m, source, nil, contentSemantics, emit)
}

func RegistryCompatibilityFindings(ctx context.Context, m Manifest, source ContentSource, emit FindingSink) error {
	if emit == nil {
		return errors.New("reference pack: missing registry findings sink")
	}
	if !IsTypeRegistry(m.Key) {
		return nil
	}
	return validateContentPhase(ctx, m, source, nil, contentRegistry, emit)
}

func ContentSchemaFindings(ctx context.Context, m Manifest, source ContentSource, emit FindingSink) error {
	if m.ProfileID == dataset.ProfileID {
		expected, err := datasetExpected(m)
		if err != nil {
			return err
		}
		return datasetError(dataset.StructureFindings(ctx, source, expected, datasetFindings(emit)))
	}
	if source == nil || emit == nil {
		return errors.New("reference pack: incomplete content schema check")
	}
	profile, members, err := contentMembers(m)
	if err != nil {
		return err
	}
	for _, member := range members {
		reader, err := source.Open(ctx, member.file)
		if err != nil {
			return errStorage
		}
		boundedStop, scanErr := scanContentRows(ctx, reader, member, profile.MaxLineBytes, emit, nil)
		if closeErr := reader.Close(); closeErr != nil {
			return errors.Join(errStorage, closeErr)
		}
		if scanErr != nil {
			return scanErr
		}
		if boundedStop {
			break
		}
	}
	return nil
}

// contentStream is one payload member of a content shape, in the order every
// pass reads it. findingID names the row field that findings report as the
// entry ID; relationship findings carry none.
type contentStream struct {
	kind, file, path, idName, findingID string
}

var contentStreams = map[string][]contentStream{
	"entries": {{kind: "entry", file: "payload/entries.ndjson", path: "$.entries", idName: "entry_id", findingID: "entry_id"}},
	"objects_relationships": {
		{kind: "object", file: "payload/objects.ndjson", path: "$.objects", idName: "object_id", findingID: "object_id"},
		{kind: "relationship", file: "payload/relationships.ndjson", path: "$.relationships", idName: "relationship_id"},
	},
}

type contentMember struct {
	contentStream
	shape    *shape
	expected int64
}

// contentMembers binds the streams of a manifest's profile to their compiled
// row shapes and declared counts. The manifest schema ties each count to the
// summary kind and the contract check ties that kind to the profile shape, so
// on an admitted manifest neither error is reachable. Both are implementation
// faults, never content verdicts.
func contentMembers(m Manifest) (Profile, []contentMember, error) {
	profile, ok := profiles[m.Key]
	if !ok || profile.Shape == "dataset" {
		return Profile{}, nil, errors.New("reference pack: content check lacks an admitted profile")
	}
	counts := map[string]*int64{"entry": m.Summary.Entries, "object": m.Summary.Objects, "relationship": m.Summary.Relationships}
	members := []contentMember{}
	for _, stream := range contentStreams[profile.Shape] {
		expected := counts[stream.kind]
		if expected == nil || !admittedContentCount(stream.kind, *expected) {
			return Profile{}, nil, errors.New("reference pack: content check lacks an admitted count")
		}
		members = append(members, contentMember{stream, contentShapes[m.Key+"/"+stream.kind], *expected})
	}
	return profile, members, nil
}

// scanContentRows is the one reader of a content stream. It enforces the line
// bound, the declared count, strict JSON, safe integers, the closed row shape
// and canonical bytes, and reports every failure through emit. visit, when
// set, receives each row that passed all of them. A true result is a bounded
// stop: the caller reads no later stream.
func scanContentRows(ctx context.Context, source io.Reader, member contentMember, maxLineBytes int, emit FindingSink, visit func(index int64, data []byte, row map[string]any) error) (bool, error) {
	reader := bufio.NewReaderSize(contextReader{ctx, source}, maxLineBytes)
	count := int64(0)
	for {
		line, err := reader.ReadSlice('\n')
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if errors.Is(err, io.EOF) && len(line) == 0 {
			break
		}
		rowPath := member.path + "[" + strconv.FormatInt(count, 10) + "]"
		if errors.Is(err, bufio.ErrBufferFull) {
			// The full buffer has no LF: even an immediately following LF would
			// exceed the inclusive line bound. Stop without reading that byte.
			return true, emit(LimitFinding(rowPath, "max_line_bytes", int64(maxLineBytes), int64(maxLineBytes+1)))
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return false, errStorage
		}
		count++
		if count > member.expected {
			want, actual := strconv.FormatInt(member.expected, 10), strconv.FormatInt(count, 10)
			return true, emit(Finding{Path: member.path, Details: SafeDetails{ExpectedToken: &want, ActualToken: &actual}})
		}
		terminated := err == nil
		data := line
		if terminated {
			data = line[:len(line)-1]
		}
		admitted := true
		value, decodeErr := canonicaljson.DecodeStrict(data)
		if decodeErr != nil {
			admitted = false
			if err := emit(Finding{Path: rowPath}); err != nil {
				return false, err
			}
		} else {
			var entryID *string
			if object, ok := value.(map[string]any); ok && member.findingID != "" {
				if id, ok := object[member.findingID].(string); ok && len(id) <= 512 && singleLine(id, 512) {
					if rule := member.shape.property(member.findingID); rule != nil && rule.matches(id) {
						entryID = &id
					}
				}
			}
			rowEmit := func(f Finding) error { admitted = false; f.EntryID = entryID; return emit(f) }
			if !validPackNumbers(value) {
				if err := rowEmit(Finding{Path: rowPath}); err != nil {
					return false, err
				}
			}
			if err := member.shape.walk(value, rowPath, rowEmit); err != nil {
				return false, err
			}
			canonical, canonicalErr := canonicaljson.Marshal(value)
			if !terminated || canonicalErr != nil || !bytes.Equal(canonical, data) {
				want, actual := "canonical", "noncanonical"
				if err := rowEmit(Finding{Path: rowPath, Details: SafeDetails{ExpectedToken: &want, ActualToken: &actual}}); err != nil {
					return false, err
				}
			}
		}
		if admitted && visit != nil {
			if err := visit(count-1, data, value.(map[string]any)); err != nil {
				return false, err
			}
		}
		if !terminated {
			break
		}
	}
	if count != member.expected {
		want, actual := strconv.FormatInt(member.expected, 10), strconv.FormatInt(count, 10)
		return false, emit(Finding{Path: member.path, Details: SafeDetails{ExpectedToken: &want, ActualToken: &actual}})
	}
	return false, nil
}
