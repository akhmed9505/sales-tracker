package rest

import (
	"context"
	"strconv"

	"github.com/akhmed9505/sales-tracker/internal/domain"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/ginext"
)

//go:generate mockgen -source=handlers.go -destination=mocks/mock.go
type ItemHandler interface {
	Create(ctx context.Context, item *domain.Item) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Item, error)
	Update(ctx context.Context, item *domain.Item) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter *domain.ItemFilter) ([]*domain.Item, error)
}

type AnalyticsHandler interface {
	Sum(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error)
	Avg(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error)
	Count(ctx context.Context, filter *domain.AnalyticsFilter) (int64, error)
	Median(ctx context.Context, filter *domain.AnalyticsFilter) (float64, error)
	Percentile(ctx context.Context, filter *domain.AnalyticsFilter, percentile float64) (float64, error)
	Aggregate(ctx context.Context, filter *domain.AnalyticsFilter) (domain.AnalyticsResult, error)
}

type Handler struct {
	logger           zerolog.Logger
	itemHandler      ItemHandler
	analyticsHandler AnalyticsHandler
}

func NewHandler(logger zerolog.Logger, itemHandler ItemHandler, analyticsHandler AnalyticsHandler) *Handler {
	return &Handler{
		logger:           logger,
		itemHandler:      itemHandler,
		analyticsHandler: analyticsHandler,
	}
}

func (h *Handler) Create(c *ginext.Context) {
	var item domain.Item
	if err := c.BindJSON(&item); err != nil {
		h.logger.Error().Err(err).Msg("Invalid request body in Create")
		c.JSON(400, ginext.H{"error": "invalid request body"})
		return
	}
	h.logger.Info().Msgf("Creating item: %+v", item)

	id, err := h.itemHandler.Create(c.Request.Context(), &item)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to create item")
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}

	h.logger.Info().Msgf("Item created with ID: %s", id.String())
	c.JSON(201, ginext.H{"id": id.String()})
}

func (h *Handler) Update(c *ginext.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.logger.Error().Err(err).Msgf("Invalid UUID in Update: %s", idStr)
		c.JSON(400, ginext.H{"error": "invalid id"})
		return
	}
	h.logger.Info().Msgf("Updating item with ID: %s", id.String())

	var item domain.Item
	if err := c.BindJSON(&item); err != nil {
		h.logger.Error().Err(err).Msg("Invalid request body in Update")
		c.JSON(400, ginext.H{"error": "invalid query parameters"})
		return
	}
	item.ID = id

	if err := h.itemHandler.Update(c.Request.Context(), &item); err != nil {
		h.logger.Error().Err(err).Msgf("Failed to update item with ID: %s", id.String())
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}
	h.logger.Info().Msgf("Successfully updated item with ID: %s", id.String())
	c.JSON(204, ginext.H{"success": "successfully updated"})
}

func (h *Handler) Get(c *ginext.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.logger.Error().Err(err).Msgf("Invalid UUID in Get: %s", idStr)
		c.JSON(400, ginext.H{"error": "invalid id"})
		return
	}
	h.logger.Info().Msgf("Fetching item with ID: %s", id.String())

	item, err := h.itemHandler.GetByID(c.Request.Context(), id)
	if err != nil {
		h.logger.Error().Err(err).Msgf("Failed to get item with ID: %s", id.String())
		c.JSON(500, ginext.H{"error": "item not found"})
		return
	}
	h.logger.Info().Msgf("Successfully fetched item with ID: %s", id.String())

	c.JSON(200, item)
}

func (h *Handler) GetAll(c *ginext.Context) {
	var filter domain.ItemFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.logger.Error().Err(err).Msg("Invalid query parameters in GetAll")
		c.JSON(400, ginext.H{"error": "invalid query parameters"})
		return
	}
	h.logger.Info().Msgf("Fetching items with filter: %+v", filter)

	items, err := h.itemHandler.List(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to list items")
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}

	if len(items) == 0 {
		h.logger.Info().Msg("No items found")
		c.JSON(200, []domain.Item{})
		return
	}
	h.logger.Info().Msgf("Found %d items", len(items))
	c.JSON(200, items)
}

