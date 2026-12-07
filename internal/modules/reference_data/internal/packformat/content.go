package packformat

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
	formatschema "github.com/JochiRaider/cartulary/referencepacks/format/schema"
	"golang.org/x/text/unicode/norm"
)

// ContentSource exposes only admitted members, never host paths. Each stream
// is consumed and closed before the next member is opened.
type ContentSource interface {
	Open(context.Context, string) (io.ReadCloser, error)
}
type LookupKey struct{ Kind, Value, Order string }
type ContentRow struct {
	ID, Shape string
	Canonical []byte
	Keys      []LookupKey
}

// ContentSink writes an unpublished index. Publication belongs to the owner
// coordinator; a validation or storage error discards the entire index.
type ContentSink interface {
	Append(context.Context, ContentRow) error
}

var contentShapes = loadContentShapes()

func loadContentShapes() map[string]*shape {
	result := map[string]*shape{}
	for _, p := range profiles {
		for _, stream := range payloadShapes[p.Shape].streams {
			result[p.Key+"/"+stream.kind] = compileProjection(p.Schemas[stream.kind])
		}
	}
	return result
}

type contentState struct {
	manifest     Manifest
	ids          map[string]bool
	aliases      map[string]bool
	replacements map[string]string
	emit         FindingSink
	previous     string
}

// ValidateContent is the complete content boundary for already admitted local
// release assets and restore. Live attempts interleave these checks with the
// other registry phases before starting any index writes.
func ValidateContent(ctx context.Context, m Manifest, source ContentSource, sink ContentSink) error {
	if IsGenericProfile(m.ProfileID) {
		return validateDataset(ctx, m, source, sink)
	}
	if err := validateContentSchema(ctx, m, source); err != nil {
		return err
	}
	if err := ValidateContentSemantics(ctx, m, source, nil); err != nil {
		return err
	}
	if err := validateRegistryCompatibility(ctx, m, source); err != nil {
		return err
	}
	if sink != nil {
		return ValidateContentSemantics(ctx, m, source, sink)
	}
	return nil
}

type contentPhase uint8

const (
	contentSemantics contentPhase = iota
	contentRegistry
)

// validateContentSchema is the content_schema check stopped at its first
// finding. Restore, reconciliation and built-in releases therefore reach the
// same verdict as live verification by construction.
func validateContentSchema(ctx context.Context, m Manifest, source ContentSource) error {
	return ContentSchemaFindings(ctx, m, source, firstFinding("content_schema_invalid"))
}

func ValidateContentSemantics(ctx context.Context, m Manifest, source ContentSource, sink ContentSink) error {
	if IsGenericProfile(m.ProfileID) {
		return validateDataset(ctx, m, source, sink)
	}
	return validateContentPhase(ctx, m, source, sink, contentSemantics, nil)
}

func validateRegistryCompatibility(ctx context.Context, m Manifest, source ContentSource) error {
	if !IsTypeRegistry(m.Key) {
		return nil
	}
	return validateContentPhase(ctx, m, source, nil, contentRegistry, nil)
}

// firstFinding turns a findings stream into a verdict: the first finding
// stops the scan with code.
func firstFinding(code string) FindingSink {
	return func(Finding) error { return fail(code) }
}

// Each pass streams one bounded row at a time through scanContentRows. Schema
// admission completes for every file before semantic traversal starts, so file
// or row order cannot choose between failures belonging to different checks.
// A later pass re-admits each row's shape before its semantic rules read it.
func validateContentPhase(ctx context.Context, m Manifest, source ContentSource, sink ContentSink, phase contentPhase, emit FindingSink) error {
	profile, members, err := contentMembers(m)
	if err != nil {
		return err
	}
	state := contentState{manifest: m, emit: emit, ids: map[string]bool{}, aliases: map[string]bool{}, replacements: map[string]string{}}
	for _, member := range members {
		stream, err := source.Open(ctx, member.file)
		if err != nil {
			return errStorage
		}
		state.previous = ""
		_, err = scanContentRows(ctx, stream, member, profile.MaxLineBytes, firstFinding("content_schema_invalid"), func(index int64, data []byte, entry map[string]any) error {
			return state.visit(ctx, member, index, data, entry, sink, phase)
		})
		if closeErr := stream.Close(); closeErr != nil {
			return errors.Join(errStorage, closeErr)
		}
		if err != nil {
			return err
		}
		if phase == contentSemantics && member.kind != "relationship" {
			if err := state.validateReplacements(member.path); err != nil {
				return err
			}
		}
	}
	if phase != contentRegistry {
		return nil
	}
	c := semanticChecks{path: "$.entries", emit: emit}
	contentRules[m.Key].complete(state.ids, m.Repository == nil, &c)
	if emit != nil {
		return c.err
	}
	return c.finish("type_registry_incompatible")
}

