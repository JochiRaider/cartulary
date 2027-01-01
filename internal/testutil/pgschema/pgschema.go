package pgschema

import (
	"fmt"
	"runtime/debug"
	"strings"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
)

// Hash returns a stable hash of the migration inputs that define the current
// test schema template.
func Hash() (string, error) {
	source, err := dbmigrations.Source()
	if err != nil {
		return "", err
	}
	version, err := libraryVersion()
	if err != nil {
		return "", err
	}
	return database_migrations.SchemaHash(source, version)
}

// libraryVersion is the version of Goose that this program was built with, and so
// the one that runs its migrations. Another version makes another schema key, so no
// database that the earlier one prepared is used again.
func libraryVersion() (string, error) {
	const library = "github.com/pressly/goose/v3"
	if build, ok := debug.ReadBuildInfo(); ok {
		for _, dependency := range build.Deps {
			if dependency.Path == library && dependency.Replace == nil {
				return dependency.Version, nil
			}
		}
	}
	return "", fmt.Errorf("this program does not record a released version of %s", library)
}

func MustHash() string {
	hash, err := Hash()
	if err != nil {
		panic(err)
	}
	return hash
}

func ShortHash(hash string) string {
	hash = strings.TrimSpace(hash)
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12]
}
