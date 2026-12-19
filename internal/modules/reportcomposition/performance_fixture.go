package reportcomposition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// PerformanceFixtureContribution creates the decks of a performance fixture.
// It is not exposed by HTTP; the snapshot builder owns the whole disposable
// database. A deck passes the create route's body admission and mutation, so
// it is stored, receipted and announced exactly as a created deck is.
type PerformanceFixtureContribution struct {
	db    dbport.DB
	store *compositionStore
}

// NewPerformanceFixtureContribution returns nil without a database or an
// intent appender. Creating a deck admits no export Job.
func NewPerformanceFixtureContribution(db dbport.DB, intents ResourceIntentAppender) *PerformanceFixtureContribution {
	if db == nil || intents == nil {
		return nil
	}
	return &PerformanceFixtureContribution{db: db, store: newCompositionStore(db, intents, nil)}
}

// PerformanceFixtureDeck is one deck to create, by an actor in an incident.
type PerformanceFixtureDeck struct {
	ActorUserID uuid.UUID
	IncidentID  uuid.UUID
	Title       string
	Document    Deck
	Now         time.Time
}

// PerformanceFixtureDeckResult names the created deck and its stored digest.
type PerformanceFixtureDeckResult struct {
	CompositionID  uuid.UUID
	DocumentSHA256 string
}

// CreatePerformanceFixtureDeck creates the first deck of an incident.
func (c *PerformanceFixtureContribution) CreatePerformanceFixtureDeck(ctx context.Context, deck PerformanceFixtureDeck) (PerformanceFixtureDeckResult, error) {
	if c == nil || deck.ActorUserID == uuid.Nil || deck.IncidentID == uuid.Nil || deck.Now.IsZero() {
		return PerformanceFixtureDeckResult{}, errors.New("report composition fixture deck is invalid")
	}
	var existing int
	if err := c.db.QueryRow(ctx, `SELECT COUNT(*) FROM report_compositions WHERE incident_id = $1`, deck.IncidentID).Scan(&existing); err != nil {
		return PerformanceFixtureDeckResult{}, err
	}
	if existing != 0 {
		return PerformanceFixtureDeckResult{}, errors.New("report composition fixture requires an incident without decks")
	}
	members := make(map[string]json.RawMessage, 3)
	for name, value := range map[string]any{"client_txn_id": uuid.NewString(), "title": deck.Title, "document": deck.Document} {
		encoded, err := json.Marshal(value)
		if err != nil {
			return PerformanceFixtureDeckResult{}, err
		}
		members[name] = encoded
	}
	body, rejected := admitBody(members)
	if rejected != nil {
		return PerformanceFixtureDeckResult{}, fmt.Errorf("admit report composition fixture deck: %w", rejected)
	}
	request, err := decodeCreateRequest(body)
	if err != nil {
		return PerformanceFixtureDeckResult{}, fmt.Errorf("decode report composition fixture deck: %w", err)
	}
	created, err := c.store.createDeck(ctx, deck.IncidentID, deck.ActorUserID, request, deck.Now.UTC())
	if err != nil {
		return PerformanceFixtureDeckResult{}, fmt.Errorf("create report composition fixture deck: %w", err)
	}
	view, ok := created.payload.(resourceView)
	if !ok || created.status != http.StatusCreated || view.CompositionID == uuid.Nil || view.DraftVersion != 1 {
		return PerformanceFixtureDeckResult{}, errors.New("report composition fixture create returned an invalid deck")
	}
	return PerformanceFixtureDeckResult{CompositionID: view.CompositionID, DocumentSHA256: view.DocumentSHA256}, nil
}
