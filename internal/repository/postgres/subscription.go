package postgres

import (
	"context"
	"fmt"
	"strings"

	"subscriptions/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{pool: pool}
}

func (r *SubscriptionRepository) Create(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error) {
	const query = `
		INSERT INTO subscriptions (
			id,
			service_name,
			price,
			user_id,
			start_date,
			end_date,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING created_at, updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		subscription.ID,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
	).Scan(&subscription.CreatedAt, &subscription.UpdatedAt)
	if err != nil {
		return domain.Subscription{}, fmt.Errorf("create subscription: %w", err)
	}

	return subscription, nil
}

func (r *SubscriptionRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Subscription, error) {
	const query = `
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE id = $1
	`

	subscription, err := scanSubscription(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.Subscription{}, domain.ErrSubscriptionNotFound
		}

		return domain.Subscription{}, fmt.Errorf("get subscription by id: %w", err)
	}

	return subscription, nil
}

func (r *SubscriptionRepository) List(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error) {
	args := []any{}
	where := []string{"1 = 1"}

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		where = append(where, fmt.Sprintf("user_id = $%d", len(args)))
	}

	if filter.ServiceName != "" {
		args = append(args, filter.ServiceName)
		where = append(where, fmt.Sprintf("service_name ILIKE $%d", len(args)))
	}

	args = append(args, filter.Limit, (filter.Page-1)*filter.Limit)

	query := fmt.Sprintf(`
		SELECT id, service_name, price, user_id, start_date, end_date, created_at, updated_at
		FROM subscriptions
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, strings.Join(where, " AND "), len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()

	subscriptions := make([]domain.Subscription, 0)
	for rows.Next() {
		subscription, err := scanSubscription(rows)
		if err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}

		subscriptions = append(subscriptions, subscription)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subscriptions: %w", err)
	}

	return subscriptions, nil
}

func (r *SubscriptionRepository) Update(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error) {
	const query = `
		UPDATE subscriptions
		SET service_name = $2,
			price = $3,
			user_id = $4,
			start_date = $5,
			end_date = $6,
			updated_at = NOW()
		WHERE id = $1
		RETURNING created_at, updated_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		subscription.ID,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
	).Scan(&subscription.CreatedAt, &subscription.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.Subscription{}, domain.ErrSubscriptionNotFound
		}

		return domain.Subscription{}, fmt.Errorf("update subscription: %w", err)
	}

	return subscription, nil
}

func (r *SubscriptionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `
		DELETE FROM subscriptions
		WHERE id = $1
	`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete subscription: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrSubscriptionNotFound
	}

	return nil
}

func (r *SubscriptionRepository) CalculateTotalCost(ctx context.Context, filter domain.CostSummaryFilter) (int, error) {
	args := []any{filter.To, filter.From}
	where := []string{
		"start_date <= $1",
		"(end_date IS NULL OR end_date >= $2)",
	}

	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		where = append(where, fmt.Sprintf("user_id = $%d", len(args)))
	}

	if filter.ServiceName != "" {
		args = append(args, filter.ServiceName)
		where = append(where, fmt.Sprintf("service_name ILIKE $%d", len(args)))
	}

	query := fmt.Sprintf(`
		SELECT COALESCE(
			SUM(
				price * (
					(
						EXTRACT(YEAR FROM AGE(LEAST(COALESCE(end_date, $1), $1), GREATEST(start_date, $2))) * 12
					) + EXTRACT(MONTH FROM AGE(LEAST(COALESCE(end_date, $1), $1), GREATEST(start_date, $2))) + 1
				)::INTEGER
			),
			0
		)
		FROM subscriptions
		WHERE %s
	`, strings.Join(where, " AND "))

	var total int
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("calculate total cost: %w", err)
	}

	return total, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanSubscription(row scanner) (domain.Subscription, error) {
	var subscription domain.Subscription

	err := row.Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)
	if err != nil {
		return domain.Subscription{}, err
	}

	return subscription, nil
}
