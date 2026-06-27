package serviceItem

import (
	"context"

	"github.com/akhmed9505/sales-tracker/internal/domain"
	"github.com/google/uuid"
)

//go:generate mockgen -source=service.go -destination=mocks/mock.go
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
type Service struct {
	itemService      ItemService
	analyticsService AnalyticsService
}

func NewService(itemService ItemService, analyticsService AnalyticsService) *Service {
	return &Service{
		itemService:      itemService,
		analyticsService: analyticsService,
	}
}

func (s *Service) Create(ctx context.Context, item *domain.Item) (uuid.UUID, error) {
	return s.itemService.Create(ctx, item)
}
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error) {
	return s.itemService.GetByID(ctx, id)
}
func (s *Service) Update(ctx context.Context, item *domain.Item) error {
	return s.itemService.Update(ctx, item)
}
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.itemService.Delete(ctx, id)
}
func (s *Service) List(ctx context.Context, filter *domain.ItemFilter) ([]*domain.Item, error) {
	return s.itemService.List(ctx, filter)
}

func (s *Service) Sum(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error) {
	return s.analyticsService.Sum(ctx, filter)
}
func (s *Service) Avg(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error) {
	return s.analyticsService.Avg(ctx, filter)
}
func (s *Service) Count(ctx context.Context, filter *domain.AnalyticsFilter) (int64, error) {
	return s.analyticsService.Count(ctx, filter)
}
func (s *Service) Median(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error) {
	return s.analyticsService.Median(ctx, filter)
}
func (s *Service) Percentile(ctx context.Context, filter *domain.AnalyticsFilter, percentile float64) (float64, error) {
	return s.analyticsService.Percentile(ctx, filter, percentile)
}

func (s *Service) Aggregate(ctx context.Context, filter *domain.AnalyticsFilter) (domain.AnalyticsResult, error) {
	return s.analyticsService.Aggregate(ctx, filter)
}
