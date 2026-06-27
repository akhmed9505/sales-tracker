package serviceItem_test

import (
	"context"
	"testing"
	"time"

	"github.com/akhmed9505/sales-tracker/internal/domain"
	serviceItem "github.com/akhmed9505/sales-tracker/internal/service/items"
	mock_serviceItem "github.com/akhmed9505/sales-tracker/internal/service/items/mocks"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestService_Create(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)

	svc := serviceItem.NewService(mockItem, mockAnalytics)

	item := &domain.Item{
		Type:   "income",
		Amount: 100,
		Date:   time.Now(),
	}
	expectedID := uuid.New()

	mockItem.EXPECT().Create(gomock.Any(), item).Return(expectedID, nil)

	id, err := svc.Create(context.Background(), item)
	assert.NoError(t, err)
	assert.Equal(t, expectedID, id)
}

func TestService_GetByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)

	svc := serviceItem.NewService(mockItem, mockAnalytics)

	id := uuid.New()
	expectedItem := &domain.Item{ID: id, Amount: 50}

	mockItem.EXPECT().GetByID(gomock.Any(), id).Return(expectedItem, nil)

	item, err := svc.GetByID(context.Background(), id)
	assert.NoError(t, err)
	assert.Equal(t, expectedItem, item)
}

func TestService_Update(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)

	svc := serviceItem.NewService(mockItem, mockAnalytics)

	item := &domain.Item{Amount: 100}

	mockItem.EXPECT().Update(gomock.Any(), item).Return(nil)

	err := svc.Update(context.Background(), item)
	assert.NoError(t, err)
}

func TestService_Delete(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)

	svc := serviceItem.NewService(mockItem, mockAnalytics)

	id := uuid.New()

	mockItem.EXPECT().Delete(gomock.Any(), id).Return(nil)

	err := svc.Delete(context.Background(), id)
	assert.NoError(t, err)
}

func TestService_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)

	svc := serviceItem.NewService(mockItem, mockAnalytics)

	filter := &domain.ItemFilter{}
	sampleItems := []*domain.Item{{Amount: 10}, {Amount: 20}}

	mockItem.EXPECT().List(gomock.Any(), filter).Return(sampleItems, nil)

	items, err := svc.List(context.Background(), filter)
	assert.NoError(t, err)
	assert.Equal(t, sampleItems, items)
}

func TestService_Sum(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)

	svc := serviceItem.NewService(mockItem, mockAnalytics)

	filter := &domain.AnalyticsFilter{}

	mockAnalytics.EXPECT().Sum(gomock.Any(), filter).Return(123.45, nil)

	sum, err := svc.Sum(context.Background(), filter)
	assert.NoError(t, err)
	assert.Equal(t, 123.45, sum)
}

func TestService_Avg(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)
	svc := serviceItem.NewService(mockItem, mockAnalytics)

	filter := &domain.AnalyticsFilter{}
	expectedAvg := 50.5

	mockAnalytics.EXPECT().Avg(gomock.Any(), filter).Return(expectedAvg, nil)

	avg, err := svc.Avg(context.Background(), filter)
	assert.NoError(t, err)
	assert.Equal(t, expectedAvg, avg)
}

func TestService_Count(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)
	svc := serviceItem.NewService(mockItem, mockAnalytics)

	filter := &domain.AnalyticsFilter{}
	expectedCount := int64(100)

	mockAnalytics.EXPECT().Count(gomock.Any(), filter).Return(expectedCount, nil)

	count, err := svc.Count(context.Background(), filter)
	assert.NoError(t, err)
	assert.Equal(t, expectedCount, count)
}

func TestService_Median(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)
	svc := serviceItem.NewService(mockItem, mockAnalytics)

	filter := &domain.AnalyticsFilter{}
	expectedMedian := 45.0

	mockAnalytics.EXPECT().Median(gomock.Any(), filter).Return(expectedMedian, nil)

	median, err := svc.Median(context.Background(), filter)
	assert.NoError(t, err)
	assert.Equal(t, expectedMedian, median)
}

func TestService_Percentile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)
	svc := serviceItem.NewService(mockItem, mockAnalytics)

	filter := &domain.AnalyticsFilter{}
	percentileValue := 0.9
	expectedPercentile := 75.0

	mockAnalytics.EXPECT().Percentile(gomock.Any(), filter, percentileValue).Return(expectedPercentile, nil)

	result, err := svc.Percentile(context.Background(), filter, percentileValue)
	assert.NoError(t, err)
	assert.Equal(t, expectedPercentile, result)
}

func TestService_Aggregate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockItem := mock_serviceItem.NewMockItemService(ctrl)
	mockAnalytics := mock_serviceItem.NewMockAnalyticsService(ctrl)
	svc := serviceItem.NewService(mockItem, mockAnalytics)

	filter := &domain.AnalyticsFilter{}
	expected := domain.AnalyticsResult{
		Sum:          1000,
		Avg:          50,
		Count:        20,
		Median:       55,
		Percentile90: 90,
	}

	mockAnalytics.EXPECT().Aggregate(gomock.Any(), filter).Return(expected, nil)

	result, err := svc.Aggregate(context.Background(), filter)
	assert.NoError(t, err)
	assert.Equal(t, expected, result)
}
