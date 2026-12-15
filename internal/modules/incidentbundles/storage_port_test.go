package incidentbundles

import (
	"errors"
	"testing"
)

func TestIncidentBundleStorageReferencesAreStrictAndRootFree_Unit(t *testing.T) {
	valid := []string{
		"incident-bundles/22222222-2222-2222-2222-222222222222.zip",
		"incident-bundles/imports/abc.bundle",
	}
	for _, raw := range valid {
		if reference, err := ParseBundleStorageRef(raw); err != nil || reference.String() != raw {
			t.Fatalf("ParseBundleStorageRef(%q) = %q, %v", raw, reference.String(), err)
		}
		if reference, err := ParseBundleStagingRef(raw); err != nil || reference.String() != raw {
			t.Fatalf("ParseBundleStagingRef(%q) = %q, %v", raw, reference.String(), err)
		}
	}

	invalid := []string{
		"",
		".",
		"..",
		"/var/lib/cartulary/export.zip",
		"incident-bundles/../export.zip",
		"incident-bundles//export.zip",
		"incident-bundles/./export.zip",
		`incident-bundles\export.zip`,
		"incident-bundles/export.zip/",
		"incident-bundles/\x00export.zip",
		"incident-bundles/cafe\u0301.zip",
	}
	for _, raw := range invalid {
		if _, err := ParseBundleStorageRef(raw); !errors.Is(err, errInvalidStorageReference) {
			t.Fatalf("ParseBundleStorageRef(%q) error = %v; want errInvalidStorageReference", raw, err)
		}
		if _, err := ParseBundleStagingRef(raw); !errors.Is(err, errInvalidStorageReference) {
			t.Fatalf("ParseBundleStagingRef(%q) error = %v; want errInvalidStorageReference", raw, err)
		}
	}
}
