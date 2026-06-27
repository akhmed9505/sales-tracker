package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/akhmed9505/sales-tracker/internal/domain"
	"github.com/akhmed9505/sales-tracker/pkg/e"
	"github.com/google/uuid"
)

type ItemService interface {
	Create(ctx context.Context, item *domain.Item) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error)
	Update(ctx context.Context, item *domain.Item) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter *domain.ItemFilter) ([]*domain.Item, error)
}

type AnalyticsService interface {
	Sum(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error)
	Avg(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error)
	Count(ctx context.Context, filter *domain.AnalyticsFilter) (int64, error)
	Median(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error)
	Percentile(ctx context.Context, filter *domain.AnalyticsFilter, percentile float64) (float64, error)
	Aggregate(ctx context.Context, filter *domain.AnalyticsFilter) (domain.AnalyticsResult, error)
}

func (p *Postgres) Create(ctx context.Context, item *domain.Item) (uuid.UUID, error) {
	var id uuid.UUID
	query := `INSERT INTO items(type, amount, category, date, description) VALUES($1, $2, $3, $4, $5) RETURNING id`
	err := p.db.Master.QueryRowContext(ctx, query,
		item.Type, item.Amount, item.Category, item.Date, item.Description).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("storage/Create: %w", err)
	}
	return id, nil
}

func (p *Postgres) GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error) {
	var item domain.Item
	query := `SELECT type, amount, category, date, description, created_at, updated_at FROM items WHERE id = $1`
	err := p.db.Master.QueryRowContext(ctx, query, id).Scan(&item.Type, &item.Amount, &item.Category, &item.Date, &item.Description, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, e.ErrNotFound
		}
		return nil, fmt.Errorf("storage/GetByID: %w", err)
	}
	return &item, nil
}

func (p *Postgres) Update(ctx context.Context, item *domain.Item) error {
	query := `UPDATE items
SET type = $1,
    amount = $2,
    category = $3,
    date = $4,
    description = $5,
    updated_at = NOW()
WHERE id = $6;
 `
	if item.Type != "income" && item.Type != "expense" {
		return fmt.Errorf("invalid item type: %s", item.Type)
	}

	res, err := p.db.Master.ExecContext(ctx, query,
		item.Type, item.Amount, item.Category,
		item.Date, item.Description, item.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.ErrNotFound
		}
		return fmt.Errorf("storage/Update/ExecContext: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("item with id %s not found", item.ID.String())
	}
	return nil
}

