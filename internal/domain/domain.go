package domain

import (
	"time"

	"github.com/google/uuid"
)

// Item — sale or transaction record
type Item struct {
	ID          uuid.UUID `json:"id"`          // unique record identifier
	Type        string    `json:"type"`        // type: "income" or "expense"
	Amount      float64   `json:"amount"`      // non-negative amount
	Category    string    `json:"category"`    // category ("food", "transport", etc.)
	Date        time.Time `json:"date"`        // transaction date and time
	Description string    `json:"description"` // optional description
	CreatedAt   time.Time `json:"created_at"`  // creation date
	UpdatedAt   time.Time `json:"updated_at"`  // update date
}

// ItemFilter — parameters for filtering and paginating the list of records
type ItemFilter struct {
	FromDate  *time.Time `form:"from_date" time_format:"2006-01-02" time_utc:"1"`
	ToDate    *time.Time `form:"to_date" time_format:"2006-01-02" time_utc:"1"`
	MinAmount *float64   `form:"min_amount"`
	MaxAmount *float64   `form:"max_amount"`
	Category  *string    `form:"category"`
	Type      *string    `form:"type"`
	Limit     int        `form:"limit"`
	Offset    int        `form:"offset"`
	SortBy    string     `form:"sort_by"`
	SortDesc  bool       `form:"sort_desc"`
}

// AnalyticsFilter — parameters for filtering and grouping analytics data
type AnalyticsFilter struct {
	FromDate *time.Time `form:"from_date" time_format:"2006-01-02" time_utc:"1"`
	ToDate   *time.Time `form:"to_date" time_format:"2006-01-02" time_utc:"1"`
	Category *string    `json:"category,omitempty"`
	Type     *string    `json:"type,omitempty"`
	GroupBy  string     `json:"group_by,omitempty"`
}

// AnalyticsResult — structure with aggregation results
type AnalyticsResult struct {
	GroupKey     string  `json:"group_key"`     // grouping key
	Sum          float64 `json:"sum"`           // sum of values
	Avg          float64 `json:"avg"`           // average
	Count        int64   `json:"count"`         // count
	Median       float64 `json:"median"`        // median
	Percentile90 float64 `json:"percentile_90"` // 90th percentile
}
