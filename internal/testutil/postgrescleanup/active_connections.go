package postgrescleanup

import (
	"context"
	"database/sql"
	"fmt"
)

// ActiveConnections counts the sessions other than its own that are
// connected to each named database of the cluster adminDSN reaches. A
// database with none is absent from the result. The test services ask it
// before they remove a browser fixture's database, so the statement stays
// here, with the other cleanup statements, and out of the service binary.
func ActiveConnections(ctx context.Context, adminDSN string, databases []string) (map[string]int, error) {
	admin, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres admin handle: %w", err)
	}
	defer admin.Close()
	rows, err := admin.QueryContext(ctx, `SELECT datname, count(*) FROM pg_stat_activity WHERE datname = ANY($1) AND pid <> pg_backend_pid() GROUP BY datname ORDER BY datname`, databases)
	if err != nil {
		return nil, fmt.Errorf("query postgres connections: %w", err)
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var name string
		var count int
		if err := rows.Scan(&name, &count); err != nil {
			return nil, fmt.Errorf("scan postgres connections: %w", err)
		}
		if count > 0 {
			counts[name] = count
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read postgres connections: %w", err)
	}
	return counts, nil
}
