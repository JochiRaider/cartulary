package packformat

import "github.com/JochiRaider/cartulary/referencepacks/format/envelope"

func ManifestLicenseFindings(m Manifest, emit FindingSink) error {
	return envelope.ManifestLicenseFindings(m, emit)
}
