package api

import (
	"time"

	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/types"
)

// ConvertToAdResponse converts model.Ad to AdResponse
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

	// Вычисляем цену за квадратный метр
	if ad.Square > 0 {
		pricePerSquare := float64(ad.Price) / float64(ad.Square)
		response.PricePerSquare = &pricePerSquare
	}

	return response
}

// DefaultPagination возвращает параметры пагинации по умолчанию
func DefaultPagination() types.PaginationParams {
	return types.PaginationParams{
		Page:     1,
		PageSize: 20,
		Offset:   0,
	}
}

// DefaultFilters возвращает фильтры по умолчанию
func DefaultFilters() types.FilterParams {
	sortBy := "created_at"
	sortOrder := "desc"

	return types.FilterParams{
		SortBy:    &sortBy,
		SortOrder: &sortOrder,
	}
}
