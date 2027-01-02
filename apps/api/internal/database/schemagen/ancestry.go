package schemagen

import "context"

// sqlc 1.32 cannot analyze recursive SQLite CTEs. Keep traversal on the same
// transaction-bound Queries handle as the generated statements.
const DescendantReachabilitySQL = `
WITH RECURSIVE reachable(person_id) AS (
    VALUES (?2)
    UNION
    SELECT e.child_id FROM reachable r
    CROSS JOIN preferred_parent_edges e ON e.project_id = ?1 AND e.parent_id = r.person_id
)
SELECT EXISTS (SELECT 1 FROM reachable WHERE person_id = ?3)
`

func (q *Queries) DescendantReachable(ctx context.Context, project, start, target string) (bool, error) {
	var reachable bool
	err := q.db.QueryRowContext(ctx, DescendantReachabilitySQL, project, start, target).Scan(&reachable)
	return reachable, err
}
