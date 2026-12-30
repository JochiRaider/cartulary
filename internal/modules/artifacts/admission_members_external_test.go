package artifacts_test

import (
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

// testSurface returns the Artifact surface of a fixture's view.
func testSurface(t testing.TB, viewSchemaID string) artifacts.Surface {
	t.Helper()
	surfaces, err := artifacts.Surfaces()
	if err != nil {
		t.Fatalf("load Artifact surfaces: %v", err)
	}
	for _, surface := range surfaces {
		if surface.ViewSchemaID() == viewSchemaID {
			return surface
		}
	}
	t.Fatalf("%s is not an Artifact surface", viewSchemaID)
	return artifacts.Surface{}
}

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
