package api_test

import (
	"testing"
	"time"

	api "github.com/merlex/rental-ad-parser/internal/api"
	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/types"
	"github.com/stretchr/testify/assert"
)

func TestConvertToAdResponse(t *testing.T) {
	tests := []struct {
		name     string
		input    model.Ad
		expected types.AdResponse
	}{
		{
			name: "Test with all fields",
			input: model.Ad{
				Link:    "https://example.com/ad1",
				Title:   "Test Ad",
				Address: "Test Address",
				Price:   1000,
				Square:  50,
				Floor:    5,
				Updated: "2024-01-01",
			},
			expected: types.AdResponse{
				Link:        "https://example.com/ad1",
				Title:       "Test Ad",
				Address:     "Test Address",
				Price:       1000,
				Square:      50,
				Floor:       5,
				Updated:     "2024-01-01",
				PricePerSquare: float64Ptr(20.0),
			},
		},
		{
			name: "Test with zero square",
			input: model.Ad{
				Link:    "https://example.com/ad2",
				Price:   1000,
				Square:  0, // Проверка деления на ноль
			},
			expected: types.AdResponse{
				Link:    "https://example.com/ad2",
				Price:   1000,
				Square:  0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Now()
			result := api.ConvertToAdResponse(tt.input, 1, now, now)
			
			// Проверяем, что ID установлен корректно
			assert.Equal(t, int64(1), result.ID)
			
			// Проверяем, что временные метки установлены
			assert.False(t, result.CreatedAt.IsZero())
			assert.False(t, result.UpdatedAt.IsZero())
			
			// Проверяем остальные поля
			assert.Equal(t, tt.expected.Link, result.Link)
			assert.Equal(t, tt.expected.Title, result.Title)
			assert.Equal(t, tt.expected.Address, result.Address)
			assert.Equal(t, tt.expected.Price, result.Price)
			assert.Equal(t, tt.expected.Square, result.Square)
			assert.Equal(t, tt.expected.Floor, result.Floor)
			assert.Equal(t, tt.expected.Updated, result.Updated)
			
			// Проверяем цену за квадратный метр
			if tt.input.Square > 0 {
				expectedPricePerSquare := float64(tt.input.Price) / float64(tt.input.Square)
				assert.NotNil(t, result.PricePerSquare)
				assert.InDelta(t, expectedPricePerSquare, *result.PricePerSquare, 0.001)
			} else {
				assert.Nil(t, result.PricePerSquare)
			}
		})
	}
}

func TestDefaultPagination(t *testing.T) {
	result := api.DefaultPagination()
	
	// Проверяем значения по умолчанию
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, 20, result.PageSize)
	assert.Equal(t, 0, result.Offset)
	
	// Проверяем, что CalculateOffset работает корректно
	result.Page = 2
	result.CalculateOffset()
	assert.Equal(t, 20, result.Offset)
}

func TestDefaultFilters(t *testing.T) {
	result := api.DefaultFilters()
	
	// Проверяем значения по умолчанию
	assert.NotNil(t, result.SortBy)
	assert.Equal(t, "created_at", *result.SortBy)
	
	assert.NotNil(t, result.SortOrder)
	assert.Equal(t, "desc", *result.SortOrder)
	
	// Проверяем, что остальные поля nil
	nilFields := []**int{
		&result.MinPrice,
		&result.MaxPrice,
		&result.MinSquare,
		&result.MaxSquare,
		&result.MinFloor,
		&result.MaxFloor,
	}
	
	for _, field := range nilFields {
		assert.Nil(t, *field)
	}
}

// Вспомогательная функция для создания указателя на float64
func float64Ptr(f float64) *float64 {
	return &f
}
