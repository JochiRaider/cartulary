package incidentbundles

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
)

type memberStaging interface {
	AllocateStream(context.Context, string, io.Reader, int64) (stagedobjects.SealedReference, error)
	OpenSealed(context.Context, string, stagedobjects.SealedReference) (io.ReadCloser, error)
}

// memberBudget is the byte and member allowance several member stores share.
type memberBudget struct{ bytes, members int64 }

// memberStore retains only sealed references. The existing staged-object scope
// owns all bytes, leases, cleanup and later transfer of publication ownership.
type memberStore struct {
	operationID string
	staging     memberStaging
	limits      Limits
	members     map[string]stagedobjects.SealedReference
	// index lists members in path order. A write clears it and the next
	// listing rebuilds it, so a store that has stopped growing sorts once.
	index          []incidentportability.Member
	total          int64
	sealed         bool
	pathPrefix     string
	sharedBudget   *memberBudget
	remainingItems *int
	// reads observes member opens by store class and phase for the transfer
	// evidence recorder. Production composition installs none.
	reads      MemberReadObserver
	class      string
	finalPhase atomic.Bool
}

// MemberReadObserver receives one event per member open: the import operation,
// the store ("bundle", "rewritten" or "prepared", or "payload" for an
// admitted opaque payload streamed from its sealed bundle member), the phase
// ("preparation", or "final_transaction" once the cross-owner protocol has
// started) and the opened member's path.
type MemberReadObserver func(operationID, store, phase, path string)

func (s *memberStore) observeReads(class string, observer MemberReadObserver) {
	s.class, s.reads = class, observer
}

// enterFinalTransaction marks the start of the cross-owner final-commit
// protocol; later opens are reported in the final_transaction phase.
func (s *memberStore) enterFinalTransaction() { s.finalPhase.Store(true) }

// VerifiesSealedContent reports that opened streams are verified against the
// immutable staged seal, so readers need not hash them again.
func (s *memberStore) VerifiesSealedContent() bool {
	verifier, ok := s.staging.(interface{ VerifiesSealedContent() bool })
	return ok && verifier.VerifiesSealedContent()
}