func (p *Postgres) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM items WHERE id = $1`
	_, err := p.db.Master.ExecContext(ctx, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e.ErrNotFound
		}
		return fmt.Errorf("storage/Delete: %w", err)
	}

	return nil
}

func (p *Postgres) List(ctx context.Context, f *domain.ItemFilter) ([]*domain.Item, error) {
	// If ToDate is not nil, add one day for a correct range
	if f.ToDate != nil {
		t := f.ToDate.AddDate(0, 0, 1)
		f.ToDate = &t
	}

	orderBy := "created_at"
	switch f.SortBy {
	case "amount":
		orderBy = "amount"
	case "date":
		orderBy = "date"
	}

	orderDir := "ASC"
	if f.SortDesc {
		orderDir = "DESC"
	}

	query := fmt.Sprintf(`
        SELECT id, type, amount, category, date, description, created_at, updated_at
        FROM items
        WHERE ($1::timestamptz IS NULL OR date >= $1)
          AND ($2::timestamptz IS NULL OR date < $2)
          AND ($3::numeric IS NULL OR amount >= $3)
          AND ($4::numeric IS NULL OR amount <= $4)
          AND ($5::varchar IS NULL OR category = $5)
          AND ($6::varchar IS NULL OR type = $6)
        ORDER BY %s %s
        LIMIT $7 OFFSET $8
    `, orderBy, orderDir)

	rows, err := p.db.Master.QueryContext(ctx, query,
		f.FromDate, f.ToDate,
		f.MinAmount, f.MaxAmount,
		f.Category, f.Type,
		f.Limit, f.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*domain.Item
	for rows.Next() {
		item := new(domain.Item)
		if err := rows.Scan(&item.ID, &item.Type, &item.Amount,
			&item.Category, &item.Date, &item.Description, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (p *Postgres) Sum(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error) {
	// Adjust ToDate the same way
	if filter.ToDate != nil {
		t := filter.ToDate.AddDate(0, 0, 1)
		filter.ToDate = &t
	}

	var sum float64
	query := `
        SELECT COALESCE(SUM(amount), 0)
        FROM items
        WHERE ($1::timestamptz IS NULL OR date >= $1)
          AND ($2::timestamptz IS NULL OR date < $2)
          AND ($3::varchar IS NULL OR category = $3::varchar)
          AND ($4::varchar IS NULL OR type = $4::varchar)
    `
	err := p.db.QueryRowContext(ctx, query, filter.FromDate, filter.ToDate, filter.Category, filter.Type).Scan(&sum)
	return sum, err
}

// The same adjustment applies to Avg, Count, Median, Percentile, and Aggregate: add one day to ToDate and change <= to <

func (p *Postgres) Avg(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error) {
	if filter.ToDate != nil {
		t := filter.ToDate.AddDate(0, 0, 1)
		filter.ToDate = &t
	}

	var avg float64
	query := `
        SELECT COALESCE(AVG(amount), 0)
        FROM items
        WHERE ($1::timestamptz IS NULL OR date >= $1)
          AND ($2::timestamptz IS NULL OR date < $2)
          AND ($3::varchar IS NULL OR category = $3::varchar)
          AND ($4::varchar IS NULL OR type = $4::varchar)
    `
	err := p.db.QueryRowContext(ctx, query, filter.FromDate, filter.ToDate, filter.Category, filter.Type).Scan(&avg)
	return avg, err
}

func (p *Postgres) Count(ctx context.Context, filter *domain.AnalyticsFilter) (int64, error) {
	if filter.ToDate != nil {
		t := filter.ToDate.AddDate(0, 0, 1)
		filter.ToDate = &t
	}

	var count int64
	query := `
        SELECT COUNT(*)
        FROM items
        WHERE ($1::timestamptz IS NULL OR date >= $1)
          AND ($2::timestamptz IS NULL OR date < $2)
          AND ($3::varchar IS NULL OR category = $3::varchar)
          AND ($4::varchar IS NULL OR type = $4::varchar)
    `
	err := p.db.QueryRowContext(ctx, query, filter.FromDate, filter.ToDate, filter.Category, filter.Type).Scan(&count)
	return count, err
}

func (p *Postgres) Median(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error) {
	if filter.ToDate != nil {
		t := filter.ToDate.AddDate(0, 0, 1)
		filter.ToDate = &t
	}

	var median sql.NullFloat64
	query := `
        SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount)
        FROM items
        WHERE ($1::timestamptz IS NULL OR date >= $1)
          AND ($2::timestamptz IS NULL OR date < $2)
          AND ($3::varchar IS NULL OR category = $3::varchar)
          AND ($4::varchar IS NULL OR type = $4::varchar)
    `
	err := p.db.QueryRowContext(ctx, query, filter.FromDate, filter.ToDate, filter.Category, filter.Type).Scan(&median)
	if err != nil {
		return 0, err
	}
	if median.Valid {
		return median.Float64, nil
	}
	return 0, nil
}

func (p *Postgres) Percentile(ctx context.Context, filter *domain.AnalyticsFilter, percentile float64) (float64, error) {
	if filter.ToDate != nil {
		t := filter.ToDate.AddDate(0, 0, 1)
		filter.ToDate = &t
	}

	var result sql.NullFloat64
	query := fmt.Sprintf(`
        SELECT PERCENTILE_CONT(%f) WITHIN GROUP (ORDER BY amount)
        FROM items
        WHERE ($1::timestamptz IS NULL OR date >= $1)
          AND ($2::timestamptz IS NULL OR date < $2)
          AND ($3::varchar IS NULL OR category = $3::varchar)
          AND ($4::varchar IS NULL OR type = $4::varchar)
    `, percentile)

	err := p.db.QueryRowContext(ctx, query, filter.FromDate, filter.ToDate, filter.Category, filter.Type).Scan(&result)
	if err != nil {
		return 0, err
	}
	if result.Valid {
		return result.Float64, nil
	}
	return 0, nil
}

func (p *Postgres) Aggregate(ctx context.Context, filter *domain.AnalyticsFilter) (domain.AnalyticsResult, error) {
	if filter.ToDate != nil {
		t := filter.ToDate.AddDate(0, 0, 1)
		filter.ToDate = &t
	}

	var res domain.AnalyticsResult
	var median, percentile90 sql.NullFloat64
	query := `
        SELECT 
          COALESCE(SUM(amount), 0),
          COALESCE(AVG(amount), 0),
          COUNT(*),
          PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount),
          PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount)
        FROM items
        WHERE ($1::timestamptz IS NULL OR date >= $1)
          AND ($2::timestamptz IS NULL OR date < $2)
          AND ($3::varchar IS NULL OR category = $3::varchar)
          AND ($4::varchar IS NULL OR type = $4::varchar)
    `
	err := p.db.QueryRowContext(ctx, query, filter.FromDate, filter.ToDate, filter.Category, filter.Type).
		Scan(&res.Sum, &res.Avg, &res.Count, &median, &percentile90)
	if err != nil {
		return res, err
	}
	if median.Valid {
		res.Median = median.Float64
	} else {
		res.Median = 0
	}
	if percentile90.Valid {
		res.Percentile90 = percentile90.Float64
	} else {
		res.Percentile90 = 0
	}
	return res, nil
}
