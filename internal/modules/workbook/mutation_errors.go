package workbook

import (
	"net/http"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func rowVersionConflictError(details map[string]any) *httpapi.APIError {
	return &httpapi.APIError{
		Status: http.StatusConflict, Code: "row_version_conflict",
		Message: "row version conflict", Details: details,
	}
}