func newMemberStore(operationID string, staging memberStaging, limits Limits) (*memberStore, error) {
	if operationID == "" || staging == nil {
		return nil, stagedobjects.ErrScopeDenied
	}
	return &memberStore{operationID: operationID, staging: staging, limits: limits, members: map[string]stagedobjects.SealedReference{}}, nil
}
func (s *memberStore) WriteMember(ctx context.Context, path string, source io.Reader) (incidentportability.Member, error) {
	if s.sealed {
		return incidentportability.Member{}, stagedobjects.ErrScopeDenied
	}
	if !safeBundlePath(path) {
		return incidentportability.Member{}, &verificationError{ReasonCode: "invalid_member_path"}
	}
	if s.pathPrefix != "" && !strings.HasPrefix(path, s.pathPrefix) {
		return incidentportability.Member{}, stagedobjects.ErrScopeDenied
	}
	if _, exists := s.members[path]; exists {
		return incidentportability.Member{}, &verificationError{ReasonCode: "malformed_manifest"}
	}
	if err := checkMemberCount(len(s.members)+1, s.limits); err != nil {
		return incidentportability.Member{}, err
	}
	if s.remainingItems != nil && *s.remainingItems <= 0 {
		return incidentportability.Member{}, ErrPortabilityLimit
	}
	remaining := s.limits.IncidentBundles.MaxExtractedBytes - s.total
	if s.sharedBudget != nil {
		if s.sharedBudget.members <= 0 {
			return incidentportability.Member{}, &verificationError{ReasonCode: "archive_member_count_exceeded"}
		}
		remaining = min(remaining, s.sharedBudget.bytes)
	}
	if remaining < 0 {
		return incidentportability.Member{}, &verificationError{ReasonCode: "archive_extracted_bytes_exceeded"}
	}
	// A zero-byte member is legal even at the exact cumulative ceiling. A probe
	// still runs through staging, but no nonempty object can enter the catalog.
	ref, err := s.staging.AllocateStream(ctx, s.operationID, source, max(remaining, 1))
	if err != nil {
		var failure *stagedobjects.Failure
		if errors.As(err, &failure) && failure.SafeCode == "member_bytes_exceeded" {
			return incidentportability.Member{}, &verificationError{ReasonCode: "archive_extracted_bytes_exceeded"}
		}
		return incidentportability.Member{}, err
	}
	if ref.ByteSize > remaining {
		return incidentportability.Member{}, &verificationError{ReasonCode: "archive_extracted_bytes_exceeded"}
	}
	s.members[path] = ref
	s.index = nil
	s.total += ref.ByteSize
	if s.remainingItems != nil {
		(*s.remainingItems)--
	}
	if s.sharedBudget != nil {
		s.sharedBudget.bytes -= ref.ByteSize
		s.sharedBudget.members--
	}
	return incidentportability.Member{Path: path, ByteSize: ref.ByteSize, SHA256: ref.SHA256}, nil
}
func (s *memberStore) Members() []incidentportability.Member {
	if s.index == nil {
		s.index = make([]incidentportability.Member, 0, len(s.members))
		for path, ref := range s.members {
			s.index = append(s.index, incidentportability.Member{Path: path, ByteSize: ref.ByteSize, SHA256: ref.SHA256})
		}
		slices.SortFunc(s.index, func(a, b incidentportability.Member) int { return strings.Compare(a.Path, b.Path) })
	}
	return slices.Clone(s.index)
}
func (s *memberStore) OpenMember(ctx context.Context, path string) (io.ReadCloser, incidentportability.Member, error) {
	ref, ok := s.members[path]
	if !ok {
		return nil, incidentportability.Member{}, &verificationError{ReasonCode: "missing_required_file"}
	}
	if s.reads != nil {
		phase := "preparation"
		if s.finalPhase.Load() {
			phase = "final_transaction"
		}
		s.reads(s.operationID, s.class, phase, path)
	}
	source, err := s.staging.OpenSealed(ctx, s.operationID, ref)
	return source, incidentportability.Member{Path: path, ByteSize: ref.ByteSize, SHA256: ref.SHA256}, err
}
func (s *memberStore) Seal() { s.sealed = true }

// Member returns one staged member's sealed descriptor.
func (s *memberStore) Member(path string) (incidentportability.Member, bool) {
	ref, ok := s.members[path]
	if !ok {
		return incidentportability.Member{}, false
	}
	return incidentportability.Member{Path: path, ByteSize: ref.ByteSize, SHA256: ref.SHA256}, true
}

// openPayload streams one admitted opaque payload. Opens are observed as
// "payload" reads, never as row reads of the bundle (Core 01 REQ-01-641).
func (s *memberStore) openPayload(ctx context.Context, expected incidentportability.Member) (io.ReadCloser, error) {
	ref, ok := s.members[expected.Path]
	if !ok || ref.ByteSize != expected.ByteSize || ref.SHA256 != expected.SHA256 {
		return nil, incidentportability.ErrPayloadNotAdmitted
	}
	if s.reads != nil {
		phase := "preparation"
		if s.finalPhase.Load() {
			phase = "final_transaction"
		}
		s.reads(s.operationID, "payload", phase, expected.Path)
	}
	return s.staging.OpenSealed(ctx, s.operationID, ref)
}

// readControl materializes one control member through the shared bounded
// reader and reports its failure as this module's verdict. Only control
// catalogs may be materialized; bulk callers receive readers.
func readControl(ctx context.Context, members incidentportability.MemberReader, path string) ([]byte, error) {
	raw, err := incidentportability.ReadControl(ctx, members, path, incidentportability.MaxControlMemberBytes)
	if err != nil {
		return nil, verificationErrorFromPort(err)
	}
	return raw, nil
}

var _ incidentportability.MemberReader = (*memberStore)(nil)
var _ incidentportability.MemberWriter = (*memberStore)(nil)
