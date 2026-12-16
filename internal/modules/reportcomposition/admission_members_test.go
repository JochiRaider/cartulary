package reportcomposition

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

// testMembers returns a fixture body's members as platform admission (Core 01
// REQ-01-715) hands them to the owner. Framing failures are platform
// admission's to test, so a fixture that is not one object panics.
func testMembers[T string | []byte](body T) map[string]json.RawMessage {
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

// answerOf is the response a route writes for a decoder or store error, so a
// test holds the error and its mapping together; nil is no error.
func answerOf(err error) *httpapi.APIError {
	if err == nil {
		return nil
	}
	return failure(err)
}

// decodeBody admits raw as serve does and then decodes it: the answer a
// route gives a body before its store runs.
func decodeBody[T any](raw map[string]json.RawMessage, decode func(requestBody) (T, error)) (T, error) {
	body, rejected := admitBody(raw)
	if rejected != nil {
		var zero T
		return zero, rejected
	}
	return decode(body)
}
