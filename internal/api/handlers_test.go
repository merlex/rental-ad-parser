package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	api "github.com/merlex/rental-ad-parser/internal/api"
	"github.com/merlex/rental-ad-parser/internal/auth"
	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/storage"
	types "github.com/merlex/rental-ad-parser/internal/types"
)

// MockDatabase реализует интерфейс Database для тестов
type MockDatabase struct {
	ads   []types.AdResponse
	stats *types.StatsResponse
	err   error
}

func (m *MockDatabase) SaveAds(ads []model.Ad) error {
	return m.err
}

func (m *MockDatabase) GetAdByLink(link string) (*model.Ad, error) {
	return nil, m.err
}

func (m *MockDatabase) GetAdByID(id int64) (*types.AdResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, ad := range m.ads {
		if ad.ID == id {
			return &ad, nil
		}
	}
	return nil, storage.ErrNotFound
}

func (m *MockDatabase) GetAllAds() ([]model.Ad, error) {
	return nil, m.err
}

func (m *MockDatabase) GetLatestAds(limit int) ([]model.Ad, error) {
	return nil, m.err
}

func (m *MockDatabase) GetAdsWithFilters(filters types.FilterParams, pagination types.PaginationParams) ([]types.AdResponse, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}

	// Простая фильтрация для тестов
	var filteredAds []types.AdResponse
	for _, ad := range m.ads {
		include := true

		if filters.MinPrice != nil && ad.Price < *filters.MinPrice {
			include = false
		}
		if filters.MaxPrice != nil && ad.Price > *filters.MaxPrice {
			include = false
		}
		if filters.Search != nil && *filters.Search != "" {
			// Простой поиск по заголовку
			found := false
			searchTerm := *filters.Search
			if len(ad.Title) >= len(searchTerm) {
				for i := 0; i <= len(ad.Title)-len(searchTerm); i++ {
					if ad.Title[i:i+len(searchTerm)] == searchTerm {
						found = true
						break
					}
				}
			}
			if !found {
				include = false
			}
		}

		if include {
			filteredAds = append(filteredAds, ad)
		}
	}

	// Применяем пагинацию
	types.CalculateOffset(&pagination)
	start := pagination.Offset
	end := start + pagination.PageSize

	if start >= len(filteredAds) {
		return []types.AdResponse{}, int64(len(filteredAds)), nil
	}

	if end > len(filteredAds) {
		end = len(filteredAds)
	}

	return filteredAds[start:end], int64(len(filteredAds)), nil
}

func (m *MockDatabase) GetStats() (*types.StatsResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.stats, nil
}

func (m *MockDatabase) SearchAds(query string, filters types.FilterParams, pagination types.PaginationParams) ([]types.AdResponse, int64, error) {
	if query != "" {
		filters.Search = stringPtr(query)
	}
	return m.GetAdsWithFilters(filters, pagination)
}

func (m *MockDatabase) Clear() error {
	return m.err
}

func (m *MockDatabase) Close() error {
	return m.err
}

// createTestAds создает тестовые данные
func createTestAds() []types.AdResponse {
	now := time.Now()
	pricePerSquare1 := 15.0
	pricePerSquare2 := 12.5

	return []types.AdResponse{
		{
			ID:             1,
			Link:           "https://example.com/ad1",
			Title:          "Квартира в центре",
			Address:        "Батуми, ул. Центральная 1",
			Price:          900,
			Square:         60,
			Floor:          5,
			Updated:        "2024-01-15",
			CreatedAt:      now,
			UpdatedAt:      now,
			PricePerSquare: &pricePerSquare1,
		},
		{
			ID:             2,
			Link:           "https://example.com/ad2",
			Title:          "Студия у моря",
			Address:        "Батуми, ул. Морская 25",
			Price:          500,
			Square:         40,
			Floor:          3,
			Updated:        "2024-01-14",
			CreatedAt:      now,
			UpdatedAt:      now,
			PricePerSquare: &pricePerSquare2,
		},
	}
}

