package packformat

import "github.com/JochiRaider/cartulary/referencepacks/format/envelope"

func DecodeBootstrap(data []byte) (map[string]TrustSnapshot, error) {
	return envelope.DecodeBootstrap(data)
}
func RootVersion(data []byte) (int64, error) {
	return envelope.RootVersion(data)
}
