package incidentbundles

import (
	"context"
	"errors"
	"io"
	"sync/atomic"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

// errBundleMemberRetired is an internal failure: a bundle member was read after
// its reader retired, by a participant after its preparation returned or by
// the import after its final transaction began. Core 01 REQ-01-641 forbids
// reopening a bundle member in steps 7 through 9.
var errBundleMemberRetired = errors.New("incident bundle member read after preparation")

// retiringMembers is a view of bundle members that can be retired once. The
// orchestrator gives each participant one over its declared members and
// retires it as soon as the participant's preparation returns; the import
// reads the bundle through one it retires when the final transaction begins.
// Either way the final transaction cannot reopen a bundle member.
type retiringMembers struct {
	source  incidentportability.MemberReader
	retired atomic.Bool
}

func newRetiringMembers(source incidentportability.MemberReader) *retiringMembers {
	return &retiringMembers{source: source}
}

func (m *retiringMembers) retire() { m.retired.Store(true) }

func (m *retiringMembers) Members() []incidentportability.Member { return m.source.Members() }

func (m *retiringMembers) Member(path string) (incidentportability.Member, bool) {
	return m.source.Member(path)
}

func (m *retiringMembers) OpenMember(ctx context.Context, path string) (io.ReadCloser, incidentportability.Member, error) {
	if m.retired.Load() {
		return nil, incidentportability.Member{}, errBundleMemberRetired
	}
	return m.source.OpenMember(ctx, path)
}

func (m *retiringMembers) VerifiesSealedContent() bool {
	verifier, ok := m.source.(incidentportability.SealVerifiedReader)
	return ok && verifier.VerifiesSealedContent()
}
