package golden

import (
	"os"
	"path/filepath"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// Dir is the directory of the shared golden files, which lie beside this
// file. Every unit that compiles this package may read them, and its cache
// key holds them. It panics outside a checkout.
//
//cartulary:reads internal/testutil/golden
func Dir() string {
	root, err := checkout.Find()
	if err != nil {
		panic(err)
	}
	return checkout.Join(root, "internal/testutil/golden")
}

func Path(parts ...string) string {
	segments := append([]string{Dir()}, parts...)
	return filepath.Join(segments...)
}

func Read(parts ...string) ([]byte, error) {
	return os.ReadFile(Path(parts...))
}

func MustRead(parts ...string) []byte {
	data, err := Read(parts...)
	if err != nil {
		panic(err)
	}
	return data
}
