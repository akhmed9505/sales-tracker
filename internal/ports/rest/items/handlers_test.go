package rest_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/akhmed9505/sales-tracker/internal/domain"
	rest "github.com/akhmed9505/sales-tracker/internal/ports/rest/items"
	mock_rest "github.com/akhmed9505/sales-tracker/internal/ports/rest/items/mocks"

	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

// Example test for a successful GetAll call
func TestHandler_GetAll_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	id1, _ := uuid.Parse("00000000-0000-0000-0000-000000000001")
	id2, _ := uuid.Parse("00000000-0000-0000-0000-000000000002")
	mockItemHandler := mock_rest.NewMockItemHandler(ctrl)
	mockAnalyticsHandler := mock_rest.NewMockAnalyticsHandler(ctrl)

	logger := zerolog.New(zerolog.NewTestWriter(t))

	handler := rest.NewHandler(logger, mockItemHandler, mockAnalyticsHandler)

	mockItemHandler.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return([]*domain.Item{
			{
				ID:       id1,
				Type:     "income",
				Amount:   123.45,
				Category: "salary",
				Date:     time.Now(),
			},
			{
				ID:       id2,
				Type:     "expense",
				Amount:   67.89,
				Category: "food",
				Date:     time.Now(),
			},
		}, nil)

	req := httptest.NewRequest("GET", "/items?from_date=2025-10-01&to_date=2025-10-05&limit=10", nil)
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.GetAll(c)

	assert.Equal(t, http.StatusOK, w.Result().StatusCode)
	body := w.Body.String()
	assert.Contains(t, body, `"type":"income"`)
	assert.Contains(t, body, `"type":"expense"`)
	assert.Contains(t, body, `"amount":123.45`)
}

// Test when binding query parameters fails
func TestHandler_GetAll_BindError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemHandler := mock_rest.NewMockItemHandler(ctrl)
	mockAnalyticsHandler := mock_rest.NewMockAnalyticsHandler(ctrl)

	logger := zerolog.New(zerolog.NewTestWriter(t))

	handler := rest.NewHandler(logger, mockItemHandler, mockAnalyticsHandler)

	req := httptest.NewRequest("GET", "/items?from_date=not-a-date", nil)
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.GetAll(c)

	assert.Equal(t, http.StatusBadRequest, w.Result().StatusCode)
	assert.Contains(t, w.Body.String(), "invalid query parameters")
}

// Test for a server error (List returns an error)
func TestHandler_GetAll_ListError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemHandler := mock_rest.NewMockItemHandler(ctrl)
	mockAnalyticsHandler := mock_rest.NewMockAnalyticsHandler(ctrl)

	logger := zerolog.New(zerolog.NewTestWriter(t))

	handler := rest.NewHandler(logger, mockItemHandler, mockAnalyticsHandler)

	mockItemHandler.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return(nil, errors.New("DB error"))

	req := httptest.NewRequest("GET", "/items?limit=10", nil)
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.GetAll(c)

	assert.Equal(t, http.StatusInternalServerError, w.Result().StatusCode)
	assert.Contains(t, w.Body.String(), "DB error")
}

// Test for an empty result
func TestHandler_GetAll_Empty(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemHandler := mock_rest.NewMockItemHandler(ctrl)
	mockAnalyticsHandler := mock_rest.NewMockAnalyticsHandler(ctrl)

	logger := zerolog.New(zerolog.NewTestWriter(t))

	handler := rest.NewHandler(logger, mockItemHandler, mockAnalyticsHandler)

	mockItemHandler.EXPECT().
		List(gomock.Any(), gomock.Any()).
		Return([]*domain.Item{}, nil)

	req := httptest.NewRequest("GET", "/items?limit=10", nil)
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.GetAll(c)

	assert.Equal(t, http.StatusOK, w.Result().StatusCode)
	assert.Equal(t, "[]", strings.TrimSpace(w.Body.String()))
}

func TestHandler_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemHandler := mock_rest.NewMockItemHandler(ctrl)
	mockAnalyticsHandler := mock_rest.NewMockAnalyticsHandler(ctrl)
	logger := zerolog.New(zerolog.NewTestWriter(t))
	handler := rest.NewHandler(logger, mockItemHandler, mockAnalyticsHandler)

	item := domain.Item{
		Type:        "income",
		Amount:      100,
		Category:    "salary",
		Date:        time.Now(),
		Description: "Test income",
	}
	itemJSON, _ := json.Marshal(item)
	expectedID := uuid.New()
	mockItemHandler.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(expectedID, nil)

	req := httptest.NewRequest("POST", "/items", bytes.NewReader(itemJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.Create(c)

	assert.Equal(t, http.StatusCreated, w.Result().StatusCode)
	assert.Contains(t, w.Body.String(), expectedID.String())
}

func TestHandler_Get_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemHandler := mock_rest.NewMockItemHandler(ctrl)
	mockAnalyticsHandler := mock_rest.NewMockAnalyticsHandler(ctrl)
	logger := zerolog.New(zerolog.NewTestWriter(t))
	handler := rest.NewHandler(logger, mockItemHandler, mockAnalyticsHandler)

	id := uuid.New()
	expectedItem := &domain.Item{
		ID:          id,
		Type:        "expense",
		Amount:      50,
		Category:    "food",
		Date:        time.Now(),
		Description: "Test expense",
	}
	mockItemHandler.EXPECT().
		GetByID(gomock.Any(), id).
		Return(expectedItem, nil)

	req := httptest.NewRequest("GET", "/items/"+id.String(), nil)
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: id.String()}}

	handler.Get(c)

	assert.Equal(t, http.StatusOK, w.Result().StatusCode)
	assert.Contains(t, w.Body.String(), expectedItem.Description)
}

func TestHandler_Update_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemHandler := mock_rest.NewMockItemHandler(ctrl)
	mockAnalyticsHandler := mock_rest.NewMockAnalyticsHandler(ctrl)
	logger := zerolog.New(zerolog.NewTestWriter(t))
	handler := rest.NewHandler(logger, mockItemHandler, mockAnalyticsHandler)

	id := uuid.New()
	item := domain.Item{
		Type:        "income",
		Amount:      200,
		Category:    "bonus",
		Date:        time.Now(),
		Description: "Updated income",
	}
	itemJSON, _ := json.Marshal(item)

	mockItemHandler.EXPECT().
		Update(gomock.Any(), gomock.Any()).
		Return(nil)

	req := httptest.NewRequest("PUT", "/items/"+id.String(), bytes.NewReader(itemJSON))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: id.String()}}

	handler.Update(c)

	assert.Equal(t, http.StatusNoContent, w.Result().StatusCode)
}

func TestHandler_Delete_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockItemHandler := mock_rest.NewMockItemHandler(ctrl)
	mockAnalyticsHandler := mock_rest.NewMockAnalyticsHandler(ctrl)
	logger := zerolog.New(zerolog.NewTestWriter(t))
	handler := rest.NewHandler(logger, mockItemHandler, mockAnalyticsHandler)

	id := uuid.New()
	mockItemHandler.EXPECT().
		Delete(gomock.Any(), id).
		Return(nil)

	req := httptest.NewRequest("DELETE", "/items/"+id.String(), nil)
	w := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: id.String()}}

	handler.Delete(c)

	assert.Equal(t, http.StatusNoContent, w.Result().StatusCode)
}
