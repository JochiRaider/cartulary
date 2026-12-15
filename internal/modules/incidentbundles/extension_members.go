package incidentbundles

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"sort"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/google/uuid"
)

// Catalogs are bounded control data. Every bulk byte remains in a separately
// sealed member governed by the archive owner's cumulative resource limits.
type extensionMemberCatalog struct {
	SchemaID        string                       `json:"schema_id"`
	ProfileID       string                       `json:"profile_id"`
	ContractMajor   int                          `json:"contract_major"`
	StateVersion    int                          `json:"state_version"`
	ContentSchemaID string                       `json:"content_schema_id"`
	Members         []incidentportability.Member `json:"members"`
}

type admittedExtensionCatalog struct {
	extensionMemberCatalog
	bound    *incidentportability.BoundMembers
	byteSize int64
	sha256   string
}

func extensionCatalogPath(profileID string) string {
	return "ext/extensions/" + profileID + "/catalog.json"
}
func extensionMemberPrefix(profileID string) string {
	return "ext/extensions/" + profileID + "/members/"
}

// encodeExtensionCatalog admits a catalog of at most maxMembers members, the
// configured limits.archives.max_members.
func encodeExtensionCatalog(catalog extensionMemberCatalog, maxMembers int64) ([]byte, error) {
	if !validExtensionCatalog(catalog, maxMembers) {
		return nil, ErrPortabilityPayload
	}
	return canonicaljson.MarshalExtension(catalog)
}

func validExtensionCatalog(c extensionMemberCatalog, maxMembers int64) bool {
	if c.SchemaID != extensionMemberCatalogSchema || !validExtensionProfileID(c.ProfileID) || c.ContractMajor < 1 || c.ContractMajor > math.MaxInt32 || c.StateVersion < 1 || c.StateVersion > 2147483647 || c.ContentSchemaID == "" || len(c.ContentSchemaID) > 160 || len(c.Members) == 0 || int64(len(c.Members)) > maxMembers {
		return false
	}
	previous := ""
	for _, member := range c.Members {
		if !safeBundlePath(member.Path) || !strings.HasPrefix(member.Path, extensionMemberPrefix(c.ProfileID)) || member.Path <= previous || member.ByteSize < 0 || !isLowerHexSHA256(member.SHA256) {
			return false
		}
		previous = member.Path
	}
	return true
}

