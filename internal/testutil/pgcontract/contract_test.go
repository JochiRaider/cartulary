package pgcontract

import (
	"path"
	"slices"
	"strings"
	"testing"
)

// The digest is complete because declare is the only constructor: each entry
// it made changes the digest, by its name and by its text, and the framing
// keeps a byte moved between a name and its text from going unseen.
func TestProvisioningDigestCoversEveryDeclaredEntry(t *testing.T) {
	if len(declared) == 0 {
		t.Fatal("no entry is declared")
	}
	current := ProvisioningDigest()
	if len(current) != 64 || current != digest(declared) {
		t.Fatalf("provisioning digest %q is not the SHA-256 of the declared entries", current)
	}
	perturbations := map[string]func(*entry){
		"text changed":  func(e *entry) { e.text += "x" },
		"text emptied":  func(e *entry) { e.text = "" },
		"name changed":  func(e *entry) { e.name += "x" },
		"byte reframed": func(e *entry) { e.name, e.text = e.name+e.text[:1], e.text[1:] },
	}
	for index, value := range declared {
		if value.text == "" {
			t.Fatalf("entry %s declares no text", value.name)
		}
		for name, perturb := range perturbations {
			changed := slices.Clone(declared)
			perturb(&changed[index])
			if digest(changed) == current {
				t.Errorf("entry %s with its %s leaves the provisioning digest unchanged", value.name, name)
			}
		}
		if digest(slices.Delete(slices.Clone(declared), index, index+1)) == current {
			t.Errorf("removing entry %s leaves the provisioning digest unchanged", value.name)
		}
	}
	if ProvisioningDigest() != current {
		t.Fatal("computing a digest changed the declared entries")
	}
}

// Package initialization orders entries by their dependencies, not by where
// they are written, so the digest sorts them by name.
func TestProvisioningDigestIgnoresDeclarationOrder(t *testing.T) {
	current := ProvisioningDigest()
	before := slices.Clone(declared)
	reversed := slices.Clone(declared)
	slices.Reverse(reversed)
	rotated := append(slices.Clone(declared[1:]), declared[0])
	for name, reordered := range map[string][]entry{"reversed": reversed, "rotated": rotated} {
		if slices.Equal(reordered, declared) {
			t.Fatalf("%s entries are in the declared order; the case proves nothing", name)
		}
		if got := digest(reordered); got != current {
			t.Errorf("%s entries digest to %s, want %s", name, got, current)
		}
	}
	if !slices.Equal(declared, before) {
		t.Fatal("computing a digest reordered the declared entries")
	}
}

// A template is reusable only for the schema it was migrated to under the
// provisioning that made it: either digest changing names a new template.
func TestTemplateDigestFollowsSchemaAndProvisioningDigests(t *testing.T) {
	provisioning := ProvisioningDigest()
	changed := slices.Clone(declared)
	changed[0].text += "x"
	template := TemplateDigest("schema-a")
	if len(template) != 64 || template != templateDigest("schema-a", provisioning) {
		t.Fatalf("template digest %q is not bound to the provisioning digest", template)
	}
	if TemplateDigest("schema-b") == template {
		t.Error("a changed schema digest leaves the template digest unchanged")
	}
	if templateDigest("schema-a", digest(changed)) == template {
		t.Error("a changed provisioning digest leaves the template digest unchanged")
	}
	if template == provisioning {
		t.Error("a template digest repeats the provisioning digest")
	}
}

// A second entry under a declared name would replace nothing and hide
// nothing only by luck, so declare refuses it, and an empty name with it.
func TestDeclareRefusesARepeatedOrEmptyName(t *testing.T) {
	before := len(declared)
	for _, name := range []string{declared[0].name, ""} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("declare accepted the name %q", name)
				}
			}()
			declare(name, "text")
		}()
	}
	if len(declared) != before {
		t.Fatal("a refused declaration was recorded")
	}
}

// A structured value is declared as text and read back typed: the reading
// loses nothing, and no caller can change what the next one reads.
func TestStructuredValuesReadBackAsDeclared(t *testing.T) {
	command := ServerCommand("12345")
	if command[0] != "postgres" || !slices.Equal(command[len(command)-2:], []string{"-c", "cluster_name=12345"}) {
		t.Fatalf("server command %q does not start the server under its identity", command)
	}
	if strings.Join(ServerCommand(clusterNamePlaceholder), "\n") != serverCommand.text || strings.Contains(strings.Join(command, "\n"), clusterNamePlaceholder) {
		t.Fatalf("server command %q is not its declared text with the identity filled in", command)
	}
	command[0] = "changed"
	if ServerCommand("12345")[0] != "postgres" {
		t.Fatal("a caller changed the server command")
	}

	// The initdb arguments hold an equals sign of their own; only the first
	// one of a line separates a name from its value.
	environment := InitdbEnvironment()
	if len(environment) != 4 || environment["POSTGRES_DB"] != AdminDatabase() || environment["POSTGRES_USER"] != AdminLogin() ||
		environment["POSTGRES_PASSWORD"] == "" || environment["POSTGRES_INITDB_ARGS"] != initdbArguments.text || !strings.Contains(initdbArguments.text, "=") {
		t.Fatalf("initdb environment %v", environment)
	}
	delete(environment, "POSTGRES_DB")
	if InitdbEnvironment()["POSTGRES_DB"] != AdminDatabase() {
		t.Fatal("a caller changed the initdb environment")
	}

	logins := Logins()
	if !slices.Equal(logins, []string{AdminLogin(), RuntimeLogin().Login, MigrationLogin().Login, RecoveryLogin().Login}) {
		t.Fatalf("logins %q", logins)
	}
	slices.Sort(logins)
	if len(slices.Compact(logins)) != 4 {
		t.Fatalf("logins %q are not distinct", logins)
	}
	for _, purpose := range []PurposeLogin{RuntimeLogin(), MigrationLogin(), RecoveryLogin()} {
		if purpose.Login == "" || purpose.Role == "" || purpose.Login == purpose.Role {
			t.Errorf("purpose login %+v does not pair a login with a role", purpose)
		}
	}
	if got := []string{ClientCertificateFile("login"), ClientKeyFile("login"), RenewedClientCertificateFile("login"), RenewedClientKeyFile("login")}; !slices.Equal(got, []string{"login.pem", "login.key", "login.renewed.pem", "login.renewed.key"}) {
		t.Fatalf("client certificate files %q", got)
	}
	if !strings.HasPrefix(SeedDataDirectory(), SeedVolumeRoot()+"/") {
		t.Fatalf("seed data directory %q is outside the seed volume %q", SeedDataDirectory(), SeedVolumeRoot())
	}
	// A memory-backed generation mounts a filesystem over the parent of its
	// data directory and copies the seed in. Mounted over the root, or over
	// a directory that holds the seed, it would hide the seed it copies.
	memoryRoot := path.Dir(MemoryDataDirectory())
	if !path.IsAbs(memoryRoot) || memoryRoot == "/" || strings.HasPrefix(SeedDataDirectory(), memoryRoot+"/") {
		t.Fatalf("memory data directory %q sits in the root or in a directory that holds the seed data directory %q", MemoryDataDirectory(), SeedDataDirectory())
	}

	if GenerationDataBytes(0) != 0 || GenerationDataBytes((GenerationMemoryDataBytes+GenerationServerBytes)>>20) != GenerationMemoryDataBytes {
		t.Fatal("a generation's data capacity is not its claim less the server budget")
	}
}
