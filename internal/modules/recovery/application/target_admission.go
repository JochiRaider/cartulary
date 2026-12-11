package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

const (
	RestoreTargetMarkerSchemaID         = "cartulary.restore_target_marker.v5"
	restoreTargetMarkerMaximumLifetime  = 24 * time.Hour
	restoreTargetServingLeaseAcquireMax = time.Second

	RestoreTargetPurpose             = "restore_target"
	RestoreVerificationTargetPurpose = "restore_verification_target"
)

var ErrTargetServingLeaseLost = errors.New("restore target serving lease lost")
var errTargetMarkerExpired = errors.New("restore target marker has expired")

type RestoreTargetMarker struct {
	ApplicationCryptoFormat string                        `json:"application_crypto_format"`
	SchemaID                string                        `json:"schema_id"`
	Purpose                 string                        `json:"purpose"`
	TargetGenerationID      string                        `json:"target_generation_id"`
	BindingDigests          recovery.TargetBindingDigests `json:"binding_digests"`
	IssuedAt                string                        `json:"issued_at"`
	ExpiresAt               string                        `json:"expires_at"`
}

type TargetServingAdmission interface {
	recovery.TargetControlCapability
	// Release settles the admission and preserves ErrTargetServingLeaseLost
	// when continuous ownership was lost, including on repeated calls.
	Release(context.Context) error
}

type TargetServingAdmissionFactory func(context.Context, PostgresPool, time.Duration, time.Duration) (TargetServingAdmission, error)

func admitRestoreTargetMarker(marker recovery.TargetMarker, purpose string, expected recovery.TargetBindingDigests, now time.Time) (uuid.UUID, error) {
	claims, err := parseTargetMarkerClaims(marker, purpose, expected)
	if err != nil {
		return uuid.Nil, err
	}
	if claims.issuedAt.After(now) {
		return uuid.Nil, errors.New("restore target marker is not currently valid")
	}
	if !claims.expiresAt.After(now) {
		return claims.generation, errTargetMarkerExpired
	}
	return claims.generation, nil
}

// A successful authenticated completion establishes the original operation's
// admission. Marker issuance may follow command start; later wall-clock expiry
// must not turn a completed exact retry into a new restore.
func admitCompletedTargetMarker(marker recovery.TargetMarker, purpose string, expected recovery.TargetBindingDigests, startedAt, completedAt time.Time) (uuid.UUID, error) {
	claims, err := parseTargetMarkerClaims(marker, purpose, expected)
	if err != nil {
		return uuid.Nil, err
	}
	if startedAt.IsZero() || completedAt.Before(startedAt) || claims.issuedAt.After(completedAt) || !claims.expiresAt.After(startedAt) {
		return uuid.Nil, errors.New("restore target marker does not overlap completed admission")
	}
	return claims.generation, nil
}

type targetMarkerClaims struct {
	generation uuid.UUID
	issuedAt   time.Time
	expiresAt  time.Time
}

