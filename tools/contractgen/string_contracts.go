package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	stringContractRegistrySchemaID = "cartulary.string_contract_registry.v1"
	stringContractCorpusSchemaID   = "cartulary.string_contract_corpus.v1"
)

type stringContractRegistry struct {
	SchemaID           string               `json:"schema_id"`
	TimezoneRegistryID string               `json:"timezone_registry_id"`
	WhitespaceRanges   [][2]rune            `json:"whitespace_code_point_ranges"`
	ControlRanges      [][2]rune            `json:"control_code_point_ranges"`
	Contracts          []stringContractRule `json:"contracts"`
}

type stringContractRule struct {
	ID                   string `json:"string_contract_id"`
	UnicodeNormalization string `json:"unicode_normalization"`
	LineEndings          string `json:"line_endings"`
	PermittedControls    []rune `json:"permitted_control_code_points"`
	OuterWhitespace      string `json:"outer_whitespace"`
	InnerWhitespace      string `json:"inner_whitespace"`
	MinScalars           int    `json:"min_scalar_values"`
	MaxScalars           int    `json:"max_scalar_values"`
	RemainingCheck       string `json:"remaining_check"`
	NormalizedEmpty      string `json:"normalized_empty"`
}

type stringContractCorpus struct {
	SchemaID   string               `json:"schema_id"`
	RegistryID string               `json:"registry_id"`
	Cases      []stringContractCase `json:"cases"`
}

type stringContractCase struct {
	CaseID     string                  `json:"case_id"`
	ContractID string                  `json:"string_contract_id"`
	Input      []stringContractSegment `json:"input"`
	Outcome    string                  `json:"outcome"`
	Value      []stringContractSegment `json:"value"`
}

type stringContractSegment struct {
	Text   string `json:"text"`
	Repeat int    `json:"repeat"`
}

var stringContractIDPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*_v[1-9][0-9]*$`)

// stringContractWords closes the vocabulary of each worded member.
var stringContractWords = map[string][]string{
	"unicode_normalization": {"nfc", "none"},
	"line_endings":          {"lf", "preserve"},
	"outer_whitespace":      {"trim", "preserve"},
	"inner_whitespace":      {"preserve", "collapse"},
	"remaining_check":       {"none", "email_address", "timezone_name", "not_only_whitespace", "identifier_class"},
	"normalized_empty":      {"clears", "binding", "invalid", "value"},
}

func writeStringContracts(root string, families []family) error {
	directory := filepath.Join(root, "contracts", "string-contracts")
	var registry stringContractRegistry
	if err := decodeStrictContractFile(filepath.Join(directory, "string_contract_registry.v1.json"), &registry); err != nil {
		return err
	}
	if err := validateStringContractRegistry(registry); err != nil {
		return err
	}
	var corpus stringContractCorpus
	if err := decodeStrictContractFile(filepath.Join(directory, "normalization_corpus.v1.json"), &corpus); err != nil {
		return err
	}
	if err := validateStringContractCorpus(registry, corpus); err != nil {
		return err
	}
	for _, current := range families {
		for _, artifact := range current.Artifacts {
			if err := validateStringContractBindings(registry, artifact.Path, artifact.JSON); err != nil {
				return err
			}
		}
	}

	source, err := renderStringContractsGo(registry)
	if err != nil {
		return err
	}
	if err := stageGeneratedFile(filepath.Join(root, "internal", "gen", "stringcontracts", "string_contract_registry_gen.go"), source, 0o644); err != nil {
		return err
	}
	registryTS, corpusTS, err := renderStringContractsTypeScript(registry, corpus)
	if err != nil {
		return err
	}
	outputDir := filepath.Join(root, "packages", "view-contracts", "src", "generated")
	if err := stageGeneratedFile(filepath.Join(outputDir, "string-contracts.ts"), registryTS, 0o644); err != nil {
		return err
	}
	return stageGeneratedFile(filepath.Join(outputDir, "string-contracts-corpus.ts"), corpusTS, 0o644)
}

func validateStringContractRegistry(registry stringContractRegistry) error {
	if registry.SchemaID != stringContractRegistrySchemaID || registry.TimezoneRegistryID != timezoneNameRegistrySchemaID {
		return fmt.Errorf("string-contract registry identities do not match the adopted projection")
	}
	for name, ranges := range map[string][][2]rune{"whitespace": registry.WhitespaceRanges, "control": registry.ControlRanges} {
		previous := rune(-1)
		for _, current := range ranges {
			if current[0] <= previous || current[1] < current[0] {
				return fmt.Errorf("string-contract registry %s ranges must be ordered and disjoint", name)
			}
			previous = current[1]
		}
		if len(ranges) == 0 {
			return fmt.Errorf("string-contract registry has no %s ranges", name)
		}
	}
	seen := map[string]string{}
	for _, contract := range registry.Contracts {
		if !stringContractIDPattern.MatchString(contract.ID) {
			return fmt.Errorf("string contract identifier %q is not a versioned lower snake token", contract.ID)
		}
		name := goExportedToken(contract.ID)
		if earlier, exists := seen[name]; exists {
			return fmt.Errorf("string contracts %q and %q yield one Go name %s", earlier, contract.ID, name)
		}
		seen[name] = contract.ID
		for member, value := range map[string]string{
			"unicode_normalization": contract.UnicodeNormalization,
			"line_endings":          contract.LineEndings,
			"outer_whitespace":      contract.OuterWhitespace,
			"inner_whitespace":      contract.InnerWhitespace,
			"remaining_check":       contract.RemainingCheck,
			"normalized_empty":      contract.NormalizedEmpty,
		} {
			if !slices.Contains(stringContractWords[member], value) {
				return fmt.Errorf("string contract %s has unknown %s %q", contract.ID, member, value)
			}
		}
		if contract.MaxScalars < 1 || contract.MinScalars < 0 || contract.MinScalars > contract.MaxScalars {
			return fmt.Errorf("string contract %s has inconsistent length bounds", contract.ID)
		}
		previous := rune(-1)
		for _, permitted := range contract.PermittedControls {
			if permitted <= previous || !runeInRanges(registry.ControlRanges, permitted) {
				return fmt.Errorf("string contract %s must permit ordered, distinct control code points", contract.ID)
			}
			previous = permitted
		}
		if contract.LineEndings == "lf" && !slices.Contains(contract.PermittedControls, '\n') {
			return fmt.Errorf("string contract %s normalizes line endings to a control code point it rejects", contract.ID)
		}
	}
	if len(registry.Contracts) == 0 {
		return fmt.Errorf("string-contract registry has no contracts")
	}
	return nil
}

func (registry stringContractRegistry) lookup(id string) (stringContractRule, bool) {
	for _, contract := range registry.Contracts {
		if contract.ID == id {
			return contract, true
		}
	}
	return stringContractRule{}, false
}

// validateStringContractCorpus holds the shared cases to the coverage that
// makes them worth sharing: every contract has a value, an over-long text or
// a failed remaining check, and a rejected control code point. A contract
// that trims also has empty text, and a rejected whitespace control at each
// edge, so that a normalizer that trims first cannot pass.
func validateStringContractCorpus(registry stringContractRegistry, corpus stringContractCorpus) error {
	if corpus.SchemaID != stringContractCorpusSchemaID || corpus.RegistryID != registry.SchemaID {
		return fmt.Errorf("string-contract corpus identities do not match the registry")
	}
	seen := map[string]struct{}{}
	covered := map[string]map[string]bool{}
	for _, current := range corpus.Cases {
		if _, duplicate := seen[current.CaseID]; duplicate || current.CaseID == "" {
			return fmt.Errorf("string-contract corpus case %q is empty or repeated", current.CaseID)
		}
		seen[current.CaseID] = struct{}{}
		if _, registered := registry.lookup(current.ContractID); !registered {
			return fmt.Errorf("string-contract corpus case %s names unregistered contract %q", current.CaseID, current.ContractID)
		}
		if !slices.Contains([]string{"value", "empty", "control", "length", "form"}, current.Outcome) {
			return fmt.Errorf("string-contract corpus case %s has unknown outcome %q", current.CaseID, current.Outcome)
		}
		if (current.Outcome == "value") != (current.Value != nil) {
			return fmt.Errorf("string-contract corpus case %s must state a value exactly when it admits one", current.CaseID)
		}
		if covered[current.ContractID] == nil {
			covered[current.ContractID] = map[string]bool{}
		}
		covered[current.ContractID][current.Outcome] = true
		if input := []rune(expandStringContractText(current.Input)); current.Outcome == "control" && len(input) > 1 {
			for edge, scalar := range map[string]rune{"leading": input[0], "trailing": input[len(input)-1]} {
				if runeInRanges(registry.ControlRanges, scalar) && runeInRanges(registry.WhitespaceRanges, scalar) {
					covered[current.ContractID][edge] = true
				}
			}
		}
	}
	for _, contract := range registry.Contracts {
		have := covered[contract.ID]
		required := []string{"value", "control"}
		if contract.OuterWhitespace == "trim" {
			required = append(required, "empty", "leading", "trailing")
		}
		for _, name := range required {
			if !have[name] {
				return fmt.Errorf("string-contract corpus has no %s case for %s", name, contract.ID)
			}
		}
		if !have["length"] && !have["form"] {
			return fmt.Errorf("string-contract corpus has no refused text beyond control code points for %s", contract.ID)
		}
	}
	return nil
}

// validateStringContractBindings walks one contract artifact and holds every
// declared binding to the registry: the named contract is registered, and a
// length bound stated beside it is the registry's.
func validateStringContractBindings(registry stringContractRegistry, path, document string) error {
	if !strings.Contains(document, `"string_contract_id"`) {
		return nil
	}
	var root any
	if err := json.Unmarshal([]byte(document), &root); err != nil {
		return fmt.Errorf("decode %s for its string-contract bindings: %w", path, err)
	}
	var walk func(node any) error
	walk = func(node any) error {
		switch value := node.(type) {
		case []any:
			for _, child := range value {
				if err := walk(child); err != nil {
					return err
				}
			}
		case map[string]any:
			if id, named := value["string_contract_id"].(string); named {
				contract, registered := registry.lookup(id)
				if !registered {
					return fmt.Errorf("%s binds unregistered string contract %q", path, id)
				}
				for _, member := range []string{"max_unicode_scalars", "normalized_max_scalar_values"} {
					if bound, stated := value[member].(float64); stated && int(bound) != contract.MaxScalars {
						return fmt.Errorf("%s bounds %s at %v scalar values; the registry bounds it at %d", path, id, bound, contract.MaxScalars)
					}
				}
			}
			for _, child := range value {
				if err := walk(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(root)
}

func expandStringContractText(segments []stringContractSegment) string {
	var builder strings.Builder
	for _, segment := range segments {
		builder.WriteString(strings.Repeat(segment.Text, segment.Repeat))
	}
	return builder.String()
}

func runeInRanges(ranges [][2]rune, value rune) bool {
	for _, current := range ranges {
		if current[0] <= value && value <= current[1] {
			return true
		}
	}
	return false
}

// renderStringContractsGo returns the registry as Go values of a type that no
// other package can construct, so that server code can apply a registered
// contract and cannot state one of its own.
func renderStringContractsGo(registry stringContractRegistry) ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString("// Code generated by tools/contractgen; DO NOT EDIT.\n\npackage stringcontracts\n\n")
	fmt.Fprintf(&buffer, "const StringContractRegistrySchemaID = %s\n\n", strconv.Quote(registry.SchemaID))
	buffer.WriteString(`// Contract is one registered string contract. Its zero value is no contract.
