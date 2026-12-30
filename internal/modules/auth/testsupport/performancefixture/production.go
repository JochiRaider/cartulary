package performancefixture

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type ProductionApplication struct {
	actor authn.UserRecord
	store *authn.Store
	now   func() time.Time
}

func NewProductionApplication(pool dbport.DB, actor authn.UserRecord) (*ProductionApplication, error) {
	if pool == nil {
		return nil, fmt.Errorf("auth performance fixture Postgres is required")
	}
	if actor.ID.String() == "00000000-0000-0000-0000-000000000000" || !actor.IsActive || !actor.IsDeploymentAdmin {
		return nil, fmt.Errorf("auth performance fixture requires an active deployment-admin actor")
	}
	return &ProductionApplication{actor: actor, store: authn.NewStore(pool), now: time.Now}, nil
}

// CreateFixtureAnalyst creates an active local user from the same normalized
// fields and password policy that `POST /api/v1/users` admits, under the
// fixture's own receipt. The Auth adapter evidence row compares the result with
// a route-created user.
func (a *ProductionApplication) CreateFixtureAnalyst(ctx context.Context, request CreateFixtureAnalystRequest) (Account, error) {
	email, _, ok := authn.NormalizeEmailAddress(request.Email)
	if !ok {
		return Account{}, fmt.Errorf("normalize fixture analyst email")
	}
	displayName, ok := fieldnorm.RequiredText(stringcontracts.DisplayNameLineV1, request.DisplayName)
	if !ok {
		return Account{}, fmt.Errorf("normalize fixture analyst display name")
	}
	// HashPassword applies the password provision policy before hashing.
	passwordHash, err := authn.HashPassword(ctx, request.InitialPassword)
	if err != nil {
		return Account{}, err
	}
	fingerprint := sha256.Sum256([]byte(email))
	clientTxnID := "performance-fixture-background-user-" + hex.EncodeToString(fingerprint[:8])
	payload, err := json.Marshal(map[string]any{
		"auth_kind":           "local",
		"display_name":        displayName,
		"email_digest":        hex.EncodeToString(fingerprint[:]),
		"is_deployment_admin": request.IsDeploymentAdmin,
		"mfa_required":        request.MFARequired,
		"password_hash":       passwordHash,
	})
	if err != nil {
		return Account{}, err
	}
	requestHash := sha256.Sum256(payload)
	result, err := a.store.CreateUser(
		ctx,
		a.actor,
		email,
		displayName,
		passwordHash,
		request.MFARequired,
		request.IsDeploymentAdmin,
		clientTxnID,
		requestHash[:],
		"req-"+clientTxnID,
		a.now().UTC(),
	)
	// The request hash covers the salted password hash, so a reused receipt
	// never replays: creating an analyst whose receipt is already committed
	// conflicts.
	if errors.Is(err, authn.ErrClientTxnConflict) {
		return Account{}, fmt.Errorf("fixture analyst receipt %s was already committed: %w", clientTxnID, err)
	}
	if err != nil {
		return Account{}, err
	}
	return Account{UserID: result.User.ID.String()}, nil
}