func TestAuthenticationMiddleware(t *testing.T) {
	testKey := "secret-key"
	testSecret := "jwt-secret"
	mockDB := &MockDatabase{ads: createTestAds()}
	handler := api.NewHandler(mockDB, testKey, testSecret)
	router := handler.SetupRoutes()

	// Генерируем токен для теста
	token, err := auth.GenerateJWT("testuser", testSecret)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	tests := []struct {
		name       string
		apiKey     string
		token      string
		endpoint   string
		expectCode int
	}{
		{"No Key", "", "", "/api/v1/ads", http.StatusUnauthorized},
		{"Wrong Key", "wrong-key", "", "/api/v1/ads", http.StatusUnauthorized},
		{"Correct Key", testKey, "", "/api/v1/ads", http.StatusOK},
		{"Correct Token", "", token, "/api/v1/ads", http.StatusOK},
		{"Wrong Token", "", "wrong-token", "/api/v1/ads", http.StatusUnauthorized},
		{"Health Endpoint No Key", "", "", "/api/v1/health", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", tt.endpoint, nil)
			if tt.apiKey != "" {
				req.Header.Set("X-API-Key", tt.apiKey)
			}
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}

			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.expectCode {
				t.Errorf("handler returned wrong status code: got %v want %v", status, tt.expectCode)
			}
		})
	}
}

func TestGetAds(t *testing.T) {
	// Подготовка
	testAds := createTestAds()
	mockDB := &MockDatabase{ads: testAds}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	// Тест успешного получения объявлений
	req, err := http.NewRequest("GET", "/api/v1/ads", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response types.PaginatedResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response.Data) != 2 {
		t.Errorf("Expected 2 ads, got %d", len(response.Data))
	}

	if response.Pagination.TotalItems != 2 {
		t.Errorf("Expected total items 2, got %d", response.Pagination.TotalItems)
	}
}

func TestGetAdsWithFilters(t *testing.T) {
	// Подготовка
	testAds := createTestAds()
	mockDB := &MockDatabase{ads: testAds}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	// Тест фильтрации по цене
	req, err := http.NewRequest("GET", "/api/v1/ads?min_price=600", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response types.PaginatedResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	// Должна остаться только одна квартира с цeной >= 600
	if len(response.Data) != 1 {
		t.Errorf("Expected 1 ad after filtering, got %d", len(response.Data))
	}

	if response.Data[0].Price < 600 {
		t.Errorf("Expected price >= 600, got %d", response.Data[0].Price)
	}
}

func TestGetAdByID(t *testing.T) {
	// Подготовка
	testAds := createTestAds()
	mockDB := &MockDatabase{ads: testAds}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	// Тест успешного получения объявления
	req, err := http.NewRequest("GET", "/api/v1/ads/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response types.AdResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.ID != 1 {
		t.Errorf("Expected ad with ID 1, got %d", response.ID)
	}

	// Тест получения несуществующего объявления
	req, err = http.NewRequest("GET", "/api/v1/ads/999", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, status)
	}
}

func TestGetAdsPagination(t *testing.T) {
	// Подготовка
	testAds := createTestAds()
	mockDB := &MockDatabase{ads: testAds}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	// Тест пагинации
	req, err := http.NewRequest("GET", "/api/v1/ads?page=1&page_size=1", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response types.PaginatedResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response.Data) != 1 {
		t.Errorf("Expected 1 ad per page, got %d", len(response.Data))
	}

	if response.Pagination.Page != 1 {
		t.Errorf("Expected page 1, got %d", response.Pagination.Page)
	}

	if response.Pagination.PageSize != 1 {
		t.Errorf("Expected page size 1, got %d", response.Pagination.PageSize)
	}

	if !response.Pagination.HasNext {
		t.Error("Expected HasNext to be true")
	}

	if response.Pagination.HasPrevious {
		t.Error("Expected HasPrevious to be false")
	}
}

func TestSearchAds(t *testing.T) {
	// Подготовка
	testAds := createTestAds()
	mockDB := &MockDatabase{ads: testAds}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	// Тест поиска GET запросом
	req, err := http.NewRequest("GET", "/api/v1/ads/search?q=центре", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response types.PaginatedResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response.Data) != 1 {
		t.Errorf("Expected 1 ad in search results, got %d", len(response.Data))
	}

	if response.Data[0].Title != "Квартира в центре" {
		t.Errorf("Expected 'Квартира в центре', got '%s'", response.Data[0].Title)
	}
}

