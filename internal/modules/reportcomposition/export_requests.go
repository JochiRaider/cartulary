package reportcomposition

import "github.com/JochiRaider/cartulary/internal/platform/canonicaljson"

// The export page modes of Table 11-A.
const (
	exportPagesSlides = "slides"
	exportPagesSteps  = "steps"
)

// exportRequest is a Table 11-A body.
type exportRequest struct {
	ClientTxnID      string
	BaseDraftVersion int64
	Pages            string
	Normalized       []byte
}

// exportDeleteRequest is a Table 11-C body.
type exportDeleteRequest struct {
	ClientTxnID string
	Normalized  []byte
}

// decodeExportRequest reads a Table 11-A body. An omitted pages member is
// slides; the normalized form holds the value after that default.
func decodeExportRequest(body requestBody) (exportRequest, error) {
	if rejected := body.rejectUnknown("base_draft_version", "client_txn_id", "pages"); rejected != nil {
		return exportRequest{}, rejected
	}
	var request exportRequest
	var rejected *rejection
	if request.ClientTxnID, rejected = body.clientTxnID(); rejected != nil {
		return exportRequest{}, rejected
	}
	if request.BaseDraftVersion, rejected = body.baseDraftVersion(); rejected != nil {
		return exportRequest{}, rejected
	}
	request.Pages = exportPagesSlides
	if value, present := body.values["pages"]; present {
		pages, isString := value.(string)
		if !isString || (pages != exportPagesSlides && pages != exportPagesSteps) {
			return exportRequest{}, schemaRejection("pages")
		}
		request.Pages = pages
	}
	var err error
	request.Normalized, err = canonicaljson.MarshalExtension(map[string]any{
		"base_draft_version": request.BaseDraftVersion,
		"client_txn_id":      request.ClientTxnID,
		"pages":              request.Pages,
	})
	return request, err
}

// decodeExportDeleteRequest reads a Table 11-C body.
func decodeExportDeleteRequest(body requestBody) (exportDeleteRequest, error) {
	if rejected := body.rejectUnknown("client_txn_id"); rejected != nil {
		return exportDeleteRequest{}, rejected
	}
	var request exportDeleteRequest
	var rejected *rejection
	if request.ClientTxnID, rejected = body.clientTxnID(); rejected != nil {
		return exportDeleteRequest{}, rejected
	}
	var err error
	request.Normalized, err = canonicaljson.MarshalExtension(map[string]any{"client_txn_id": request.ClientTxnID})
	return request, err
}
