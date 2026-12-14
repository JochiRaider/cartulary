package reference_data

import (
	"encoding/json"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

// testMembers returns a fixture body's members as platform admission (Core 01
// REQ-01-715) hands them to the owner. Framing failures are platform
// admission's to test, so a fixture that is not one object panics.
func testMembers[T string | []byte](body T) map[string]json.RawMessage {
	members, err := strictjson.DecodeUnicodeObject(strings.NewReader(string(body)))
	if err != nil {
		panic("fixture body is not one JSON object: " + err.Error())
	}
	return members
}