func TestSearchAdsPost(t *testing.T) {
	// Подготовка
	testAds := createTestAds()
	mockDB := &MockDatabase{ads: testAds}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	// Тест поиска POST запросом
	searchReq := types.SearchRequest{
		Query: "Студия",
		Filters: types.FilterParams{
			MaxPrice: intPtr(600),
		},
		Pagination: types.PaginationParams{
			Page:     1,
			PageSize: 10,
		},
	}

	reqBody, err := json.Marshal(searchReq)
	if err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest("POST", "/api/v1/ads/search", bytes.NewBuffer(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response types.PaginatedResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if len(response.Data) != 1 {
		t.Errorf("Expected 1 ad in search results, got %d", len(response.Data))
	}
}

func TestGetStats(t *testing.T) {
	// Подготовка
	testStats := &types.StatsResponse{
		TotalAds:              100,
		AveragePrice:          800.5,
		MinPrice:              300,
		MaxPrice:              2000,
		AverageSquare:         65.5,
		MinSquare:             25,
		MaxSquare:             120,
		AveragePricePerSquare: 12.5,
		PriceDistribution: map[string]int{
			"0-500":     10,
			"501-1000":  60,
			"1001-1500": 25,
			"1501-2000": 5,
			"2000+":     0,
		},
	}

	mockDB := &MockDatabase{stats: testStats}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	req, err := http.NewRequest("GET", "/api/v1/stats", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response types.StatsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.TotalAds != 100 {
		t.Errorf("Expected total ads 100, got %d", response.TotalAds)
	}

	if response.AveragePrice != 800.5 {
		t.Errorf("Expected average price 800.5, got %f", response.AveragePrice)
	}
}

func TestHealth(t *testing.T) {
	mockDB := &MockDatabase{}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	req, err := http.NewRequest("GET", "/api/v1/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%v'", response["status"])
	}
}

func TestInvalidFilters(t *testing.T) {
	mockDB := &MockDatabase{}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	// Тест с некорректным параметром min_price
	req, err := http.NewRequest("GET", "/api/v1/ads?min_price=invalid", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, status)
	}

	var response types.ErrorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Error != "Invalid filters" {
		t.Errorf("Expected error 'Invalid filters', got '%s'", response.Error)
	}
}

func TestDatabaseError(t *testing.T) {
	// Подготовка с ошибкой базы данных
	mockDB := &MockDatabase{err: storage.ErrNotFound}
	handler := api.NewHandler(mockDB, "secret-key", "jwt-secret")
	router := handler.SetupRoutes()

	req, err := http.NewRequest("GET", "/api/v1/ads", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "secret-key")

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusInternalServerError {
		t.Errorf("Expected status code %d, got %d", http.StatusInternalServerError, status)
	}
}

func TestFilterValidation(t *testing.T) {
	tests := []struct {
		name        string
		filters     types.FilterParams
		expectError bool
	}{
		{
			name: "Valid filters",
			filters: types.FilterParams{
				MinPrice:  intPtr(500),
				MaxPrice:  intPtr(1000),
				SortBy:    stringPtr("price"),
				SortOrder: stringPtr("asc"),
			},
			expectError: false,
		},
		{
			name: "Invalid price range",
			filters: types.FilterParams{
				MinPrice: intPtr(1000),
				MaxPrice: intPtr(500),
			},
			expectError: true,
		},
		{
			name: "Invalid sort field",
			filters: types.FilterParams{
				SortBy: stringPtr("invalid_field"),
			},
			expectError: true,
		},
		{
			name: "Invalid sort order",
			filters: types.FilterParams{
				SortOrder: stringPtr("invalid_order"),
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := types.ValidateFilterParams(&tt.filters)
			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
		})
	}
}

// Вспомогательные функции для тестов
func intPtr(i int) *int {
	return &i
}

func stringPtr(s string) *string {
	return &s
}

// Добавляем ошибку для тестов
var ErrNotFound = fmt.Errorf("not found")

func init() {
	// Это нужно для storage.ErrNotFound в тестах
	storage.ErrNotFound = ErrNotFound
}
