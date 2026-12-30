package fieldnorm

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	contractentities "github.com/JochiRaider/cartulary/internal/gen/contractentities"
	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"golang.org/x/text/unicode/norm"
)

// Entity comparison uses the database's Unicode 16 normalization identity.
// Keep this separate from request decoding, which owns retained request hashes.
type entityUnicodeContract struct {
	UnicodeVersion   string            `json:"unicode_version"`
	AssignedRanges   [][2]rune         `json:"assigned_ranges"`
	CombiningClasses map[rune]uint8    `json:"combining_classes"`
	Lowercase        entityCaseMapping `json:"lowercase"`
	SIDUppercase     entityCaseMapping `json:"sid_uppercase"`
	RejectedRanges   [][2]rune         `json:"identifier_rejected_ranges"`
	WhitespaceRanges [][2]rune         `json:"whitespace_ranges"`
}

type entityCaseMapping struct {
	Source string `json:"source"`
	Target string `json:"target"`
	values map[rune]rune
}

var entityUnicode = sync.OnceValue(loadEntityUnicode)

func loadEntityUnicode() entityUnicodeContract {
	var contract entityUnicodeContract
	artifact := contractentities.Index["contracts/entities/identifier-unicode.v1.json"]
	if err := json.Unmarshal([]byte(artifact.JSON), &contract); err != nil || contract.UnicodeVersion != "16.0.0" {
		panic("invalid Entities Unicode contract")
	}
	for _, mapping := range []*entityCaseMapping{&contract.Lowercase, &contract.SIDUppercase} {
		sources, targets := []rune(mapping.Source), []rune(mapping.Target)
		if len(sources) != len(targets) || len(sources) == 0 {
			panic("invalid Entities casing projection")
		}
		mapping.values = make(map[rune]rune, len(sources))
		for index, source := range sources {
			mapping.values[source] = targets[index]
		}
	}
	return contract
}

func (contract entityUnicodeContract) assigned(value rune) bool {
	return entityRangeContains(contract.AssignedRanges, value)
}

func entityRangeContains(ranges [][2]rune, value rune) bool {
	index := sort.Search(len(ranges), func(index int) bool {
		return ranges[index][1] >= value
	})
	return index < len(ranges) && ranges[index][0] <= value
}

func entityWhitespace(value rune) bool {
	return entityRangeContains(entityUnicode().WhitespaceRanges, value)
}

// NormalizeEntityAliasText retains alias_text_v1 case, C0/C1 policy and length,
// with the same NFC identity as the Entities source constraint.
func NormalizeEntityAliasText(raw string) (string, bool) {
	normalized, outcome := normalizeContractText(stringcontracts.AliasTextV1, raw, entityNFC)
	return normalized, outcome == TextValue
}

func normalizeEntityIdentifier(raw string) (string, bool) {
	if !utf8.ValidString(raw) {
		return "", false
	}
	value := entityNFC(strings.TrimFunc(raw, entityWhitespace))
	if value == "" {
		return "", false
	}
	for _, scalar := range value {
		if entityRangeContains(entityUnicode().RejectedRanges, scalar) {
			return "", false
		}
	}
	return value, true
}

func (mapping entityCaseMapping) apply(value string) string {
	return strings.Map(func(scalar rune) rune {
		if mapped, found := mapping.values[scalar]; found {
			return mapped
		}
		return scalar
	}, value)
}

// Normalize assigned scalars, order combining sequences, compose unblocked pairs.
// Pair normalization cannot insert x/text's stream-safe CGJ into long sequences.
// Unassigned Unicode 16 scalars stay inert starters in newer runtimes. Unicode
// normalization stability preserves decomposition/composition of the assigned
// repertoire; the contract owns assignment and canonical combining classes.
func entityNFC(raw string) string {
	return composeScalars(raw,
		func(scalar rune) uint8 { return entityUnicode().CombiningClasses[scalar] },
		entityUnicode().assigned,
	)
}

// composeScalars returns the Unicode NFC of raw under one version's combining
// classes and assigned repertoire. It decomposes, orders and composes scalar
// by scalar, so it never adds a stream-safe separator.
func composeScalars(raw string, combiningClass func(rune) uint8, assigned func(rune) bool) string {
	if strings.IndexFunc(raw, func(value rune) bool { return value >= utf8.RuneSelf }) == -1 {
		return raw
	}
	decomposed := make([]rune, 0, utf8.RuneCountInString(raw))
	for _, scalar := range raw {
		if assigned(scalar) {
			decomposed = append(decomposed, []rune(norm.NFD.String(string(scalar)))...)
		} else {
			decomposed = append(decomposed, scalar)
		}
	}
	for start := 0; start < len(decomposed); {
		if combiningClass(decomposed[start]) == 0 {
			start++
			continue
		}
		end := start + 1
		for end < len(decomposed) && combiningClass(decomposed[end]) != 0 {
			end++
		}
		slices.SortStableFunc(decomposed[start:end], func(left, right rune) int {
			return int(combiningClass(left)) - int(combiningClass(right))
		})
		start = end
	}
	composed := make([]rune, 0, len(decomposed))
	starter, previousClass := -1, uint8(0)
	for _, scalar := range decomposed {
		class := combiningClass(scalar)
		if starter >= 0 && (previousClass == 0 || previousClass < class) &&
			assigned(scalar) && assigned(composed[starter]) {
			pair := []rune(norm.NFC.String(string([]rune{composed[starter], scalar})))
			if len(pair) == 1 {
				composed[starter] = pair[0]
				continue
			}
		}
		composed = append(composed, scalar)
		if class == 0 {
			starter = len(composed) - 1
		}
		previousClass = class
	}
	return string(composed)
}
