package service

import (
	"context"

	"subscriptions/internal/domain"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	Create(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Subscription, error)
	List(ctx context.Context, filter domain.SubscriptionFilter) ([]domain.Subscription, error)
	Update(ctx context.Context, subscription domain.Subscription) (domain.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	CalculateTotalCost(ctx context.Context, filter domain.CostSummaryFilter) (int, error)
}

type SubscriptionService struct {
	repository SubscriptionRepository
}

func NewSubscriptionService(repository SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repository: repository}
}

func (s *SubscriptionService) Create(ctx context.Context, input CreateSubscriptionInput) (domain.Subscription, error) {
	startDate, err := ParseMonthYear(input.StartDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	endDate, err := parseOptionalMonthYear(input.EndDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	if endDate != nil && endDate.Before(startDate) {
		return domain.Subscription{}, domain.ErrInvalidDates
	}

	subscription := domain.Subscription{
		ID:          uuid.New(),
		ServiceName: input.ServiceName,
		Price:       input.Price,
		UserID:      input.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	return s.repository.Create(ctx, subscription)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (domain.Subscription, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, input ListSubscriptionsInput) ([]domain.Subscription, error) {
	filter := domain.SubscriptionFilter{
		Page:        input.Page,
		Limit:       input.Limit,
		UserID:      input.UserID,
		ServiceName: input.ServiceName,
	}

	return s.repository.List(ctx, filter)
}

func (s *SubscriptionService) Update(ctx context.Context, id uuid.UUID, input UpdateSubscriptionInput) (domain.Subscription, error) {
	startDate, err := ParseMonthYear(input.StartDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	endDate, err := parseOptionalMonthYear(input.EndDate)
	if err != nil {
		return domain.Subscription{}, err
	}

	if endDate != nil && endDate.Before(startDate) {
		return domain.Subscription{}, domain.ErrInvalidDates
	}

	existing, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return domain.Subscription{}, err
	}

	existing.ServiceName = input.ServiceName
	existing.Price = input.Price
	existing.UserID = input.UserID
	existing.StartDate = startDate
	existing.EndDate = endDate

	return s.repository.Update(ctx, existing)
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repository.Delete(ctx, id)
}

func (s *SubscriptionService) CalculateTotalCost(ctx context.Context, input CalculateTotalCostInput) (domain.CostSummary, error) {
	from, err := ParseMonthYear(input.From)
	if err != nil {
		return domain.CostSummary{}, err
	}

	to, err := ParseMonthYear(input.To)
	if err != nil {
		return domain.CostSummary{}, err
	}

	if to.Before(from) {
		return domain.CostSummary{}, domain.ErrInvalidPeriod
	}

	total, err := s.repository.CalculateTotalCost(ctx, domain.CostSummaryFilter{
		UserID:      input.UserID,
		ServiceName: input.ServiceName,
		From:        from,
		To:          to,
	})
	if err != nil {
		return domain.CostSummary{}, err
	}

	return domain.CostSummary{Total: total}, nil
}
