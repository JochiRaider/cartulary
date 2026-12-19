package listquery

import (
	"iter"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

const (
	ErrorKindList       = "list"
	ErrorKindPagination = "pagination"

	ReasonDuplicateQueryMember   = "duplicate_query_member"
	ReasonInvalidFilterRange     = "invalid_filter_range"
	ReasonInvalidFilterValue     = "invalid_filter_value"
	ReasonInvalidSearch          = "invalid_search"
	ReasonSearchTokenCountExceed = "search_token_count_exceeded"
	ReasonUnknownQueryMember     = "unknown_query_member"
)

type ExactFilter struct {
	Allowed []string
}

type RangeFilter struct{}

type Config struct {
	ExactFilters map[string]ExactFilter
	RangeFilters map[string]RangeFilter
	Search       bool
}

type Error struct {
	Kind       string
	ReasonCode string
}

type Result struct {
	Scope  map[string]string
	Values url.Values
}

func Parse(rawQuery string, config Config) (Result, *Error) {
	// ParseQuery drops pairs with bad value escapes. Retain the encoded
	// values until all names (including percent-encoded aliases) are known.
	members := make(map[string]string)
	malformed := make(map[string]struct{})
	for pair := range strings.SplitSeq(rawQuery, "&") {
		if pair == "" {
			continue
		}
		name, value, _ := strings.Cut(pair, "=")
		key, err := url.QueryUnescape(name)
		if err != nil {
			// Raw malformed names cannot alias a decoded literal percent.
			if _, duplicate := malformed[name]; duplicate {
				return Result{}, listError(ReasonDuplicateQueryMember)
			}
			malformed[name] = struct{}{}
			continue
		}
		if _, duplicate := members[key]; duplicate {
			return Result{}, listError(ReasonDuplicateQueryMember)
		}
		members[key] = value
	}
	// Classify the entire name set before checking values. An alias is a
	// pagination error even when an unknown name also appears.
	for key := range members {
		if isPaginationAlias(key) {
			return Result{}, paginationError(pagination.ReasonInvalidLimit)
		}
	}
	if len(malformed) != 0 {
		return Result{}, listError(ReasonUnknownQueryMember)
	}
	for key := range members {
		switch {
		case key == "limit" || key == "cursor_token":
			continue
		case key == "search" && config.Search:
			continue
		case hasExactFilter(config, key):
			continue
		case hasRangeFilter(config, key):
			continue
		default:
			return Result{}, listError(ReasonUnknownQueryMember)
		}
	}

	values := make(url.Values, len(members))
	scope := make(map[string]string)
	decode := func(key string) (string, bool) {
		encoded := members[key]
		value, err := url.QueryUnescape(encoded)
		if err != nil || strings.Contains(encoded, ";") || !utf8.ValidString(value) {
			return "", false
		}
		values.Set(key, value)
		return value, true
	}
	if config.Search {
		scope["search"] = ""
		if _, present := members["search"]; present {
			raw, ok := decode("search")
			if !ok {
				return Result{}, listError(ReasonInvalidSearch)
			}
			tokens, apiErr := NormalizeSearch(raw)
			if apiErr != nil {
				return Result{}, apiErr
			}
			scope["search"] = strings.Join(tokens, " ")
		}
	}
	for key, filter := range config.ExactFilters {
		scope[key] = ""
		if _, present := members[key]; !present {
			continue
		}
		raw, ok := decode(key)
		if !ok || !validFilterValue(raw) || !allowedExactValue(raw, filter.Allowed) {
			return Result{}, listError(ReasonInvalidFilterValue)
		}
		scope[key] = raw
	}
	for key := range config.RangeFilters {
		scope[key] = ""
		if _, present := members[key]; !present {
			continue
		}
		raw, ok := decode(key)
		value := strings.TrimSpace(raw)
		if !ok || !validFilterValue(value) {
			return Result{}, listError(ReasonInvalidFilterRange)
		}
		scope[key] = value
	}
	if _, present := members["limit"]; present {
		if _, ok := decode("limit"); !ok {
			return Result{}, paginationError(pagination.ReasonInvalidLimit)
		}
	}
	if _, present := members["cursor_token"]; present {
		if _, ok := decode("cursor_token"); !ok {
			return Result{}, paginationError(pagination.ReasonInvalidCursorToken)
		}
	}
	return Result{Scope: scope, Values: values}, nil
}

func NormalizeSearch(raw string) ([]string, *Error) {
	if !utf8.ValidString(raw) {
		return nil, listError(ReasonInvalidSearch)
	}
	normalized := norm.NFC.String(strings.TrimFunc(raw, unicode.IsSpace))
	if normalized == "" {
		return nil, nil
	}
	if countRunes(normalized) > 256 {
		return nil, listError(ReasonInvalidSearch)
	}
	for _, r := range normalized {
		if (r >= 0x00 && r <= 0x1F) || (r >= 0x7F && r <= 0x9F) {
			return nil, listError(ReasonInvalidSearch)
		}
	}

	tokenSet := make(map[string]struct{})
	for token := range searchTokens(normalized) {
		tokenSet[token] = struct{}{}
	}

	if len(tokenSet) == 0 {
		return nil, listError(ReasonInvalidSearch)
	}
	if len(tokenSet) > 16 {
		return nil, listError(ReasonSearchTokenCountExceed)
	}
	tokens := make([]string, 0, len(tokenSet))
	for token := range tokenSet {
		tokens = append(tokens, token)
	}
	slices.Sort(tokens)
	return tokens, nil
}

func MatchSearchTokens(tokens []string, values ...string) bool {
	var match SearchMatcher
	match.Reset(tokens)
	return match.Include(values...)
}

// SearchMatcher accumulates prefix matches over one resource's source
// fields. Only the unmatched query tokens survive a call to Include.
type SearchMatcher struct {
	remaining []string
}

func (m *SearchMatcher) Reset(tokens []string) {
	m.remaining = append(m.remaining[:0], tokens...)
}

func (m *SearchMatcher) Include(values ...string) bool {
	if len(m.remaining) == 0 {
		return true
	}
	for _, value := range values {
		for source := range searchTokens(value) {
			pending := m.remaining[:0]
			for _, token := range m.remaining {
				if !strings.HasPrefix(source, token) {
					pending = append(pending, token)
				}
			}
			m.remaining = pending
			if len(pending) == 0 {
				return true
			}
		}
	}
	return false
}

func searchTokens(value string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for word := range strings.FieldsFuncSeq(norm.NFC.String(value), func(r rune) bool {
			return !fieldnorm.IsTokenRune(r)
		}) {
			if !yield(fieldnorm.FoldCase(word)) {
				return
			}
		}
	}
}

func listError(reasonCode string) *Error {
	return &Error{Kind: ErrorKindList, ReasonCode: reasonCode}
}

func paginationError(reasonCode string) *Error {
	return &Error{Kind: ErrorKindPagination, ReasonCode: reasonCode}
}

func hasExactFilter(config Config, key string) bool {
	_, ok := config.ExactFilters[key]
	return ok
}

func hasRangeFilter(config Config, key string) bool {
	_, ok := config.RangeFilters[key]
	return ok
}

func isPaginationAlias(key string) bool {
	switch key {
	case "page", "offset", "page_size", "block_size":
		return true
	default:
		return false
	}
}

func validFilterValue(value string) bool {
	if value == "" || value == "null" {
		return false
	}
	if strings.Contains(value, ",") {
		return false
	}
	if strings.HasPrefix(value, "[") || strings.HasSuffix(value, "]") {
		return false
	}
	return true
}

func allowedExactValue(value string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	return slices.Contains(allowed, value)
}

func countRunes(value string) int {
	count := 0
	for range value {
		count++
	}
	return count
}
