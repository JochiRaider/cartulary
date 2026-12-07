package referenceassembly

import (
	"regexp"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
	"github.com/google/uuid"
)

// The layout of the two Reference Pack roots. Every namespace beneath them is
// declared here, and every name in a namespace is formatted and parsed here.
// The module sees only opaque references. The namespaces are exported for the
// fixtures that seed or inspect the roots.
var (
	// StagingNamespace holds staged operator inputs, in the temporary root.
	StagingNamespace = rootedfs.MustParseReference("reference-packs/imports")
	// WorkspaceNamespace holds private verification scratch, in the temporary
	// root. One directory per workspace.
	WorkspaceNamespace = rootedfs.MustParseReference("reference-packs/verification")
	// PublishedNamespace holds retained objects, in the published root.
	PublishedNamespace = rootedfs.MustParseReference("reference-packs/objects")
)

func child(parent rootedfs.Reference, name string) rootedfs.Reference {
	return rootedfs.MustParseReference(parent.String() + "/" + name)
}

// newStagedInput names a new staged operator input.
func newStagedInput() rootedfs.Reference { return child(StagingNamespace, uuid.NewString()+".bundle") }

// newWorkspaceDirectory names a new verification workspace.
func newWorkspaceDirectory() rootedfs.Reference { return child(WorkspaceNamespace, uuid.NewString()) }

// newPublishedObject names a new retained object: the SHA-256 of its bytes
// and a token. The token makes each physical object unique, so the cleanup of
// one rolled-back publication cannot delete another operation's publication
// of the same bytes.
func newPublishedObject(digest string) rootedfs.Reference {
	return child(PublishedNamespace, digest+"-"+uuid.NewString())
}

var publishedObjectName = regexp.MustCompile(`^([a-f0-9]{64})-([a-f0-9-]{36})$`)

// parsePublishedObject returns the digest that a retained object's reference
// names. It accepts exactly the references that newPublishedObject produces:
// collection and restore both refuse every other name.
func parsePublishedObject(reference string) (digest string, ok bool) {
	name, ok := strings.CutPrefix(reference, PublishedNamespace.String()+"/")
	if !ok {
		return "", false
	}
	match := publishedObjectName.FindStringSubmatch(name)
	if match == nil {
		return "", false
	}
	token, err := uuid.Parse(match[2])
	if err != nil || token == uuid.Nil || token.String() != match[2] {
		return "", false
	}
	return match[1], true
}
