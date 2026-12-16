package reportcomposition

import (
	"bytes"
	"errors"

	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

// DecodeNormalizedPreviewRequest reads the private idempotency representation,
// whose absent composition version is explicitly null. Public requests still
// reject an explicitly null version. Exact normalization rejects missing,
// additional, noncanonical or altered retained members rather than repairing them.
func DecodeNormalizedPreviewRequest(raw []byte) (PreviewRequest, error) {
	invalid := errors.New("reportcomposition: invalid normalized preview request")
	object, err := strictjson.DecodeUnicodeObject(bytes.NewReader(raw))
	if err != nil {
		return PreviewRequest{}, invalid
	}
	if bytes.Equal(object["composition_version"], []byte("null")) {
		delete(object, "composition_version")
	}
	body, rejected := admitBody(object)
	if rejected != nil {
		return PreviewRequest{}, invalid
	}
	request, err := decodePreviewRequest(body)
	if err != nil || !bytes.Equal(request.Normalized, raw) {
		return PreviewRequest{}, invalid
	}
	return request, nil
}