// The relationship ceiling is independently enforceable even when the
// current payload-byte bound makes a complete at-count fixture unreachable.
func admittedContentCount(kind string, count int64) bool {
	limit := entryLimit
	switch kind {
	case "object":
		limit = objectLimit
	case "relationship":
		limit = relationshipLimit
	}
	return count >= 0 && count <= int64(limit)
}

// visit applies one pass's rules to a schema-admitted row.
func (s *contentState) visit(ctx context.Context, member contentMember, index int64, data []byte, entry map[string]any, sink ContentSink, phase contentPhase) error {
	id := entry[member.idName].(string)
	check := &semanticChecks{path: member.path + "[" + strconv.FormatInt(index, 10) + "]", id: &id, emit: s.emit}
	if phase == contentRegistry {
		err := validateRegistryEntry(s.manifest.Key, entry, s.manifest.Repository == nil, check)
		s.ids[id] = true
		if err != nil && (s.emit == nil || check.err != nil || !check.invalid) {
			return err
		}
		return nil
	}
	row, err := s.row(entry, member.kind, check)
	if err != nil {
		if s.emit == nil || check.err != nil || !check.invalid {
			return err
		}
		return nil
	}
	row.Canonical = bytes.Clone(data)
	if sink != nil {
		if err := sink.Append(ctx, row); err != nil {
			return errStorage
		}
	}
	return nil
}
func multiline(value string) bool {
	return value != "" && utf8.RuneCountInString(value) <= 8192 && norm.NFC.IsNormalString(value) && trimIndicatorInput(value) == value && noControls(value, true)
}
func validExtensions(value any) bool {
	m, ok := formatschema.Object(value)
	return ok && len(m) == 0
}
func nullableText(value any, max int, multi bool) bool {
	if value == nil {
		return true
	}
	if multi {
		return multiline(value.(string))
	}
	return envelope.SingleLine(value.(string), max)
}
func unchanged(v string) string { return v }
func commonLine(v string) bool  { return envelope.SingleLine(v, 256) }
func httpsReference(v string) bool {
	out, ok := normalizeURL(v)
	return ok && out == v && strings.HasPrefix(v, "https://") && !strings.Contains(v, "#")
}
func dateValue(value any) (string, bool) {
	if value == nil {
		return "", true
	}
	v := value.(string)
	t, err := time.Parse("2006-01-02", v)
	return v, err == nil && t.Year() >= 1 && t.Format("2006-01-02") == v
}
func (s *contentState) row(m map[string]any, kind string, c *semanticChecks) (ContentRow, error) {
	c.require(nullableText(m["description"], 8192, true), ".description")
	c.require(validExtensions(m["extensions"]), ".extensions")
	previousRef := ""
	for i, value := range m["source_refs"].([]any) {
		ref := value.(map[string]any)
		index, ok := formatschema.Integer(ref["artifact_index"], 0, int64(len(s.manifest.Artifacts))-1)
		locator := ref["locator"].(string)
		order := strconv.FormatInt(index+100, 10) + "\x00" + locator
		path := ".source_refs[" + strconv.Itoa(i) + "]"
		c.require(ok, path+".artifact_index")
		c.require(envelope.SingleLine(locator, 1024), path+".locator")
		c.require(order > previousRef, path)
		previousRef = order
	}
	if kind == "relationship" {
		return s.relationship(m, c)
	}
	idName, replacementName := "entry_id", "replacement_entry_id"
	if kind == "object" {
		idName, replacementName = "object_id", "replacement_object_id"
	}
	id := m[idName].(string)
	c.require(id > s.previous && !s.ids[id], "."+idName)
	c.require(envelope.SingleLine(m["display_label"].(string), 256), ".display_label")
	s.previous = id
	s.ids[id] = true
	if replacement := m[replacementName]; replacement != nil {
		c.require(m["deprecated"].(bool), ".deprecated")
		c.require(replacement.(string) != id, "."+replacementName)
		// A malformed duplicate source has no unambiguous graph meaning. Keep
		// its first declaration for the independent bounded graph check.
		if _, exists := s.replacements[id]; !exists {
			s.replacements[id] = replacement.(string)
		}
	}
	// A profile without aliases still orders a rejected alias list, so the
	// findings name each malformed member.
	aliases, normalize := contentRules[s.manifest.Key].aliases, asciiLower
	if aliases != nil {
		normalize = aliases.key
	}
	c.require(aliases != nil || len(m["aliases"].([]any)) == 0, ".aliases")
	c.ordered(m["aliases"], ".aliases", normalize, commonLine)
	row := ContentRow{ID: id, Shape: kind, Keys: []LookupKey{}}
	for i, item := range m["aliases"].([]any) {
		alias := item.(string)
		key := normalize(alias)
		path := ".aliases[" + strconv.Itoa(i) + "]"
		if aliases != nil && aliases.lowerASCII {
			c.require(key == asciiLower(key) && isASCII(key), path)
		}
		c.require(!s.aliases[key], path)
		s.aliases[key] = true
		row.Keys = append(row.Keys, LookupKey{"alias", key, id})
	}
	if kind == "object" {
		previous := ""
		row.Keys = append(row.Keys, LookupKey{"object_id", id, id})
		// Reference tuples preserve source provenance. The external-ID index
		// is a set per object, independently of source name and source URL.
		externalKeys := make(map[string]struct{})
		for i, value := range m["external_refs"].([]any) {
			ref := value.(map[string]any)
			source, externalID := ref["source_name"].(string), ref["external_id"].(string)
			path := ".external_refs[" + strconv.Itoa(i) + "]"
			url := ""
			if ref["url"] != nil {
				url = ref["url"].(string)
				c.require(httpsReference(url), path+".url")
			}
			c.require(envelope.SingleLine(source, 256), path+".source_name")
			c.require(envelope.SingleLine(externalID, 256), path+".external_id")
			order := source + "\x00" + externalID + "\x00" + url
			c.require(order > previous, path)
			previous = order
			if _, exists := externalKeys[externalID]; !exists {
				row.Keys = append(row.Keys, LookupKey{"external_id", externalID, id})
				externalKeys[externalID] = struct{}{}
			}
		}
		return row, c.finish("content_semantic_invalid")
	}
	keys, err := validateProfileEntry(s.manifest.Key, m, c)
	row.Keys = append(row.Keys, keys...)
	return row, err
}

