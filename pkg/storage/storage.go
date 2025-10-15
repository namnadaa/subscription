package storage

import (
	"context"
	"time"

	"github.com/gofrs/uuid"
)

// Subscription represents the user's subscription record.
type Subscription struct {
	ID          int64     `json:"id"`
	ServiceName string    `json:"service_name"`
	Price       int       `json:"price"`
	UserID      uuid.UUID `json:"user_id"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Storage describes the interface for working with the subscriptions table.
type Storage interface {
	Create(ctx context.Context, s Subscription) (Subscription, error)
	Get(ctx context.Context, id int64) (Subscription, error)
	Update(ctx context.Context, s Subscription) (Subscription, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, userID, serviceName string, limit, offset int) ([]Subscription, error)
	TotalCost(ctx context.Context, from, to time.Time, userID, serviceName string) (int, error)
}