func (h *Handler) Delete(c *ginext.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.logger.Error().Err(err).Msgf("Invalid UUID in Delete: %s", idStr)
		c.JSON(400, ginext.H{"error": "invalid id"})
		return
	}
	h.logger.Info().Msgf("Deleting item with ID: %s", id.String())

	err = h.itemHandler.Delete(c.Request.Context(), id)
	if err != nil {
		h.logger.Error().Err(err).Msgf("Failed to delete item with ID: %s", id.String())
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}
	h.logger.Info().Msgf("Successfully deleted item with ID: %s", id.String())
	c.Status(204)
	c.Writer.WriteHeaderNow()

}

// Analytics

func (h *Handler) Sum(c *ginext.Context) {
	var filter domain.AnalyticsFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.logger.Error().Err(err).Msg("Invalid query parameters in Sum")
		c.JSON(400, ginext.H{"error": "invalid query parameters"})
		return
	}
	h.logger.Info().Msgf("Calculating sum with filter: %+v", filter)

	result, err := h.analyticsHandler.Sum(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to calculate sum")
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}
	h.logger.Info().Msgf("Sum result: %f", result)
	c.JSON(200, ginext.H{"sum": result})
}

func (h *Handler) Avg(c *ginext.Context) {
	var filter domain.AnalyticsFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.logger.Error().Err(err).Msg("Invalid query parameters in Avg")
		c.JSON(400, ginext.H{"error": "invalid query parameters"})
		return
	}
	h.logger.Info().Msgf("Calculating average with filter: %+v", filter)

	result, err := h.analyticsHandler.Avg(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to calculate average")
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}
	h.logger.Info().Msgf("Average result: %f", result)
	c.JSON(200, ginext.H{"avg": result})
}

func (h *Handler) Count(c *ginext.Context) {
	var filter domain.AnalyticsFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.logger.Error().Err(err).Msg("Invalid query parameters in Count")
		c.JSON(400, ginext.H{"error": "invalid query parameters"})
		return
	}
	h.logger.Info().Msgf("Counting with filter: %+v", filter)

	result, err := h.analyticsHandler.Count(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to count")
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}
	h.logger.Info().Msgf("Count result: %d", result)
	c.JSON(200, ginext.H{"count": result})
}

func (h *Handler) Median(c *ginext.Context) {
	var filter domain.AnalyticsFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.logger.Error().Err(err).Msg("Invalid query parameters in Median")
		c.JSON(400, ginext.H{"error": "invalid query parameters"})
		return
	}
	h.logger.Info().Msgf("Calculating median with filter: %+v", filter)

	result, err := h.analyticsHandler.Median(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to calculate median")
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}
	h.logger.Info().Msgf("Median result: %f", result)
	c.JSON(200, ginext.H{"median": result})
}

func (h *Handler) Percentile(c *ginext.Context) {
	var filter domain.AnalyticsFilter
	percentileStr := c.Query("percentile")
	if percentileStr == "" {
		h.logger.Error().Msg("Missing percentile query parameter")
		c.JSON(400, ginext.H{"error": "missing percentile query parameter"})
		return
	}
	percentile, err := strconv.ParseFloat(percentileStr, 64)
	if err != nil || percentile < 0 || percentile > 1 {
		h.logger.Error().Err(err).Msgf("Invalid percentile value: %s", percentileStr)
		c.JSON(400, ginext.H{"error": "invalid percentile value, must be between 0 and 1"})
		return
	}
	h.logger.Info().Msgf("Calculating percentile: %f with filter: %+v", percentile, filter)

	if err := c.ShouldBindQuery(&filter); err != nil {
		h.logger.Error().Err(err).Msg("Invalid query parameters in Percentile")
		c.JSON(400, ginext.H{"error": "invalid query parameters"})
		return
	}

	result, err := h.analyticsHandler.Percentile(c.Request.Context(), &filter, percentile)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to calculate percentile")
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}
	h.logger.Info().Msgf("Percentile result: %f", result)
	c.JSON(200, ginext.H{"percentile": result, "percentile_value": percentile})
}

func (h *Handler) Aggregate(c *ginext.Context) {
	var filter domain.AnalyticsFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		h.logger.Error().Err(err).Msg("Invalid query parameters in Aggregate")
		c.JSON(400, ginext.H{"error": "invalid query parameters"})
		return
	}
	h.logger.Info().Msgf("Aggregating with filter: %+v", filter)

	result, err := h.analyticsHandler.Aggregate(c.Request.Context(), &filter)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to aggregate")
		c.JSON(500, ginext.H{"error": err.Error()})
		return
	}
	h.logger.Info().Msgf("Aggregation result: %+v", result)
	c.JSON(200, result)
}
