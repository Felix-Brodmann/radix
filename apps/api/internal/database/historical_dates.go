package database

import (
	"context"
	"database/sql"

	"radix.local/api/internal/database/schemagen"
	"radix.local/api/internal/histdate"
)

// projectHistoricalDates is Goose migration 5. It fills derived fields only.
// Previously permitted inputs that cannot be interpreted retain their values
// and null projection. Already versioned projections are left intact.
func projectHistoricalDates(ctx context.Context, tx *sql.Tx) error {
	q := schemagen.New(tx)
	after := ""
	for {
		rows, err := q.UnprojectedHistoricalDates(ctx, after)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		for _, row := range rows {
			start := historicalPoint(row.StartCalendar, row.StartEra, row.StartYear, row.StartMonth, row.StartDay)
			end := historicalPoint(row.EndCalendar, row.EndEra, row.EndYear, row.EndMonth, row.EndDay)
			p, err := histdate.Project(row.Form, row.Qualifier, start, end)
			if err != nil || p.Sort == nil {
				continue
			}
			if err := q.SetHistoricalDateProjection(ctx, schemagen.SetHistoricalDateProjectionParams{
				ProjectID: row.ProjectID, ID: row.ID, LowerDay: projectionColumn(p.Lower), UpperDay: projectionColumn(p.Upper),
				SortDay: projectionColumn(p.Sort), ProjectionVersion: sql.NullInt64{Int64: histdate.Version, Valid: true},
			}); err != nil {
				return err
			}
		}
		after = rows[len(rows)-1].ID
	}
}

func historicalPoint(calendar, era sql.NullString, year, month, day sql.NullInt64) *histdate.Point {
	if !calendar.Valid {
		return nil
	}
	point := &histdate.Point{Calendar: calendar.String}
	if era.Valid {
		point.Era = &era.String
	}
	toInt := func(v sql.NullInt64) *int {
		if !v.Valid {
			return nil
		}
		n := int(v.Int64)
		return &n
	}
	point.Year, point.Month, point.Day = toInt(year), toInt(month), toInt(day)
	return point
}

func projectionColumn(day *int64) sql.NullInt64 {
	if day == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *day, Valid: true}
}
