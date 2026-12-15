package incidentportabilityassembly

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

// The incident-bundle namespaces. This file is the only place that writes or
// reads their keys: published archives in the export root and staged uploads
// in the temporary root.
var (
	publishedNamespace = rootedfs.MustParseReference("incident-bundles")
	stagedNamespace    = rootedfs.MustParseReference("incident-bundles/imports")
)

// unfinishedWrite is the name rootedfs gives a write until it completes.
var unfinishedWrite = regexp.MustCompile(`^\.cartulary-tmp-[a-f0-9]{32}$`)

const (
	publishedSuffix = ".zip"
	stagedSuffix    = ".bundle"
)

func publishedKey(bundleID uuid.UUID) string {
	return publishedNamespace.String() + "/" + bundleID.String() + publishedSuffix
}

func stagedKey(uploadID uuid.UUID) string {
	return stagedNamespace.String() + "/" + uploadID.String() + stagedSuffix
}

// parsePublishedKey returns the bundle a published key names.
func parsePublishedKey(key string) (uuid.UUID, bool) {
	return parseKey(key, publishedNamespace, publishedSuffix)
}

func parseKey(key string, namespace rootedfs.Reference, suffix string) (uuid.UUID, bool) {
	name, inNamespace := strings.CutPrefix(key, namespace.String()+"/")
	token, suffixed := strings.CutSuffix(name, suffix)
	id, err := uuid.Parse(token)
	if !inNamespace || !suffixed || err != nil || id == uuid.Nil || id.String() != token {
		return uuid.Nil, false
	}
	return id, true
}

// namespaceEntry is one entry of a bundle namespace: a key of the namespace,
// or a write that has not completed.
type namespaceEntry struct {
	key        string
	unfinished bool
}

// visitNamespace reports every entry of one namespace; a namespace that was
// never created is empty. An entry this storage did not write is skipped:
// the walk goes on, then returns an *incidentbundles.UnexpectedStoredObjectsError
// naming each one, since something other than this storage writes there.
func visitNamespace(ctx context.Context, root *rootedfs.Root, namespace rootedfs.Reference, suffix string, visit func(namespaceEntry) error) error {
	components := strings.Split(namespace.String(), "/")
	for depth := range components {
		exists, err := root.Exists(rootedfs.MustParseReference(strings.Join(components[:depth+1], "/")))
		if err != nil || !exists {
			return err
		}
	}
	var unexpected []string
	err := root.VisitDirectory(ctx, namespace, func(entry rootedfs.DirectoryEntry) error {
		key := entry.Reference.String()
		unfinished := unfinishedWrite.MatchString(strings.TrimPrefix(key, namespace.String()+"/"))
		if _, named := parseKey(key, namespace, suffix); entry.Directory || !named && !unfinished {
			unexpected = append(unexpected, key)
			return nil
		}
		return visit(namespaceEntry{key: key, unfinished: unfinished})
	})
	if err != nil || len(unexpected) == 0 {
		return err
	}
	return &incidentbundles.UnexpectedStoredObjectsError{Keys: unexpected}
}
