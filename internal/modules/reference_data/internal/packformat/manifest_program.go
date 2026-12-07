package packformat

import "github.com/JochiRaider/cartulary/referencepacks/format/envelope"

func ManifestChecks(data []byte, size int64, operator bool) (map[string]CheckFunc, func() Manifest) {
	return envelope.ManifestChecks(data, size, operator)
}
func HintChecks(data []byte, size int64) (map[string]CheckFunc, func() string) {
	return envelope.HintChecks(data, size)
}
func DisallowedContentFindings(m Manifest, emit FindingSink) error {
	return envelope.DisallowedContentFindings(m, emit)
}
