package artifacts

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
)

// NoteReferencePresentations withholds from the record-reference read of a
// Note (Core 01 REQ-01-712) the null-field bindings that the Note's
// association read presents (REQ-01-675). Both reads consult the same binding
// table, so a binding moves between them only by changing that table.
type NoteReferencePresentations struct{}

func (NoteReferencePresentations) PresentationForTx(ctx context.Context, tx pgx.Tx, subject recordenvelope.Envelope) (links.RecordReferencePresentation, error) {
	if subject.RecordType != "artifact" {
		return nil, nil
	}
	err := validateArtifactViewRecordTx(ctx, tx, subject.RecordID, NotesViewSchemaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return notePresentation{}, nil
}

type notePresentation struct{}

func (notePresentation) PresentsTx(ctx context.Context, tx pgx.Tx, fact links.RecordReferenceFact, counterpart recordenvelope.Envelope) (bool, error) {
	if fact.FieldKey != nil {
		return false, nil
	}
	for _, binding := range noteAssociationBindings {
		if binding.linkType != fact.LinkType ||
			(fact.Direction == links.RecordReferenceIncoming && !binding.incoming) ||
			(fact.Direction == links.RecordReferenceOutgoing && !binding.outgoing) {
			continue
		}
		admitted, err := binding.admitsCounterpartTx(ctx, tx, counterpart)
		if err != nil || admitted {
			return admitted, err
		}
	}
	return false, nil
}
