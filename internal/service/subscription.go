package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"subscriptions/internal/model"
	"subscriptions/internal/repository"
)

type SubscriptionService struct {
    repo repository.SubscriptionRepo
}

func NewSubscriptionService(repo repository.SubscriptionRepo) *SubscriptionService {
    return &SubscriptionService{repo: repo}
}

func (s *SubscriptionService) Create(ctx context.Context, req model.CreateRequest) (*model.Subscription, error) {
    startDate, err := model.ParseMonthYear(req.StartDate)
    if err != nil {
        return nil, err
    }

    var endDate *time.Time
    if req.EndDate != nil && *req.EndDate != "" {
        t, err := model.ParseMonthYearEnd(*req.EndDate)
        if err != nil {
            return nil, err
        }
        endDate = &t
    }

    sub := &model.Subscription{
        ID:          uuid.New(),
        ServiceName: req.ServiceName,
        Price:       req.Price,
        UserID:      req.UserID,
        StartDate:   startDate,
        EndDate:     endDate,
    }

    if err := s.repo.Create(ctx, sub); err != nil {
        return nil, err
    }
    return sub, nil
}

func (s *SubscriptionService) GetByID(ctx context.Context, id uuid.UUID) (*model.Subscription, error) {
    return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) Update(ctx context.Context, id uuid.UUID, req model.UpdateRequest) (*model.Subscription, error) {
    sub, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    if req.ServiceName != nil {
        sub.ServiceName = *req.ServiceName
    }
    if req.Price != nil {
        sub.Price = *req.Price
    }
    if req.StartDate != nil {
        startDate, err := model.ParseMonthYear(*req.StartDate)
        if err != nil {
            return nil, err
        }
        sub.StartDate = startDate
    }
    if req.EndDate != nil {
        if *req.EndDate == "" {
            sub.EndDate = nil // очистка даты окончания
        } else {
            t, err := model.ParseMonthYearEnd(*req.EndDate)
            if err != nil {
                return nil, err
            }
            sub.EndDate = &t
        }
    }

    if err := s.repo.Update(ctx, sub); err != nil {
        return nil, err
    }

    return sub, nil
}

func (s *SubscriptionService) Delete(ctx context.Context, id uuid.UUID) error {
    return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, filter repository.ListFilter) ([]model.Subscription, error) {
    return s.repo.List(ctx, filter)
}

func (s *SubscriptionService) TotalCost(ctx context.Context, userID *uuid.UUID, serviceName *string, from, to string) (int, error) {
    fromDate, err := model.ParseMonthYear(from)
    if err != nil {
        return 0, fmt.Errorf("invalid from: %w", err)
    }
    // конец периода: последний день месяца to
    toStart, err := model.ParseMonthYear(to)
    if err != nil {
        return 0, fmt.Errorf("invalid to: %w", err)
    }
    toDate := time.Date(toStart.Year(), toStart.Month()+1, 0, 23, 59, 59, 0, time.UTC)

    q := repository.CostQuery{
        UserID:      userID,
        ServiceName: serviceName,
        FromMonth:   fromDate,
        ToMonth:     toDate,
    }
    return s.repo.TotalCost(ctx, q)
}