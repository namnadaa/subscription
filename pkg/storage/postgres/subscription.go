package postgres

import (
	"context"
	"errors"
	"fmt"
	"subscription/pkg/storage"
	"time"
)

var ErrDuplicate = errors.New("duplicate subscription")
var ErrNotFound = errors.New("subscription not found")

// Create inserts a new subscription record into the database and returns the created entity.
func (ps *PostgresStorage) Create(ctx context.Context, s storage.Subscription) (storage.Subscription, error) {
	var exists bool
	err := ps.db.QueryRow(ctx, `
    SELECT EXISTS(
    SELECT 1 FROM subscriptions 
    WHERE user_id = $1 AND service_name = $2
    )`,
		s.UserID, s.ServiceName,
	).Scan(&exists)
	if err != nil {
		return s, err
	}
	if exists {
		return s, ErrDuplicate
	}

	err = ps.db.QueryRow(ctx, `
	INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at;
	`,
		s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate,
	).Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate,
		&s.EndDate,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		return s, fmt.Errorf("failed to create subscription: %w", err)
	}
	return s, nil
}

// Get retrieves a subscription by its ID from the database.
func (ps *PostgresStorage) Get(ctx context.Context, id int64) (storage.Subscription, error) {
	var s storage.Subscription
	err := ps.db.QueryRow(ctx, `
	SELECT 
		id, 
		service_name,
		price,
		user_id,
		start_date,
		end_date,
		created_at,
		updated_at
	FROM 
		subscriptions
	WHERE 
		id = $1;
	`,
		id,
	).Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate,
		&s.EndDate,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		return s, fmt.Errorf("failed to execute query for Get: %w", err)
	}
	return s, nil
}

// Update modifies an existing subscription and returns the updated entity.
func (ps *PostgresStorage) Update(ctx context.Context, s storage.Subscription) (storage.Subscription, error) {
	err := ps.db.QueryRow(ctx, `
	UPDATE subscriptions
	SET service_name = $1, price = $2, end_date = $3, updated_at = now()
	WHERE id = $4
	RETURNING id, service_name, price, user_id, start_date, end_date, created_at, updated_at;
	`,
		s.ServiceName, s.Price, s.EndDate, s.ID,
	).Scan(
		&s.ID,
		&s.ServiceName,
		&s.Price,
		&s.UserID,
		&s.StartDate,
		&s.EndDate,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		return s, fmt.Errorf("failed to update subscription: %w", err)
	}

	return s, nil
}

// Delete removes a subscription from the database by its ID.
func (ps *PostgresStorage) Delete(ctx context.Context, id int64) error {
	res, err := ps.db.Exec(ctx, `
	DELETE FROM subscriptions 
	WHERE id = $1;
	`,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns a list of subscriptions filtered by user ID and service name with pagination.
func (ps *PostgresStorage) List(ctx context.Context, userID, serviceName string, limit, offset int) ([]storage.Subscription, error) {
	rows, err := ps.db.Query(ctx, `
	SELECT 
		id, 
		service_name,
		price,
		user_id,
		start_date,
		end_date,
		created_at,
		updated_at
	FROM 
		subscriptions
	WHERE
		($1 = '' OR user_id::text = $1) AND
		($2 = '' OR service_name = $2)
	ORDER BY id DESC
	LIMIT $3 OFFSET $4;
	`,
		userID, serviceName, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query for List: %w", err)
	}
	defer rows.Close()

	var subs []storage.Subscription
	for rows.Next() {
		var s storage.Subscription
		err = rows.Scan(
			&s.ID,
			&s.ServiceName,
			&s.Price,
			&s.UserID,
			&s.StartDate,
			&s.EndDate,
			&s.CreatedAt,
			&s.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post row: %w", err)
		}

		subs = append(subs, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return subs, nil
}

// TotalCost calculates the total subscription cost for a selected time period with optional filters.
func (ps *PostgresStorage) TotalCost(ctx context.Context, from, to time.Time, userID, serviceName string) (int, error) {
	var total int

	err := ps.db.QueryRow(ctx, `
	SELECT COALESCE(SUM(price), 0)
	FROM subscriptions
	WHERE start_date <= $1
	AND (end_date IS NULL OR end_date >= $2)
	AND ($3 = '' OR user_id::text = $3)
	AND ($4 = '' OR service_name = $4);
	`,
		to, from, userID, serviceName,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate total cost: %w", err)
	}

	return total, nil
}

// ClearPosts clears the table.
func (ps *PostgresStorage) ClearSubs() error {
	_, err := ps.db.Exec(context.Background(), `DELETE FROM subscriptions;`)
	if err != nil {
		return fmt.Errorf("failed to clean up subscriptions table: %w", err)
	}
	return nil
}
