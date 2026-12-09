package types

import (
	"fmt"
	"time"
)

// FilterParams defines the filtering parameters for the API.
type FilterParams struct {
	MinPrice      *int    `json:"min_price,omitempty"`
	MaxPrice      *int    `json:"max_price,omitempty"`
	MinSquare     *int    `json:"min_square,omitempty"`
	MaxSquare     *int    `json:"max_square,omitempty"`
	MinFloor      *int    `json:"min_floor,omitempty"`
	MaxFloor      *int    `json:"max_floor,omitempty"`
	Search        *string `json:"search,omitempty"`
	UpdatedAfter  *string `json:"updated_after,omitempty"`
	UpdatedBefore *string `json:"updated_before,omitempty"`
	City          *string `json:"city,omitempty"`
	SortBy        *string `json:"sort_by,omitempty"`
	SortOrder     *string `json:"sort_order,omitempty"`
}

// PaginationParams defines the pagination parameters for the API.
type PaginationParams struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Offset   int `json:"-"`
}

// AdResponse defines the structure of a single ad in an API response.
type AdResponse struct {
	ID             int64     `json:"id"`
	Link           string    `json:"link"`
	Title          string    `json:"title"`
	Address        string    `json:"address"`
	Price          int       `json:"price"`
	Square         int       `json:"square"`
	Floor          int       `json:"floor"`
	Updated        string    `json:"updated"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	PricePerSquare *float64  `json:"price_per_square,omitempty"`
}

// PaginatedResponse defines the structure of a paginated API response.
type PaginatedResponse struct {
	Data       []AdResponse   `json:"data"`
	Pagination PaginationInfo `json:"pagination"`
	Filters    *FilterParams  `json:"filters,omitempty"`
	Stats      *ResponseStats `json:"stats,omitempty"`
}

// PaginationInfo defines the structure of pagination details in an API response.
type PaginationInfo struct {
	Page         int   `json:"page"`
	PageSize     int   `json:"page_size"`
	TotalItems   int64 `json:"total_items"`
	TotalPages   int   `json:"total_pages"`
	HasNext      bool  `json:"has_next"`
	HasPrevious  bool  `json:"has_previous"`
	NextPage     *int  `json:"next_page,omitempty"`
	PreviousPage *int  `json:"previous_page,omitempty"`
}

// ResponseStats defines the structure of statistics in an API response.
type ResponseStats struct {
	Count                 int     `json:"count"`
	AveragePrice          float64 `json:"average_price"`
	MinPrice              int     `json:"min_price"`
	MaxPrice              int     `json:"max_price"`
	AverageSquare         float64 `json:"average_square"`
	MinSquare             int     `json:"min_square"`
	MaxSquare             int     `json:"max_square"`
	AveragePricePerSquare float64 `json:"average_price_per_square"`
}

// ErrorResponse defines the structure of an error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code,omitempty"`
}

// SuccessResponse defines the structure of a success response.
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// StatsResponse defines the structure of the database statistics response.
type StatsResponse struct {
	TotalAds              int64          `json:"total_ads"`
	AveragePrice          float64        `json:"average_price"`
	MinPrice              int            `json:"min_price"`
	MaxPrice              int            `json:"max_price"`
	AverageSquare         float64        `json:"average_square"`
	MinSquare             int            `json:"min_square"`
	MaxSquare             int            `json:"max_square"`
	AveragePricePerSquare float64        `json:"average_price_per_square"`
	PriceDistribution     map[string]int `json:"price_distribution"`
	SquareDistribution    map[string]int `json:"square_distribution"`
	FloorDistribution     map[string]int `json:"floor_distribution"`
	RecentActivity        []DailyStats   `json:"recent_activity"`
}

// DailyStats defines the structure for daily activity statistics.
type DailyStats struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// SearchRequest defines the structure of a search request.
type SearchRequest struct {
	Query      string           `json:"query"`
	Filters    FilterParams     `json:"filters"`
	Pagination PaginationParams `json:"pagination"`
}

// CalculateOffset calculates the offset for an SQL query.
func CalculateOffset(p *PaginationParams) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 20
	}
	p.Offset = (p.Page - 1) * p.PageSize
}

// CalculateOffset calculates the offset for an SQL query.
func (p *PaginationParams) CalculateOffset() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 20
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}

	p.Offset = (p.Page - 1) * p.PageSize
}

// Validate checks the correctness of the filter parameters.
func (f *FilterParams) Validate() error {
	if f.MinPrice != nil && f.MaxPrice != nil && *f.MinPrice > *f.MaxPrice {
		return fmt.Errorf("min_price cannot be greater than max_price")
	}

	if f.MinSquare != nil && f.MaxSquare != nil && *f.MinSquare > *f.MaxSquare {
		return fmt.Errorf("min_square cannot be greater than max_square")
	}

	if f.MinFloor != nil && f.MaxFloor != nil && *f.MinFloor > *f.MaxFloor {
		return fmt.Errorf("min_floor cannot be greater than max_floor")
	}

	if f.SortBy != nil {
		validSortFields := map[string]bool{
			"price":      true,
			"square":     true,
			"floor":      true,
			"updated":    true,
			"created_at": true,
			"title":      true,
		}
		if !validSortFields[*f.SortBy] {
			return fmt.Errorf("invalid sort_by field: %s", *f.SortBy)
		}
	}

	if f.SortOrder != nil {
		if *f.SortOrder != "asc" && *f.SortOrder != "desc" {
			return fmt.Errorf("invalid sort_order: %s, must be 'asc' or 'desc'", *f.SortOrder)
		}
	}

	return nil
}

// ValidateFilterParams checks the correctness of the filter parameters.
func ValidateFilterParams(f *FilterParams) error {
	if f.MinPrice != nil && f.MaxPrice != nil && *f.MinPrice > *f.MaxPrice {
		return fmt.Errorf("min_price cannot be greater than max_price")
	}
	if f.MinSquare != nil && f.MaxSquare != nil && *f.MinSquare > *f.MaxSquare {
		return fmt.Errorf("min_square cannot be greater than max_square")
	}
	if f.MinFloor != nil && f.MaxFloor != nil && *f.MinFloor > *f.MaxFloor {
		return fmt.Errorf("min_floor cannot be greater than max_floor")
	}
	if f.SortBy != nil && *f.SortBy != "price" && *f.SortBy != "square" && *f.SortBy != "floor" && *f.SortBy != "updated" && *f.SortBy != "created_at" {
		return fmt.Errorf("invalid sort_by value")
	}
	if f.SortOrder != nil && *f.SortOrder != "asc" && *f.SortOrder != "desc" {
		return fmt.Errorf("invalid sort_order value")
	}
	return nil
}
