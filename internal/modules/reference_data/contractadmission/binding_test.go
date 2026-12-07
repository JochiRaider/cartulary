package contractadmission

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestReferenceBindingLoadFailures(t *testing.T) {
	id := "rpset_" + strings.Repeat("a", 64)
	binding := []byte(`{"pack_set_id":"` + id + `","pack_set_sha256":"` + strings.Repeat("a", 64) + `","provenance":[]}`)
	for _, cause := range []error{errors.New("database unavailable"), context.Canceled, context.DeadlineExceeded} {
		t.Run(cause.Error(), func(t *testing.T) {
			called := false
			_, _, err := validateBinding(binding, func(requested string) (retainedSet, error) {
				called = true
				if requested != id {
					t.Fatal("lookup changed retained identity", requested)
				}
				return retainedSet{}, cause
			})
			if !called || !errors.Is(err, cause) || IsIncompatible(err) {
				t.Fatal("binding lookup lost operational failure", err)
			}
		})
	}
	for _, raw := range [][]byte{nil, []byte(`{"schema_id":"unsupported"}`)} {
		if _, _, err := validateBinding(binding, func(string) (retainedSet, error) { return retainedSet{canonical: raw}, nil }); !IsIncompatible(err) {
			t.Fatal("missing or incompatible retained set was not rejected", err)
		}
	}
	// The envelope is decoded strictly before any lookup. Its bytes come from
	// another owner's JSONB column, so separators may carry whitespace.
	for name, envelope := range map[string]string{
		"a repeated member":    `{"pack_set_id":"rpset_` + strings.Repeat("0", 64) + `",` + string(binding[1:]),
		"data after the value": string(binding) + ` {}`,
		"an unknown member":    `{"extra":true,` + string(binding[1:]),
		"a missing member":     strings.Replace(string(binding), `,"provenance":[]`, ``, 1),
	} {
		if _, _, err := validateBinding([]byte(envelope), func(string) (retainedSet, error) {
			t.Fatal("an invalid envelope reached the set lookup", name)
			return retainedSet{}, nil
		}); !IsIncompatible(err) {
			t.Fatal("invalid binding envelope admitted", name, err)
		}
	}
	reached := false
	reserialized := strings.NewReplacer(`":`, `": `, `,"`, `, "`).Replace(string(binding))
	if _, _, err := validateBinding([]byte("\n "+reserialized), func(string) (retainedSet, error) {
		reached = true
		return retainedSet{digest: &id}, nil
	}); !reached || !IsIncompatible(err) {
		t.Fatal("a reserialized binding envelope did not reach the set lookup", err)
	}
	// A stored digest that disagrees with the binding is rejected before the
	// set is decoded, as the stored-row decode rejected it before.
	other := strings.Repeat("b", 64)
	if _, _, err := validateBinding(binding, func(string) (retainedSet, error) { return retainedSet{digest: &other}, nil }); !IsIncompatible(err) {
		t.Fatal("stored digest mismatch was not rejected", err)
	}
}