func parseTargetMarkerClaims(stored recovery.TargetMarker, purpose string, expected recovery.TargetBindingDigests) (targetMarkerClaims, error) {
	if purpose != RestoreTargetPurpose && purpose != RestoreVerificationTargetPurpose {
		return targetMarkerClaims{}, fmt.Errorf("restore target marker purpose %q is invalid", purpose)
	}
	if err := strictjson.ValidateObject(stored.Body); err != nil {
		return targetMarkerClaims{}, fmt.Errorf("restore target marker is not strict JSON: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(stored.Body))
	decoder.DisallowUnknownFields()
	var marker RestoreTargetMarker
	if err := decoder.Decode(&marker); err != nil {
		return targetMarkerClaims{}, fmt.Errorf("decode restore target marker: %w", err)
	}
	if marker.ApplicationCryptoFormat != recovery.ApplicationCryptoFormatID || marker.SchemaID != RestoreTargetMarkerSchemaID || marker.Purpose != purpose {
		return targetMarkerClaims{}, errors.New("restore target marker has the wrong schema or purpose")
	}
	if stored.GenerationID == uuid.Nil {
		return targetMarkerClaims{}, errors.New("restore target generation proof is invalid")
	}
	markerGenerationID, err := uuid.Parse(marker.TargetGenerationID)
	if err != nil || markerGenerationID == uuid.Nil ||
		marker.TargetGenerationID != markerGenerationID.String() ||
		markerGenerationID != stored.GenerationID {
		return targetMarkerClaims{}, errors.New("restore target marker has the wrong target generation")
	}
	if marker.BindingDigests != expected ||
		!isLowerSHA256(marker.BindingDigests.DatabaseSHA256) ||
		!isLowerSHA256(marker.BindingDigests.ObjectStoreSHA256) || !isLowerSHA256(marker.BindingDigests.ReferencePackStorageSHA256) || !isLowerSHA256(marker.BindingDigests.ExportOutputsSHA256) {
		return targetMarkerClaims{}, errors.New("restore target marker has the wrong target binding")
	}
	issuedAt, err := parseCanonicalMarkerTime(marker.IssuedAt)
	if err != nil {
		return targetMarkerClaims{}, fmt.Errorf("restore target marker issued_at: %w", err)
	}
	expiresAt, err := parseCanonicalMarkerTime(marker.ExpiresAt)
	if err != nil {
		return targetMarkerClaims{}, fmt.Errorf("restore target marker expires_at: %w", err)
	}
	lifetime := expiresAt.Sub(issuedAt)
	if lifetime <= 0 || lifetime > restoreTargetMarkerMaximumLifetime {
		return targetMarkerClaims{}, errors.New("restore target marker lifetime is invalid")
	}
	return targetMarkerClaims{generation: markerGenerationID, issuedAt: issuedAt, expiresAt: expiresAt}, nil
}

func isLowerSHA256(value string) bool {
	if len(value) != sha256.Size*2 {
		return false
	}
	decoded, err := hex.DecodeString(value)
	return err == nil && hex.EncodeToString(decoded) == value
}

func parseCanonicalMarkerTime(value string) (time.Time, error) {
	if !strings.HasSuffix(value, "Z") {
		return time.Time{}, errors.New("timestamp must use UTC Z form")
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, err
	}
	if parsed.UTC().Format(time.RFC3339Nano) != value {
		return time.Time{}, errors.New("timestamp is not canonical")
	}
	return parsed.UTC(), nil
}

// prepareTargetMarker keeps a current marker, renews an expired one with its
// generation, and issues a new generation only for an unissued marker. Renewal
// and issuance both follow the owner's inspection of pristine state under
// exclusive admission.
func prepareTargetMarker(current recovery.TargetMarker, readErr error, purpose string, expected recovery.TargetBindingDigests, now time.Time, pristine func() error, publish func(previous, next recovery.TargetMarker) error) (uuid.UUID, error) {
	var generation uuid.UUID
	switch {
	case readErr == nil:
		var err error
		generation, err = admitRestoreTargetMarker(current, purpose, expected, now)
		if err == nil {
			return generation, nil
		}
		if !errors.Is(err, errTargetMarkerExpired) {
			return uuid.Nil, err
		}
	case errors.Is(readErr, recovery.ErrTargetMarkerNotIssued):
		current = recovery.TargetMarker{}
		generation = uuid.New()
	default:
		return uuid.Nil, readErr
	}
	if pristine == nil || publish == nil {
		return uuid.Nil, errors.New("target proof preparation unavailable")
	}
	if err := pristine(); err != nil {
		return uuid.Nil, err
	}
	marker := RestoreTargetMarker{ApplicationCryptoFormat: recovery.ApplicationCryptoFormatID, SchemaID: RestoreTargetMarkerSchemaID, Purpose: purpose, TargetGenerationID: generation.String(), BindingDigests: expected, IssuedAt: now.UTC().Format(time.RFC3339Nano), ExpiresAt: now.UTC().Add(restoreTargetMarkerMaximumLifetime).Format(time.RFC3339Nano)}
	body, err := canonicaljson.Marshal(marker)
	if err != nil {
		return uuid.Nil, err
	}
	prepared := recovery.TargetMarker{GenerationID: generation, Body: body}
	if _, err := admitRestoreTargetMarker(prepared, purpose, expected, now); err != nil {
		return uuid.Nil, err
	}
	if err := publish(current, prepared); err != nil {
		return uuid.Nil, err
	}
	return generation, nil
}
