package networkflow

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

// testMembers returns a fixture body's members as platform admission (Core 01
// REQ-01-715) hands them to the owner. Framing failures are platform
// admission's to test, so a fixture that is not one object panics.
func testMembers[T ~string | ~[]byte](body T) map[string]json.RawMessage {
	return testReaderMembers(strings.NewReader(string(body)))
}

// testReaderMembers is testMembers for a fixture body held in a reader.
func testReaderMembers(body io.Reader) map[string]json.RawMessage {
	members, err := strictjson.DecodeObject(body)
	if err != nil {
		panic("fixture body is not one JSON object: " + err.Error())
	}
	return members
}

// operationRequest returns a request for a Network Flow operation that carries
// the operation's metadata as route resolution gives it, so platform body
// admission (Core 01 REQ-01-715) runs under the operation's own declaration.
// Path parameters hold placeholders: no admission stage before the body reads
// them here.
func operationRequest(operationID string, body io.Reader) (*http.Request, error) {
	registry, err := httpapi.NewRouteRegistry(nil)
	if err != nil {
		return nil, err
	}
	var path, method string
	for _, operation := range httpapi.PublicRouteOperations() {
		if operation.OwnerID == routeOwnerID && operation.OperationID == operationID {
			path, method = pathPlaceholder.ReplaceAllString(operation.PathTemplate, "placeholder"), operation.Method
		}
	}
	if path == "" {
		return nil, fmt.Errorf("%s is not a Network Flow operation", operationID)
	}
	mux := http.NewServeMux()
	var resolved *http.Request
	if err := registry.Bind(mux, routeOwnerID, operationID, func(_ http.ResponseWriter, r *http.Request) { resolved = r }); err != nil {
		return nil, err
	}
	request := httptest.NewRequest(method, path, body)
	request.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(httptest.NewRecorder(), request)
	if resolved == nil {
		return nil, fmt.Errorf("%s did not resolve %s %s", operationID, method, path)
	}
	return resolved, nil
}

var pathPlaceholder = regexp.MustCompile(`\{[a-z_]+\}`)