// The variables of this package and LookupContract are the only sources of a
// non-zero value.
type Contract struct{ rules *contractRules }

type contractRules struct {
	id                string
	nfc               bool
	lineFeeds         bool
	permittedControls []rune
	trims             bool
	collapses         bool
	minScalars        int
	maxScalars        int
	remainingCheck    RemainingCheck
	normalizedEmpty   NormalizedEmpty
}

// RemainingCheck names what a contract checks once its text is normalized.
type RemainingCheck uint8

const (
	CheckNone RemainingCheck = iota
	CheckEmailAddress
	CheckTimezoneName
	CheckNotOnlyWhitespace
	// CheckIdentifierClass depends on the class of the bound field, so the
	// binding applies it.
	CheckIdentifierClass
)

// NormalizedEmpty says what a contract makes of text that normalizes to
// empty.
type NormalizedEmpty uint8

const (
	// EmptyClears clears the bound field.
	EmptyClears NormalizedEmpty = iota
	// EmptyBinding clears an optional binding and is invalid for a required one.
	EmptyBinding
	// EmptyInvalid is invalid for every binding.
	EmptyInvalid
	// EmptyValue is a value of its own.
	EmptyValue
)

// ID returns the contract's identifier, and "" for the zero value.
func (contract Contract) ID() string {
	if contract.rules == nil {
		return ""
	}
	return contract.rules.id
}

