package packformat

import "github.com/JochiRaider/cartulary/referencepacks/format/envelope"

type TrustSnapshot = envelope.TrustSnapshot
type RetainedMetadata = envelope.RetainedMetadata
type TrustProposal = envelope.TrustProposal
type RootTransition = envelope.RootTransition

func VerifyHistoricalRoot(previous, data []byte, repository string) (RootTransition, error) {
	return envelope.VerifyHistoricalRoot(previous, data, repository)
}
func metadataVersion(data []byte, role string) (int64, error) {
	v, err := envelope.ReadMetadataHeader(data, role)
	return v.Version, err
}