func (s *contentState) validateReplacements(path string) error {
	for start := range s.replacements {
		seen := map[string]bool{start: true}
		current := start
		count := 1
		for s.replacements[current] != "" {
			current = s.replacements[current]
			count++
			if count > 32 || seen[current] || !s.ids[current] {
				if s.emit == nil {
					return fail("content_semantic_invalid")
				}
				if err := s.emit(Finding{Path: path, EntryID: &start}); err != nil {
					return err
				}
				break
			}
			seen[current] = true
		}
	}
	return nil
}
func (s *contentState) relationship(m map[string]any, c *semanticChecks) (ContentRow, error) {
	typ, source, target, id := m["relationship_type"].(string), m["source_object_id"].(string), m["target_object_id"].(string), m["relationship_id"].(string)
	expected, err := relationshipID(s.manifest.ProfileID, typ, source, target, m["source_refs"])
	if err != nil {
		return ContentRow{}, err
	}
	order := typ + "\x00" + source + "\x00" + target + "\x00" + id
	c.require(id == expected, ".relationship_id")
	c.require(s.ids[source], ".source_object_id")
	c.require(s.ids[target], ".target_object_id")
	c.require(order > s.previous, "")
	s.previous = order
	return ContentRow{ID: id, Shape: "relationship", Keys: []LookupKey{}}, c.finish("content_semantic_invalid")
}

func validSID(value string) bool {
	if len(value) > 184 || !strings.HasPrefix(value, "S-1-") {
		return false
	}
	parts := strings.Split(value[4:], "-")
	if len(parts) < 2 || len(parts) > 16 {
		return false
	}
	for i, part := range parts {
		bits := 32
		if i == 0 {
			bits = 48
		}
		n, err := strconv.ParseUint(part, 10, bits)
		if err != nil || strconv.FormatUint(n, 10) != part {
			return false
		}
	}
	return true
}
func windowsPathLookup(value string) string {
	v := strings.ReplaceAll(norm.NFC.String(trimIndicatorInput(value)), "/", `\`)
	for strings.Contains(v, `\\`) {
		v = strings.ReplaceAll(v, `\\`, `\`)
	}
	return asciiLower(v)
}

// contextReader keeps cancellation active during bounded local stream reads.
type contextReader struct {
	ctx    context.Context
	source io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.source.Read(p)
}
