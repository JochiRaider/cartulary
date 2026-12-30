package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestStringContractsAreOneRegistry proves that the registry is closed, that
// the shared cases cover every contract, and that a typed contract which binds
// an unregistered string contract or restates its bound stops generation.
func TestStringContractsAreOneRegistry(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	//cartulary:reads contracts/string-contracts
	load := func(t *testing.T) (stringContractRegistry, stringContractCorpus) {
		t.Helper()
		var registry stringContractRegistry
		var corpus stringContractCorpus
		directory := filepath.Join(root, "contracts", "string-contracts")
		if err := decodeStrictContractFile(filepath.Join(directory, "string_contract_registry.v1.json"), &registry); err != nil {
			t.Fatal(err)
		}
		if err := decodeStrictContractFile(filepath.Join(directory, "normalization_corpus.v1.json"), &corpus); err != nil {
			t.Fatal(err)
		}
		return registry, corpus
	}
	registry, corpus := load(t)
	if err := validateStringContractRegistry(registry); err != nil {
		t.Fatalf("the checked-in registry is refused: %v", err)
	}
	if err := validateStringContractCorpus(registry, corpus); err != nil {
		t.Fatalf("the checked-in corpus is refused: %v", err)
	}

	for name, mutate := range map[string]func(*stringContractRegistry){
		"unknown identity":       func(r *stringContractRegistry) { r.SchemaID = "cartulary.string_contract_registry.v2" },
		"no contracts":           func(r *stringContractRegistry) { r.Contracts = nil },
		"repeated contract":      func(r *stringContractRegistry) { r.Contracts = append(r.Contracts, r.Contracts[0]) },
		"unversioned identifier": func(r *stringContractRegistry) { r.Contracts[0].ID = "display_name_line" },
		"unknown step":           func(r *stringContractRegistry) { r.Contracts[0].UnicodeNormalization = "nfkc" },
		"unknown check":          func(r *stringContractRegistry) { r.Contracts[0].RemainingCheck = "url" },
		"unknown empty meaning":  func(r *stringContractRegistry) { r.Contracts[0].NormalizedEmpty = "" },
		"no length bound":        func(r *stringContractRegistry) { r.Contracts[0].MaxScalars = 0 },
		"crossed bounds":         func(r *stringContractRegistry) { r.Contracts[0].MinScalars = r.Contracts[0].MaxScalars + 1 },
		"permits a letter":       func(r *stringContractRegistry) { r.Contracts[0].PermittedControls = []rune{'a'} },
		"rejects its line feeds": func(r *stringContractRegistry) { r.Contracts[0].LineEndings = "lf" },
		"overlapping ranges":     func(r *stringContractRegistry) { r.WhitespaceRanges = [][2]rune{{9, 13}, {13, 32}} },
		"no control ranges":      func(r *stringContractRegistry) { r.ControlRanges = nil },
		"no whitespace ranges":   func(r *stringContractRegistry) { r.WhitespaceRanges = nil },
	} {
		mutated, _ := load(t)
		mutate(&mutated)
		if err := validateStringContractRegistry(mutated); err == nil {
			t.Fatalf("registry with %s was admitted", name)
		}
	}

	without := func(keep func(stringContractCase) bool) stringContractCorpus {
		_, mutated := load(t)
		mutated.Cases = slices.DeleteFunc(mutated.Cases, func(current stringContractCase) bool { return !keep(current) })
		return mutated
	}
	repeated := corpus
	repeated.Cases = append(slices.Clone(corpus.Cases), corpus.Cases[0])
	valueless := corpus
	valueless.Cases = slices.Clone(corpus.Cases)
	valueless.Cases[0].Value = nil
	otherRegistry := corpus
	otherRegistry.RegistryID = "cartulary.string_contract_registry.v2"
	with := func(added stringContractCase) stringContractCorpus {
		mutated := corpus
		mutated.Cases = append(slices.Clone(corpus.Cases), added)
		return mutated
	}
	for name, mutated := range map[string]stringContractCorpus{
		"cases of another registry": otherRegistry,
		"an unregistered contract": with(stringContractCase{
			CaseID: "added", ContractID: "single_line_title_v2", Outcome: "control",
		}),
		"an unknown outcome": with(stringContractCase{
			CaseID: "added", ContractID: registry.Contracts[0].ID, Outcome: "trimmed",
		}),
		"a repeated case":              repeated,
		"a value case without a value": valueless,
		"no cases for a contract": without(func(current stringContractCase) bool {
			return current.ContractID != registry.Contracts[0].ID
		}),
		"no over-long text": without(func(current stringContractCase) bool { return current.Outcome != "length" }),
		"no empty text":     without(func(current stringContractCase) bool { return current.Outcome != "empty" }),
		"no whitespace control at the trailing edge": without(func(current stringContractCase) bool {
			return !strings.Contains(current.CaseID, "_trailing_") && !strings.HasSuffix(current.CaseID, "_whitespace_and_control")
		}),
	} {
		if err := validateStringContractCorpus(registry, mutated); err == nil {
			t.Fatalf("corpus with %s was admitted", name)
		}
	}

	for name, test := range map[string]struct {
		document string
		admitted bool
	}{
		"registered, no bound":   {`{"fields":[{"string_contract_id":"single_line_title_v1"}]}`, true},
		"registered, same bound": {`{"fields":[{"string_contract_id":"party_text_v1","max_unicode_scalars":256}]}`, true},
		"no contract":            {`{"fields":[{"string_contract_id":null,"max_unicode_scalars":7}]}`, true},
		"unregistered":           {`{"fields":[{"string_contract_id":"single_line_title_v2"}]}`, false},
		"other bound":            {`{"fields":[{"string_contract_id":"party_text_v1","max_unicode_scalars":255}]}`, false},
		"other request bound":    {`{"a":{"b":[{"string_contract_id":"reason_note_v1","normalized_max_scalar_values":4095}]}}`, false},
	} {
		if err := validateStringContractBindings(registry, "contracts/probe.json", test.document); (err == nil) != test.admitted {
			t.Fatalf("binding %s: %v", name, err)
		}
	}
}