func validExtensionProfileID(id string) bool {
	if len(id) < 1 || len(id) > 64 || id[0] < 'a' || id[0] > 'z' {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

// The shared owner owns the manifest and records what the participant actually
// emitted. A participant cannot overwrite Core data or another profile's files.
type extensionMemberWriter struct {
	destination  incidentportability.MemberWriter
	profileID    string
	paths        map[string]incidentportability.Member
	closed       bool
	maximumItems int
	// maximumMembers is the configured limits.archives.max_members.
	maximumMembers int64
}

func (w *extensionMemberWriter) WriteMember(ctx context.Context, path string, source io.Reader) (incidentportability.Member, error) {
	if w.closed || !safeBundlePath(path) || !strings.HasPrefix(path, extensionMemberPrefix(w.profileID)) {
		return incidentportability.Member{}, ErrPortabilityPayload
	}
	if len(w.paths) >= w.maximumItems {
		return incidentportability.Member{}, ErrPortabilityLimit
	}
	if int64(len(w.paths)) >= w.maximumMembers {
		return incidentportability.Member{}, ErrPortabilityPayload
	}
	if _, duplicate := w.paths[path]; duplicate {
		return incidentportability.Member{}, ErrPortabilityPayload
	}
	member, err := w.destination.WriteMember(ctx, path, source)
	if err != nil {
		return incidentportability.Member{}, err
	}
	if member.Path != path || member.ByteSize < 0 || !isLowerHexSHA256(member.SHA256) {
		return incidentportability.Member{}, errors.New("incident bundle member store returned an invalid member")
	}
	w.paths[path] = member
	return member, nil
}
func (w *extensionMemberWriter) members() []incidentportability.Member {
	result := make([]incidentportability.Member, 0, len(w.paths))
	for _, member := range w.paths {
		result = append(result, member)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Path < result[j].Path })
	return result
}

func decodeExtensionCatalogs(ctx context.Context, source incidentportability.MemberReader, maxMembers int64) ([]admittedExtensionCatalog, error) {
	members := map[string]incidentportability.Member{}
	paths := []string{}
	for _, member := range source.Members() {
		if !strings.HasPrefix(member.Path, "ext/extensions/") {
			continue
		}
		if _, duplicate := members[member.Path]; duplicate {
			return nil, ErrPortabilityPayload
		}
		members[member.Path] = member
		parts := strings.Split(member.Path, "/")
		if len(parts) == 4 && parts[3] == "catalog.json" {
			paths = append(paths, member.Path)
		}
	}
	sort.Strings(paths)
	result := make([]admittedExtensionCatalog, 0, len(paths))
	var total int64
	claimed := map[string]bool{}
	for _, path := range paths {
		descriptor := members[path]
		if descriptor.ByteSize < 0 || descriptor.ByteSize > incidentportability.MaxControlMemberBytes-total {
			return nil, ErrPortabilityLimit
		}
		total += descriptor.ByteSize
		raw, err := incidentportability.ReadControl(ctx, source, path, incidentportability.MaxControlMemberBytes)
		if err != nil {
			// A catalog over the control bound or unlike its descriptor is a
			// payload verdict; a staged-store or context error is a fault.
			var verification *incidentportability.VerificationFailure
			if errors.As(err, &verification) {
				return nil, ErrPortabilityPayload
			}
			return nil, err
		}
		if _, err := canonicaljson.DecodeExtension(raw); err != nil {
			return nil, ErrPortabilityPayload
		}
		var catalog extensionMemberCatalog
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&catalog); err != nil || path != extensionCatalogPath(catalog.ProfileID) {
			return nil, ErrPortabilityPayload
		}
		// Struct decoding accepts case aliases and turns missing/null scalar
		// members into zero values. Bind the complete admitted schema back to
		// the original canonical bytes before any participant sees the catalog.
		encoded, err := encodeExtensionCatalog(catalog, maxMembers)
		if err != nil || !bytes.Equal(raw, encoded) {
			return nil, ErrPortabilityPayload
		}
		claimed[path] = true
		ownedPaths := make([]string, 0, len(catalog.Members))
		for _, member := range catalog.Members {
			actual, exists := members[member.Path]
			if !exists || actual != member || claimed[member.Path] {
				return nil, ErrPortabilityPayload
			}
			claimed[member.Path] = true
			ownedPaths = append(ownedPaths, member.Path)
		}
		bound, err := incidentportability.BindMembers(source, ownedPaths)
		if err != nil {
			return nil, ErrPortabilityPayload
		}
		result = append(result, admittedExtensionCatalog{extensionMemberCatalog: catalog, bound: bound, byteSize: descriptor.ByteSize, sha256: hashHex(raw)})
	}
	if len(claimed) != len(members) {
		return nil, ErrPortabilityPayload
	}
	return result, nil
}

type actorReferenceSet struct{ ids map[string]struct{} }

func newActorReferenceSet() *actorReferenceSet { return &actorReferenceSet{ids: map[string]struct{}{}} }
func (s *actorReferenceSet) RecordActorReference(id uuid.UUID) error {
	if s == nil || id == uuid.Nil {
		return actorReferenceFailure()
	}
	if _, exists := s.ids[id.String()]; exists {
		return nil
	}
	if int64(len(s.ids)) >= incidentportability.MaxControlMemberBytes/36 {
		return ErrPortabilityLimit
	}
	s.ids[id.String()] = struct{}{}
	return nil
}