// IsZero reports whether contract is the zero value. The methods below are
// defined for a registered contract only.
func (contract Contract) IsZero() bool { return contract.rules == nil }

// NormalizesNFC reports whether the contract applies Unicode NFC.
func (contract Contract) NormalizesNFC() bool { return contract.rules.nfc }

// NormalizesLineEndings reports whether CRLF and bare CR become LF.
func (contract Contract) NormalizesLineEndings() bool { return contract.rules.lineFeeds }

// RejectsControl reports whether scalar is a control code point that the
// contract does not permit.
func (contract Contract) RejectsControl(scalar rune) bool {
	if !inRanges(controlRanges, scalar) {
		return false
	}
	for _, permitted := range contract.rules.permittedControls {
		if permitted == scalar {
			return false
		}
	}
	return true
}

// Trims reports whether leading and trailing whitespace is removed.
func (contract Contract) Trims() bool { return contract.rules.trims }

// Collapses reports whether each inner run of whitespace becomes one space.
func (contract Contract) Collapses() bool { return contract.rules.collapses }

// MinScalars and MaxScalars bound the normalized text, in Unicode scalar
// values.
func (contract Contract) MinScalars() int { return contract.rules.minScalars }
func (contract Contract) MaxScalars() int { return contract.rules.maxScalars }

func (contract Contract) RemainingCheck() RemainingCheck   { return contract.rules.remainingCheck }
func (contract Contract) NormalizedEmpty() NormalizedEmpty { return contract.rules.normalizedEmpty }

// IsWhitespace reports whether scalar is whitespace for every string contract.
func IsWhitespace(scalar rune) bool { return inRanges(whitespaceRanges, scalar) }

func inRanges(ranges [][2]rune, scalar rune) bool {
	for _, current := range ranges {
		if scalar < current[0] {
			return false
		}
		if scalar <= current[1] {
			return true
		}
	}
	return false
}

`)
	for name, ranges := range orderedRanges(registry) {
		fmt.Fprintf(&buffer, "var %s = [][2]rune{", name)
		for _, current := range ranges {
			fmt.Fprintf(&buffer, "{0x%04X, 0x%04X},", current[0], current[1])
		}
		buffer.WriteString("}\n\n")
	}
	buffer.WriteString("var (\n")
	for _, contract := range registry.Contracts {
		fmt.Fprintf(&buffer, "\t%s = Contract{&contractRules{\n\t\tid: %s,\n", goExportedToken(contract.ID), strconv.Quote(contract.ID))
		if contract.UnicodeNormalization == "nfc" {
			buffer.WriteString("\t\tnfc: true,\n")
		}
		if contract.LineEndings == "lf" {
			buffer.WriteString("\t\tlineFeeds: true,\n")
		}
		if len(contract.PermittedControls) > 0 {
			buffer.WriteString("\t\tpermittedControls: []rune{")
			for _, permitted := range contract.PermittedControls {
				fmt.Fprintf(&buffer, "0x%02X,", permitted)
			}
			buffer.WriteString("},\n")
		}
		if contract.OuterWhitespace == "trim" {
			buffer.WriteString("\t\ttrims: true,\n")
		}
		if contract.InnerWhitespace == "collapse" {
			buffer.WriteString("\t\tcollapses: true,\n")
		}
		if contract.MinScalars > 0 {
			fmt.Fprintf(&buffer, "\t\tminScalars: %d,\n", contract.MinScalars)
		}
		fmt.Fprintf(&buffer, "\t\tmaxScalars: %d,\n", contract.MaxScalars)
		if contract.RemainingCheck != "none" {
			fmt.Fprintf(&buffer, "\t\tremainingCheck: Check%s,\n", goExportedToken(contract.RemainingCheck))
		}
		fmt.Fprintf(&buffer, "\t\tnormalizedEmpty: Empty%s,\n\t}}\n", goExportedToken(contract.NormalizedEmpty))
	}
	buffer.WriteString(")\n\nvar contracts = []Contract{\n")
	for _, contract := range registry.Contracts {
		fmt.Fprintf(&buffer, "\t%s,\n", goExportedToken(contract.ID))
	}
	buffer.WriteString(`}

