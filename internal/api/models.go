package api

import (
	"time"

	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/types"
)

// ConvertToAdResponse converts a model.Ad object to a types.AdResponse object.
// It calculates the price per square meter and populates the response structure.
//
// Parameters:
//   - ad: The model.Ad object to convert.
//   - id: The unique identifier for the ad.
//   - createdAt: The timestamp when the ad was created.
//   - updatedAt: The timestamp when the ad was last updated.
//
// Returns:
//   - A types.AdResponse object suitable for API responses.
func ConvertToAdResponse(ad model.Ad, id int64, createdAt, updatedAt time.Time) types.AdResponse {
	response := types.AdResponse{
		ID:        id,
		Link:      ad.Link,
		Title:     ad.Title,
		Address:   ad.Address,
		Price:     ad.Price,
		Square:    ad.Square,
		Floor:     ad.Floor,
		Updated:   ad.Updated,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}

	// Calculate price per square meter
	if ad.Square > 0 {
		pricePerSquare := float64(ad.Price) / float64(ad.Square)
		response.PricePerSquare = &pricePerSquare
	}

	return response
}

// DefaultPagination returns the default pagination parameters.
// By default, it returns page 1 with a page size of 20.
//
// Returns:
//   - A types.PaginationParams object with default values.
func DefaultPagination() types.PaginationParams {
	return types.PaginationParams{
		Page:     1,
		PageSize: 20,
		Offset:   0,
	}
}

// DefaultFilters returns the default filter parameters.
// By default, it sorts by "created_at" in descending order.
//
// Returns:
//   - A types.FilterParams object with default sorting values.
func DefaultFilters() types.FilterParams {
	sortBy := "created_at"
	sortOrder := "desc"

	return types.FilterParams{
		SortBy:    &sortBy,
		SortOrder: &sortOrder,
	}
}
