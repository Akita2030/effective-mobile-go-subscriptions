package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"subscriptions/internal/domain"

	"github.com/google/uuid"
)

type subscriptionRepositoryMock struct {
	createFn             func(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error)
	getByIDFn            func(ctx context.Context, id uuid.UUID) (domain.Subscription, error)
	listFn               func(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error)
	updateFn             func(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error)
	deleteFn             func(ctx context.Context, id uuid.UUID) error
	calculateTotalCostFn func(ctx context.Context, filter domain.CostSummaryFilter) (int, error)
}

func (m subscriptionRepositoryMock) Create(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error) {
	return m.createFn(ctx, subscription)
}

func (m subscriptionRepositoryMock) GetByID(ctx context.Context, id uuid.UUID) (domain.Subscription, error) {
	return m.getByIDFn(ctx, id)
}

func (m subscriptionRepositoryMock) List(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error) {
	return m.listFn(ctx, filter)
}

func (m subscriptionRepositoryMock) Update(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error) {
	return m.updateFn(ctx, subscription)
}

func (m subscriptionRepositoryMock) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}

func (m subscriptionRepositoryMock) CalculateTotalCost(ctx context.Context, filter domain.CostSummaryFilter) (int, error) {
	return m.calculateTotalCostFn(ctx, filter)
}

func TestCreateSubscriptionInvalidDates(t *testing.T) {
	service := NewSubscriptionService(subscriptionRepositoryMock{})

	endDate := "06-2025"
	_, err := service.Create(context.Background(), CreateSubscriptionInput{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      uuid.New(),
		StartDate:   "07-2025",
		EndDate:     &endDate,
	})
	if !errors.Is(err, domain.ErrInvalidDates) {
		t.Fatalf("expected ErrInvalidDates, got %v", err)
	}
}

func TestCalculateTotalCostInvalidPeriod(t *testing.T) {
	service := NewSubscriptionService(subscriptionRepositoryMock{})

	_, err := service.CalculateTotalCost(context.Background(), CalculateTotalCostInput{
		From: "08-2025",
		To:   "07-2025",
	})
	if !errors.Is(err, domain.ErrInvalidPeriod) {
		t.Fatalf("expected ErrInvalidPeriod, got %v", err)
	}
}

func TestCalculateTotalCostPassesInclusiveMonthBounds(t *testing.T) {
	var captured domain.CostSummaryFilter

	service := NewSubscriptionService(subscriptionRepositoryMock{
		calculateTotalCostFn: func(_ context.Context, filter domain.CostSummaryFilter) (int, error) {
			captured = filter
			return 1200, nil
		},
	})

	summary, err := service.CalculateTotalCost(context.Background(), CalculateTotalCostInput{
		From: "01-2025",
		To:   "03-2025",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if summary.Total != 1200 {
		t.Fatalf("expected total 1200, got %d", summary.Total)
	}

	expectedFrom := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
	expectedTo := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)

	if !captured.From.Equal(expectedFrom) {
		t.Fatalf("expected from %v, got %v", expectedFrom, captured.From)
	}

	if !captured.To.Equal(expectedTo) {
		t.Fatalf("expected to %v, got %v", expectedTo, captured.To)
	}
}
