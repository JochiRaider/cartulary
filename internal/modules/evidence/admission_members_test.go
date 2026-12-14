package evidence

import (
	"encoding/json"
	"io"
	"strings"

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

// admitConflictResolveJSON admits the conflict token and then the resolution body, in
// REQ-03-075's order, as the Workbook conflict provider does.
func admitConflictResolveJSON(raw map[string]json.RawMessage, token string, context ConflictAdmissionContext) (ConflictResolveAdmission, *AdmissionFailure) {
	admitted, failure := AdmitConflictToken(token, context)
	if failure != nil {
		return ConflictResolveAdmission{}, failure
	}
	return AdmitConflictResolveJSON(raw, admitted)
}
