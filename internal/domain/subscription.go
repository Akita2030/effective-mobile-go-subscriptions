package domain

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"price"`
	UserID      uuid.UUID  `json:"user_id"`
	StartDate   time.Time  `json:"start_date"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type SubscriptionFilter struct {
	Page        int
	Limit       int
	UserID      *uuid.UUID
	ServiceName string
}

type CostSummaryFilter struct {
	UserID      *uuid.UUID
	ServiceName string
	From        time.Time
	To          time.Time
}

type CostSummary struct {
	Total int `json:"total"`
}
