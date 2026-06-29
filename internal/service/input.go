package service

import "github.com/google/uuid"

type CreateSubscriptionInput struct {
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   string
	EndDate     *string
}

type UpdateSubscriptionInput struct {
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   string
	EndDate     *string
}

type ListSubscriptionsInput struct {
	Page        int
	Limit       int
	UserID      *uuid.UUID
	ServiceName string
}

type CalculateTotalCostInput struct {
	UserID      *uuid.UUID
	ServiceName string
	From        string
	To          string
}
