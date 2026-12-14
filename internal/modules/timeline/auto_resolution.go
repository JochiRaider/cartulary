package timeline

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/timeline/sourcerepository"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

const autoResolutionMethod = "auto_match"

var autoResolutionSuppressorTokens = map[string]struct{}{
	"maybe":         {},
	"prob":          {},
	"probably":      {},
	"approx":        {},
	"approximately": {},
}

type autoResolutionMatch struct {
	RecordID uuid.UUID
}

type autoResolutionKey struct{ Field, RawText string }

// preparedAutoResolution holds one decision for each submitted token: its sole
// exact candidate, or nil for the ordinary unresolved path (REQ-03-205).
type preparedAutoResolution map[autoResolutionKey]*autoResolutionMatch

// preparedAutoResolutionMatch returns the decision prepared for one submitted
// token. Applying a row reads no aliases: the request's preparation froze and
// then confirmed every token.
func preparedAutoResolutionMatch(fieldKey, rawText string, prepared preparedAutoResolution) (*autoResolutionMatch, error) {
	if mentionEntityType(fieldKey) == "" {
		return nil, nil
	}
	match, present := prepared[autoResolutionKey{fieldKey, rawText}]
	if !present {
		return nil, errors.New("timeline: automatic reference was not prepared")
	}
	return match, nil
}

// freezeAutoResolutionTx makes the first candidate decision of every submitted
// token that has none yet, from one read of each entity type's eligible aliases
// (REQ-03-277). It runs before the reference envelopes are protected, so no
// token's selection waits on a lock taken for another.
func (s *store) freezeAutoResolutionTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, tokens []autoResolutionKey, decisions preparedAutoResolution) error {
	pending := make(map[string][]autoResolutionKey)
	for _, key := range tokens {
		if _, decided := decisions[key]; decided {
			continue
		}
		entityType := mentionEntityType(key.Field)
		if _, eligible := autoResolutionCandidate(key.RawText); entityType == "" || !eligible {
			decisions[key] = nil
			continue
		}
		pending[entityType] = append(pending[entityType], key)
	}
	for _, entityType := range slices.Sorted(maps.Keys(pending)) {
		index, err := s.autoResolutionIndexTx(ctx, tx, incidentID, entityType)
		if err != nil {
			return err
		}
		for _, key := range pending[entityType] {
			decisions[key] = index.match(key.RawText)
		}
	}
	return nil
}

// confirmAutoResolutionTx settles one attempt's decisions after the reference
// envelopes, every initially matched target among them, are protected
// (REQ-03-277). An initial match binds only when its protected envelope is a
// live same-incident record of the field's entity type and one reread of the
// current eligible aliases still names it as the sole exact candidate. Every
// other token takes the unresolved path; none switches to another candidate.
func (s *store) confirmAutoResolutionTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, tokens []autoResolutionKey, initial preparedAutoResolution, protected map[uuid.UUID]sourcerepository.Envelope) (preparedAutoResolution, error) {
	confirmed := make(preparedAutoResolution, len(tokens))
	pending := make(map[string][]autoResolutionKey)
	for _, key := range tokens {
		match, decided := initial[key]
		if !decided {
			continue
		}
		confirmed[key] = nil
		if match == nil {
			continue
		}
		entityType := mentionEntityType(key.Field)
		envelope, present := protected[match.RecordID]
		if entityType == "" || !present || envelope.IncidentID != incidentID || envelope.RecordType != entityType || envelope.DeletedAt != nil {
			continue
		}
		pending[entityType] = append(pending[entityType], key)
	}
	for _, entityType := range slices.Sorted(maps.Keys(pending)) {
		index, err := s.autoResolutionIndexTx(ctx, tx, incidentID, entityType)
		if err != nil {
			return nil, err
		}
		for _, key := range pending[entityType] {
			if current := index.match(key.RawText); current != nil && current.RecordID == initial[key].RecordID {
				confirmed[key] = current
			}
		}
	}
	return confirmed, nil
}

// autoResolutionIndex maps each alias's auto_resolution_candidate_text to its
// sole candidate record. A nil entry marks text that aliases on several records
// share; several aliases on one record count as one candidate.
type autoResolutionIndex map[string]*autoResolutionMatch

func (s *store) autoResolutionIndexTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, entityType string) (autoResolutionIndex, error) {
	aliases, err := s.entityStore.ListEligibleAliasesTx(ctx, tx, incidentID, entityType)
	if err != nil {
		return nil, err
	}
	return newAutoResolutionIndex(aliases), nil
}

func newAutoResolutionIndex(aliases []EntityAlias) autoResolutionIndex {
	index := make(autoResolutionIndex, len(aliases))
	for _, alias := range aliases {
		text, ok := fieldnorm.AutoResolutionCandidateText(alias.RawText)
		if !ok {
			continue
		}
		if current, present := index[text]; !present {
			index[text] = &autoResolutionMatch{RecordID: alias.RecordID}
		} else if current != nil && current.RecordID != alias.RecordID {
			index[text] = nil
		}
	}
	return index
}

// match returns the sole candidate for one submitted token, or nil when the
// token is ineligible, suppressed, unmatched or ambiguous.
func (index autoResolutionIndex) match(rawText string) *autoResolutionMatch {
	text, eligible := autoResolutionCandidate(rawText)
	if !eligible {
		return nil
	}
	return index[text]
}

// autoResolutionCandidate derives a submitted token's
// auto_resolution_candidate_text (REQ-03-277) and refuses a token the
// suppressor grammar excludes (REQ-03-278).
func autoResolutionCandidate(rawText string) (string, bool) {
	text, ok := fieldnorm.AutoResolutionCandidateText(rawText)
	if !ok || autoResolutionSuppressed(text) {
		return "", false
	}
	return text, true
}

func autoResolutionSuppressed(candidateText string) bool {
	if strings.ContainsAny(candidateText, "?~") {
		return true
	}
	for _, token := range strings.Fields(candidateText) {
		if _, ok := autoResolutionSuppressorTokens[token]; ok {
			return true
		}
	}
	return false
}