// LookupContract returns the registered contract that id names. It is for an
// identifier that arrives as data, such as a view field's declaration; code
// that knows its contract names the variable.
func LookupContract(id string) (Contract, bool) {
	for _, contract := range contracts {
		if contract.rules.id == id {
			return contract, true
		}
	}
	return Contract{}, false
}
`)
	formatted, err := format.Source(buffer.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated string-contract registry: %w", err)
	}
	return formatted, nil
}

func orderedRanges(registry stringContractRegistry) func(func(string, [][2]rune) bool) {
	return func(yield func(string, [][2]rune) bool) {
		if yield("whitespaceRanges", registry.WhitespaceRanges) {
			yield("controlRanges", registry.ControlRanges)
		}
	}
}

func renderStringContractsTypeScript(registry stringContractRegistry, corpus stringContractCorpus) ([]byte, []byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString("// Code generated by tools/contractgen; DO NOT EDIT.\n\n")
	for _, declaration := range []struct {
		name  string
		value any
	}{{"whitespaceRanges", registry.WhitespaceRanges}, {"controlRanges", registry.ControlRanges}} {
		encoded, err := json.Marshal(declaration.value)
		if err != nil {
			return nil, nil, err
		}
		fmt.Fprintf(&buffer, "export const %s: readonly (readonly [number, number])[] = %s;\n\n", declaration.name, encoded)
	}
	buffer.WriteString("export type StringContractId =\n")
	for _, contract := range registry.Contracts {
		fmt.Fprintf(&buffer, "  | %s\n", strconv.Quote(contract.ID))
	}
	buffer.WriteString(`  ;

export type StringContractRules = Readonly<{
  nfc: boolean;
  lineFeeds: boolean;
  permittedControls: readonly number[];
  trims: boolean;
  collapses: boolean;
  minScalars: number;
  maxScalars: number;
  remainingCheck: "none" | "email_address" | "timezone_name" | "not_only_whitespace" | "identifier_class";
  normalizedEmpty: "clears" | "binding" | "invalid" | "value";
}>;

export const stringContracts: Readonly<Record<StringContractId, StringContractRules>> = {
`)
	for _, contract := range registry.Contracts {
		permitted, err := json.Marshal(append([]rune{}, contract.PermittedControls...))
		if err != nil {
			return nil, nil, err
		}
		fmt.Fprintf(&buffer, "  %s: { nfc: %t, lineFeeds: %t, permittedControls: %s, trims: %t, collapses: %t, minScalars: %d, maxScalars: %d, remainingCheck: %q, normalizedEmpty: %q },\n",
			contract.ID, contract.UnicodeNormalization == "nfc", contract.LineEndings == "lf", permitted,
			contract.OuterWhitespace == "trim", contract.InnerWhitespace == "collapse",
			contract.MinScalars, contract.MaxScalars, contract.RemainingCheck, contract.NormalizedEmpty)
	}
	buffer.WriteString("};\n")

	type projectedCase struct {
		CaseID     string                  `json:"caseId"`
		ContractID string                  `json:"contractId"`
		Input      []stringContractSegment `json:"input"`
		Outcome    string                  `json:"outcome"`
		Value      []stringContractSegment `json:"value"`
	}
	cases := make([]projectedCase, 0, len(corpus.Cases))
	for _, current := range corpus.Cases {
		cases = append(cases, projectedCase(current))
	}
	encoded, err := json.Marshal(cases)
	if err != nil {
		return nil, nil, err
	}
	source := fmt.Sprintf(`// Code generated by tools/contractgen; DO NOT EDIT.
import type { StringContractId } from "./string-contracts.js";

type Text = readonly Readonly<{ text: string; repeat: number }>[];

export const stringContractCases: readonly Readonly<{
  caseId: string;
  contractId: StringContractId;
  input: Text;
  outcome: "value" | "empty" | "control" | "length" | "form";
  value: Text | null;
}>[] = %s;
`, encoded)
	return buffer.Bytes(), []byte(source), nil
}
