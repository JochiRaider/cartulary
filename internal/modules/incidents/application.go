package incidents

import (
	"context"
	"errors"
	"reflect"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/workbook/startup/bootstrapport"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// Application is the Incidents application boundary. It owns transaction and
// policy coordination while the private repository owns persistence details.
type Application struct {
	pool                dbport.DB
	authStore           *authn.Store
	repository          *repository
	admission           *admission.Checker
	preferenceBootstrap bootstrapport.Writer
	now                 func() time.Time
}

type ApplicationDependencies struct {
	Postgres            dbport.DB
	PreferenceBootstrap bootstrapport.Writer
	Now                 func() time.Time
}

// These values are persisted with public idempotency payloads and therefore
// remain stable even though HTTP response selection belongs to httpapi.
const (
	persistedSuccessStatus = 200
	persistedCreatedStatus = 201
)

func NewApplication(dependencies ApplicationDependencies) (*Application, error) {
	if isNilApplicationDependency(dependencies.Postgres) {
		return nil, errors.New("incidents: Postgres dependency is required")
	}
	if isNilApplicationDependency(dependencies.PreferenceBootstrap) {
		return nil, errors.New("incidents: workbook preference bootstrap dependency is required")
	}
	if dependencies.Now == nil {
		return nil, errors.New("incidents: mutation clock dependency is required")
	}
	return &Application{
		pool:                dependencies.Postgres,
		authStore:           authn.NewStore(dependencies.Postgres),
		repository:          newRepository(dependencies.Postgres),
		admission:           admission.NewChecker(dependencies.Postgres),
		preferenceBootstrap: dependencies.PreferenceBootstrap,
		now:                 dependencies.Now,
	}, nil
}

// createMemberTx is the one place an incident membership is created: the
// membership route, incident creation and incident-bundle import all call it.
// It inserts the membership and, in the same transaction, gives the member
// their per-user Workbook preference object, so every current member has one
// (REQ-01-132, REQ-01-150). An object that remains from an earlier membership
// is left unchanged.
func createMemberTx(
	ctx context.Context,
	tx pgx.Tx,
	preferences bootstrapport.Writer,
	params createMembershipPersistenceParams,
) (MembershipRecord, error) {
	membership, err := newRepository(tx).createMembership(ctx, params)
	if err != nil {
		return MembershipRecord{}, err
	}
	if err := preferences.EnsureMemberTx(ctx, tx, bootstrapport.MemberInput{
		IncidentID:      params.IncidentID,
		UserID:          params.UserID,
		CommitTimestamp: params.JoinedAt,
	}); err != nil {
		return MembershipRecord{}, err
	}
	return membership, nil
}

func isNilApplicationDependency(dependency any) bool {
	if dependency == nil {
		return true
	}
	value := reflect.ValueOf(dependency)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func (a *Application) recordedMutationTime() (time.Time, error) {
	if a == nil || a.now == nil {
		return time.Time{}, errInvalidMutationTime
	}
	recorded := a.now().UTC().Truncate(time.Microsecond)
	if recorded.IsZero() {
		return time.Time{}, errInvalidMutationTime
	}
	return recorded, nil
}
