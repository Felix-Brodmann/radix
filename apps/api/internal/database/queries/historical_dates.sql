-- name: UnprojectedHistoricalDates :many
SELECT * FROM historical_dates
WHERE id > sqlc.arg(after_id) AND projection_version IS NULL
  AND form NOT IN ('text', 'unknown')
ORDER BY id LIMIT 256;

-- name: SetHistoricalDateProjection :exec
UPDATE historical_dates
SET lower_day = ?, upper_day = ?, sort_day = ?, projection_version = ?
WHERE project_id = ? AND id = ?;
