package runtime_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestFullTextSubstrateMatchesTheQuery checks the database half of Core 01
// REQ-01-042's full_text on every code point PostgreSQL text can hold. The
// separator the query engine splits stored text on takes exactly the code
// points viewquery leaves out of a token, and the SQL that folds a stored
// value folds every scalar, including non-token symbols, to what viewquery folds it to, so a row
// token and a query token are equal exactly when the query side says they
// are. The two comparison keys that the database holds in unique indexes, of an
// alias or tag label and of an email address, are checked the same way. A Unicode upgrade on either side fails here and names what changed.
func TestFullTextSubstrateMatchesTheQuery(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "full-text-substrate")
	var args []any
	fold := querypage.FoldSQL(sqlshape.Literal("chr(cp)"))
	args = append(args, fieldnorm.TokenSeparatorPattern())
	statement := fmt.Sprintf(`SELECT cp, chr(cp) ~ ('^' || $%d || '$'), %s, public.cartulary_text_fold_key_v1(chr(cp)), lower(chr(cp) COLLATE "C")
  FROM generate_series(1, 1114111) AS cp
 WHERE cp NOT BETWEEN 55296 AND 57343`, len(args), sqlshape.Text(fold))
	rows, err := harness.DB.Query(ctx, statement, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var mismatches []string
	seen := 0
	for rows.Next() {
		var (
			codePoint                 int32
			separator                 bool
			folded, labelKey, address string
		)
		if err := rows.Scan(&codePoint, &separator, &folded, &labelKey, &address); err != nil {
			t.Fatal(err)
		}
		seen++
		r := rune(codePoint)
		token := fieldnorm.IsTokenRune(r)
		switch {
		case separator == token:
			mismatches = append(mismatches, fmt.Sprintf("U+%04X: the database splits on it %t, the query %t", r, separator, !token))
		case labelKey != fieldnorm.TextSortKey(string(r)):
			mismatches = append(mismatches, fmt.Sprintf("U+%04X: label key %q, want %q", r, labelKey, fieldnorm.TextSortKey(string(r))))
		case address != fieldnorm.EmailAddressKey(string(r)):
			mismatches = append(mismatches, fmt.Sprintf("U+%04X: email address key %q, want %q", r, address, fieldnorm.EmailAddressKey(string(r))))
		case folded != fieldnorm.FoldCase(string(r)):
			mismatches = append(mismatches, fmt.Sprintf("U+%04X: the database folds it to %+q, the query to %+q", r, folded, fieldnorm.FoldCase(string(r))))
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if want := int(utf8.MaxRune) - 2048; seen != want {
		t.Fatalf("checked %d code points, want %d", seen, want)
	}
	if len(mismatches) > 0 {
		t.Fatalf("%d code points differ:\n%s", len(mismatches), strings.Join(mismatches[:min(len(mismatches), 40)], "\n"))
	}
}
