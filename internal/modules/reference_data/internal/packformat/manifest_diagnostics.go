package packformat

import (
	"errors"
	"slices"

	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
)

// runtimeCompatibility is what this build can run: the contract major it
// implements and no capability beyond it.
func runtimeCompatibility(m Manifest, c *semanticChecks) {
	c.require(slices.Equal(m.Compatibility.Majors, []int{1}), ".compatibility.cartulary_contract_majors")
	c.require(len(m.Compatibility.Capabilities) == 0, ".compatibility.required_capabilities")
}

// profileContract is what the application adds to the library's manifest
// compatibility rule: the key is admitted, and the profile, kind and summary
// are the ones the key's profile declares. The library's rule holds the
// contract version and the generic dataset model; every caller runs it first.
func profileContract(m Manifest, c *semanticChecks) {
	p, ok := ProfileForKey(m.Key)
	c.require(ok, ".pack_key")
	if ok {
		c.require(m.ProfileID == p.ID, ".content_profile_id")
		c.require(m.ProfileVersion == p.Version, ".content_profile_version")
		if _, standard := profiles[m.Key]; standard {
			c.require(m.Kind == p.Kind, ".pack_kind")
		} else {
			_, admitted := genericModel.authority[m.Kind]
			c.require(admitted, ".pack_kind")
		}
		c.require(m.Summary.Kind == payloadShapes[p.Shape].summary, ".content_summary.kind")
	}
}

// ProfileContractFindings reports each place where a manifest departs from
// the library's compatibility rule or from the profile its key selects. A
// place that both rules report is one finding: findings are identified by
// their content.
func ProfileContractFindings(m Manifest, emit FindingSink) error {
	if err := envelope.ManifestCompatibilityFindings(m, emit); err != nil {
		return err
	}
	return manifestFindings(m, emit, profileContract)
}

// RuntimeCompatibilityFindings reports each requirement of a manifest that
// this build does not meet.
func RuntimeCompatibilityFindings(m Manifest, emit FindingSink) error {
	return manifestFindings(m, emit, runtimeCompatibility)
}

func manifestFindings(m Manifest, emit FindingSink, rule func(Manifest, *semanticChecks)) error {
	if emit == nil {
		return errors.New("reference pack: missing compatibility findings sink")
	}
	c := &semanticChecks{path: "$", emit: emit}
	rule(m, c)
	return c.err
}
