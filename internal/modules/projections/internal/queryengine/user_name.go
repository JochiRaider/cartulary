package queryengine

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// userNameColumn is the display name userSQL selects from.
var userNameColumn = sqlshape.Literal("named.display_name")

// userSQL reads one expression over the user that userID names (Core 01
// REQ-01-725). It asks nothing of the user's account state or membership, so
// a user who left reads the same as one who is present.
func userSQL(selected, userID sqlshape.Fragment) sqlshape.Fragment {
	return sqlshape.Format(`(SELECT %s FROM users named WHERE named.id = %s)`, selected, userID)
}

// UserNamesTx reads the current display names of the given users, for an owner
// that builds its row from source state.
func UserNamesTx(ctx context.Context, tx pgx.Tx, userIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	names := make(map[uuid.UUID]string, len(userIDs))
	if len(userIDs) == 0 {
		return names, nil
	}
	rows, err := tx.Query(ctx, `SELECT named.id, named.display_name FROM users named WHERE named.id = ANY($1::uuid[])`, userIDs)
	if err != nil {
		return nil, fmt.Errorf("query user names: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var userID uuid.UUID
		var name string
		if err := rows.Scan(&userID, &name); err != nil {
			return nil, fmt.Errorf("scan user names: %w", err)
		}
		names[userID] = name
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user names: %w", err)
	}
	return names, nil
}

// AttachUserName puts the user's name beside the identifier in a user cell. A
// null value takes none. Every stored user identifier references a user, so a
// value without a name is a fault and not a cell to serve.
func AttachUserName(cell map[string]any, name any) error {
	if cell["value"] == nil {
		return nil
	}
	text, ok := name.(string)
	if !ok || text == "" {
		return errors.New("the user it names has no display name")
	}
	cell["display_text"] = text
	return nil
}
