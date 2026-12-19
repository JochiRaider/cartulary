package listquery

import (
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

func TestParseNormalizesSearchAndFilters(t *testing.T) {
	result, queryErr := Parse("search=Beta+alpha+alpha&status=active&limit=1", Config{
		Search: true,
		ExactFilters: map[string]ExactFilter{
			"status": {Allowed: []string{"active", "closed"}},
		},
	})
	if queryErr != nil {
		t.Fatalf("parse valid list query: %#v", queryErr)
	}
	if result.Scope["search"] != "alpha beta" {
		t.Fatalf("unexpected canonical search: %#v", result.Scope)
	}
	if result.Scope["status"] != "active" {
		t.Fatalf("unexpected status scope: %#v", result.Scope)
	}
	if result.Values.Get("limit") != "1" {
		t.Fatalf("pagination members must remain available: %#v", result.Values)
	}
}

func TestParseRejectsListQueryFailures(t *testing.T) {
	// Sixteen search tokens are accepted; the 17-token case below is rejected.
	if _, queryErr := Parse("search="+strings.Join([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p"}, "+"), Config{Search: true}); queryErr != nil {
		t.Fatalf("16-token search must be accepted: %#v", queryErr)
	}
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"duplicate", "search=a&search=b", ReasonDuplicateQueryMember},
		{"duplicate precedes unknown", "unknown=value&status=active&status=closed", ReasonDuplicateQueryMember},
		{"duplicate precedes alias", "page=1&%75nknown=a&unknown=b", ReasonDuplicateQueryMember},
		{"malformed duplicate", "search=%ZZ&%73earch=b", ReasonDuplicateQueryMember},
		{"unrelated malformed value", "unknown=1&search=%&unknown=2", ReasonDuplicateQueryMember},
		{"invalid and escaped literal", "%ZZ=1&%25ZZ=2", ReasonUnknownQueryMember},
		{"duplicate invalid names", "%ZZ=1&%ZZ=2&page=1", ReasonDuplicateQueryMember},
		{"duplicate escaped names", "%25ZZ=1&%25%5AZ=2&page=1", ReasonDuplicateQueryMember},
		{"malformed unknown", "unexpected=%ZZ", ReasonUnknownQueryMember},
		{"malformed exact", "status=%ZZ", ReasonInvalidFilterValue},
		{"malformed search", "search=%ZZ", ReasonInvalidSearch},
		{"raw separator", "search=one;two", ReasonInvalidSearch},
		{"padded", "status=+active%20", ReasonInvalidFilterValue},
		{"padded Unicode", "status=active%C2%A0", ReasonInvalidFilterValue},
		{"unknown", "sort=title", ReasonUnknownQueryMember},
		{"invalid search", "search=%00", ReasonInvalidSearch},
		{"zero tokens", "search=---", ReasonInvalidSearch},
		{"token count", "search=" + strings.Join([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q"}, "+"), ReasonSearchTokenCountExceed},
		{"invalid exact filter", "status=open", ReasonInvalidFilterValue},
		{"comma filter", "status=active,closed", ReasonInvalidFilterValue},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, queryErr := Parse(tc.raw, Config{
				Search: true,
				ExactFilters: map[string]ExactFilter{
					"status": {Allowed: []string{"active", "closed"}},
				},
			})
			if queryErr == nil || queryErr.Kind != ErrorKindList || queryErr.ReasonCode != tc.want {
				t.Fatalf("unexpected error: %#v", queryErr)
			}
		})
	}
}

func TestParseRejectsPaginationAliasesAsPaginationErrors(t *testing.T) {
	for _, key := range []string{"page", "offset", "block_size", "page_size"} {
		for _, raw := range []string{key + "=2", key + "=2&unknown=1", "unknown=1&" + key + "=2&search=%01", "search=%ZZ&" + key + "=%", "%ZZ=1&%25ZZ=2&" + key + "=1", key + "=1&%25ZZ=1&%ZZ=2"} {
			_, queryErr := Parse(raw, Config{Search: true})
			if queryErr == nil || queryErr.Kind != ErrorKindPagination || queryErr.ReasonCode != pagination.ReasonInvalidLimit {
				t.Fatalf("%s: unexpected alias error: %#v", raw, queryErr)
			}
		}
	}
}

func TestMatchSearchTokensUsesSourceFieldTokens(t *testing.T) {
	var match SearchMatcher
	tokens := []string{"a", "al", "café"}
	match.Reset(tokens)
	if match.Include("alpha") || !match.Include("Cafe\u0301") {
		t.Fatal("prefixes must accumulate across NFC source fields")
	}
	match.Reset(tokens)
	if match.Include("café") || !match.Include("ALPHA") {
		t.Fatal("reset must isolate resources and leave the query untouched")
	}
	uuidTokens, queryErr := NormalizeSearch("d56d8685-f36e-448c-8f44-bd2978aa26d8")
	if queryErr != nil {
		t.Fatalf("normalize uuid search: %#v", queryErr)
	}
	if !MatchSearchTokens(uuidTokens, "d56d8685-f36e-448c-8f44-bd2978aa26d8") {
		t.Fatal("full hyphenated UUID search must match UUID source-field tokens")
	}
	if MatchSearchTokens(uuidTokens, "d56d8685-f36e-448c-8f44-000000000000") {
		t.Fatal("every query token must match at least one source token")
	}

	emailTokens, queryErr := NormalizeSearch("ADMIN.User Example")
	if queryErr != nil {
		t.Fatalf("normalize email search: %#v", queryErr)
	}
	if !MatchSearchTokens(emailTokens, "admin.user@example.test") {
		t.Fatal("dotted email source fields must match their source tokens")
	}

	keyTokens, queryErr := NormalizeSearch("IR-SEARCH-001")
	if queryErr != nil {
		t.Fatalf("normalize incident key search: %#v", queryErr)
	}
	if !MatchSearchTokens(keyTokens, "IR-SEARCH-001") {
		t.Fatal("hyphenated keys must match their source tokens")
	}

	accentTokens, queryErr := NormalizeSearch("café")
	if queryErr != nil {
		t.Fatalf("normalize accented search: %#v", queryErr)
	}
	if !MatchSearchTokens(accentTokens, "CAFÉ") {
		t.Fatal("case folding must remain locale independent for source tokens")
	}
	if MatchSearchTokens(accentTokens, "CAFE") {
		t.Fatal("diacritics must remain significant")
	}
}
