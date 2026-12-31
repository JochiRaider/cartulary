package pgtest

import (
	"database/sql"
	"errors"
	"testing"
)

func TestMigrationDatabaseIssuance(t *testing.T) {
	// Each unissued capability differs from a valid issued one in exactly one
	// member, so every rejection is attributable to that member.
	valid := MigrationDatabase{db: &sql.DB{}, identity: issuedMigrationDatabaseIdentity, database: TestDatabase{Name: "scratch", DSN: "test-only"}}
	missingDB, foreignIdentity := valid, valid
	missingDB.db = nil
	foreignIdentity.identity = &migrationDatabaseIdentity{}
	for name, capability := range map[string]*MigrationDatabase{"nil": nil, "missing db": &missingDB, "foreign identity": &foreignIdentity} {
		if borrowed, err := capability.RuntimeDatabase(); !errors.Is(err, errMigrationCapabilityNotIssued) || borrowed != nil {
			t.Fatalf("%s: unissued capability exposed runtime database: %v", name, err)
		}
		if capability.SQL() != nil {
			t.Fatalf("%s: unissued capability exposed SQL", name)
		}
	}
	issued := &MigrationDatabase{db: &sql.DB{}, identity: issuedMigrationDatabaseIdentity}
	if _, err := issued.RuntimeDatabase(); !errors.Is(err, errMigrationScratchIdentityMissing) {
		t.Fatal("missing scratch identity exposed runtime database", err)
	}
	issued.database = TestDatabase{Name: "scratch", DSN: "test-only"}
	borrowed, err := issued.RuntimeDatabase()
	if err != nil || *borrowed != issued.database {
		t.Fatal("borrowed database lost scratch identity", err)
	}
	borrowed.Name = "changed"
	if issued.database.Name != "scratch" {
		t.Fatal("borrower changed issuing capability identity")
	}
	if issued.SQL() != issued.db {
		t.Fatal("issued capability lost handle")
	}
}
