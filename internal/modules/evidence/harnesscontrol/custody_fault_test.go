package harnesscontrol

import "testing"

// TestIsCustodyFaultAdmitsExactlyTheREQ02190Violations checks the fixture's
// admitted set (Testing Harness §12.2.10) against Core 02 REQ-02-190 for
// every lifecycle state over every Blob state: available and released need an
// available Blob, quarantined needs no Blob or a quarantined Blob, and the
// other lifecycle states never violate the bridge.
func TestIsCustodyFaultAdmitsExactlyTheREQ02190Violations(t *testing.T) {
	blobStates := []*string{nil, ptr("pending"), ptr("available"), ptr("failed"), ptr("quarantined")}
	for _, lifecycle := range []string{"requested", "pending_receipt", "received", "available", "released", "quarantined", "misplaced"} {
		for _, blob := range blobStates {
			var want bool
			switch lifecycle {
			case "available", "released":
				want = blob == nil || *blob != "available"
			case "quarantined":
				want = blob != nil && *blob != "quarantined"
			}
			if got := IsCustodyFault(lifecycle, blob); got != want {
				name := "no blob"
				if blob != nil {
					name = *blob
				}
				t.Errorf("IsCustodyFault(%s over %s) = %t, want %t", lifecycle, name, got, want)
			}
		}
	}
}

func ptr(value string) *string { return &value }
