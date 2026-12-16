package authn

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestLoginNormalizationAndPasswordExactness(t *testing.T) {
	normalized, comparison, ok := NormalizeEmailAddress(" \u00a0Analyst@Example.Test\t")
	if !ok {
		t.Fatal("expected email normalization to succeed")
	}
	if normalized != "Analyst@Example.Test" {
		t.Fatalf("unexpected normalized email: got %q", normalized)
	}
	if comparison != "analyst@example.test" {
		t.Fatalf("unexpected email comparison key: got %q", comparison)
	}

	password := "  parol\u00e9 secret  "
	accepted, err := ValidatePasswordProvision(password)
	if err != nil {
		t.Fatalf("validate password: %v", err)
	}
	if accepted != password {
		t.Fatalf("password should remain exact after validation: got %q want %q", accepted, password)
	}

	hash, err := HashPassword(context.Background(), password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	if ok, err := VerifyPasswordHash(context.Background(), hash, password); err != nil || !ok {
		t.Fatalf("expected exact password match to verify, ok=%v err=%v", ok, err)
	}
	if ok, err := VerifyPasswordHash(context.Background(), hash, "parol\u00e9 secret"); err != nil {
		t.Fatalf("verify trimmed password: %v", err)
	} else if ok {
		t.Fatal("expected trimmed password to fail exact verification")
	}
}

// REQ-01-489 and REQ-01-497 reject only C0/C1 controls; Unicode format
// characters such as ZWNJ and ZWJ remain source data.
func TestWritableStringContractsRejectOnlyC0C1Controls(t *testing.T) {
	for _, tc := range []struct {
		name, raw, normalized, comparison string
		ok                                bool
	}{
		{"ZWNJ local part", " Ana\u200Clyst@Example.Test ", "Ana\u200Clyst@Example.Test", "ana\u200Clyst@example.test", true},
		{"emoji ZWJ sequence", "\U0001F469\u200D\U0001F4BB@example.test", "\U0001F469\u200D\U0001F4BB@example.test", "\U0001F469\u200D\U0001F4BB@example.test", true},
		{"C1 NEL", "analyst\u0085@example.test", "", "", false},
		{"C0 BEL", "analyst\u0007@example.test", "", "", false},
		{"DEL", "analyst\u007F@example.test", "", "", false},
		{"interior whitespace", "ana lyst@example.test", "", "", false},
	} {
		t.Run("email "+tc.name, func(t *testing.T) {
			normalized, comparison, ok := NormalizeEmailAddress(tc.raw)
			if ok != tc.ok || normalized != tc.normalized || comparison != tc.comparison {
				t.Fatalf("NormalizeEmailAddress(%q) = %q, %q, %v; want %q, %q, %v", tc.raw, normalized, comparison, ok, tc.normalized, tc.comparison, tc.ok)
			}
		})
	}

	for _, tc := range []struct {
		name, raw, normalized string
		ok                    bool
	}{
		{"ZWNJ", " \u2003Cafe\u0301  Zoe\u200Cy\u2003 ", "Café  Zoe\u200Cy", true},
		{"emoji ZWJ sequence", "Analyst \U0001F469\u200D\U0001F4BB", "Analyst \U0001F469\u200D\U0001F4BB", true},
		{"format characters count as scalars", strings.Repeat("a\u200D", 128), strings.Repeat("a\u200D", 128), true},
		{"over the scalar bound", strings.Repeat("a\u200D", 128) + "a", "", false},
		{"C1 NEL", "Ana\u0085Lyst", "", false},
		{"C0 BEL", "Ana\u0007Lyst", "", false},
		{"DEL", "Ana\u007FLyst", "", false},
		{"whitespace only", " \u2003 ", "", false},
	} {
		t.Run("display name "+tc.name, func(t *testing.T) {
			normalized, ok := NormalizeDisplayNameLine(tc.raw)
			if ok != tc.ok || normalized != tc.normalized {
				t.Fatalf("NormalizeDisplayNameLine(%q) = %q, %v; want %q, %v", tc.raw, normalized, ok, tc.normalized, tc.ok)
			}
		})
	}

	// A client_txn_id is bounded in UTF-8 bytes, not scalars, and is never
	// normalized: surrounding spaces and format characters are its own.
	for _, tc := range []struct {
		name, raw string
		ok        bool
	}{
		{"at the byte bound", strings.Repeat("k", ClientTxnIDMaxBytes), true},
		{"a two-byte scalar ending at the bound", strings.Repeat("k", ClientTxnIDMaxBytes-2) + "é", true},
		{"a two-byte scalar crossing the bound", strings.Repeat("k", ClientTxnIDMaxBytes-1) + "é", false},
		{"one byte over", strings.Repeat("k", ClientTxnIDMaxBytes+1), false},
		{"surrounding spaces and ZWJ", " key\u200Dpart ", true},
		{"empty", "", false},
		{"whitespace only", " \u2003\t ", false},
		{"C0 NUL", "a\u0000b", false},
		{"C0 BEL", "a\u0007b", false},
		{"DEL", "a\u007Fb", false},
		{"C1 NEL", "a\u0085b", false},
		{"invalid UTF-8", "a\xffb", false},
	} {
		t.Run("client_txn_id "+tc.name, func(t *testing.T) {
			if ok := ValidClientTxnID(tc.raw); ok != tc.ok {
				t.Fatalf("ValidClientTxnID(%q) = %v, want %v", tc.raw, ok, tc.ok)
			}
		})
	}
}

func TestSessionTiming(t *testing.T) {
	now := time.Date(2026, time.April, 17, 12, 0, 0, 0, time.UTC)

	timing := NewSessionTiming(now)
	if !timing.AuthenticatedAt.Equal(now) {
		t.Fatalf("unexpected authenticated_at: got %s want %s", timing.AuthenticatedAt, now)
	}
	if !timing.LastQualifyingActivityAt.Equal(now) {
		t.Fatalf("unexpected last_qualifying_activity_at: got %s want %s", timing.LastQualifyingActivityAt, now)
	}
	if !timing.IdleExpiresAt.Equal(now.Add(30 * time.Minute)) {
		t.Fatalf("unexpected idle_expires_at: got %s", timing.IdleExpiresAt)
	}
	if !timing.AbsoluteExpiresAt.Equal(now.Add(12 * time.Hour)) {
		t.Fatalf("unexpected absolute_expires_at: got %s", timing.AbsoluteExpiresAt)
	}
	if !timing.SessionExpiresAt.Equal(now.Add(30 * time.Minute)) {
		t.Fatalf("unexpected session_expires_at: got %s", timing.SessionExpiresAt)
	}

	sliding := timing.Slide(now.Add(11*time.Hour + 45*time.Minute))
	if !sliding.IdleExpiresAt.Equal(now.Add(12*time.Hour + 15*time.Minute)) {
		t.Fatalf("unexpected slid idle_expires_at: got %s", sliding.IdleExpiresAt)
	}
	if !sliding.SessionExpiresAt.Equal(timing.AbsoluteExpiresAt) {
		t.Fatalf("session_expires_at must clamp to absolute expiry: got %s want %s", sliding.SessionExpiresAt, timing.AbsoluteExpiresAt)
	}

	regressed := sliding.Slide(sliding.LastQualifyingActivityAt.Add(-time.Minute))
	if !regressed.LastQualifyingActivityAt.Equal(sliding.LastQualifyingActivityAt) {
		t.Fatalf("slide must not regress last_qualifying_activity_at: got %s want %s", regressed.LastQualifyingActivityAt, sliding.LastQualifyingActivityAt)
	}
	if !regressed.IdleExpiresAt.Equal(sliding.IdleExpiresAt) {
		t.Fatalf("slide must not regress idle_expires_at: got %s want %s", regressed.IdleExpiresAt, sliding.IdleExpiresAt)
	}
	if !regressed.SessionExpiresAt.Equal(sliding.SessionExpiresAt) {
		t.Fatalf("slide must not regress session_expires_at: got %s want %s", regressed.SessionExpiresAt, sliding.SessionExpiresAt)
	}
}

func TestSelectSessionForConcurrencyLimitTieBreaks(t *testing.T) {
	now := time.Date(2026, time.April, 17, 12, 0, 0, 0, time.UTC)
	currentID := uuid.MustParse("00000000-0000-0000-0000-000000000009")
	victimID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	laterID := uuid.MustParse("00000000-0000-0000-0000-000000000002")

	victim, ok := SelectSessionForConcurrencyLimit([]SessionSummary{
		{
			SessionID:                currentID,
			LastQualifyingActivityAt: now.Add(-20 * time.Minute),
			AuthenticatedAt:          now.Add(-5 * time.Hour),
		},
		{
			SessionID:                laterID,
			LastQualifyingActivityAt: now.Add(-10 * time.Minute),
			AuthenticatedAt:          now.Add(-4 * time.Hour),
		},
		{
			SessionID:                victimID,
			LastQualifyingActivityAt: now.Add(-10 * time.Minute),
			AuthenticatedAt:          now.Add(-4 * time.Hour),
		},
	}, currentID)
	if !ok {
		t.Fatal("expected an eligible non-current session")
	}
	if victim.SessionID != victimID {
		t.Fatalf("unexpected concurrency victim: got %s want %s", victim.SessionID, victimID)
	}
}
