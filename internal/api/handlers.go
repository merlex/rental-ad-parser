package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/merlex/rental-ad-parser/internal/auth"
	"github.com/merlex/rental-ad-parser/internal/storage"
	"github.com/merlex/rental-ad-parser/internal/types"
)

// Handler обрабчик HTTP запросов
type Handler struct {
	db        storage.Database
	apiKey    string
	jwtSecret string
}

// NewHandler создает новый обрабчик
func NewHandler(db storage.Database, apiKey string, jwtSecret string) *Handler {
	return &Handler{db: db, apiKey: apiKey, jwtSecret: jwtSecret}
}

// SetupRoutes настраивает маршруты API
func (h *Handler) SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	// API v1
	api := r.PathPrefix("/api/v1").Subrouter()

	// Публичные маршруты
	api.HandleFunc("/health", h.Health).Methods("GET")
	api.HandleFunc("/docs", h.GetDocs).Methods("GET")
	api.HandleFunc("/login", h.Login).Methods("POST")

	// Приватные маршруты
	privateAPI := api.PathPrefix("").Subrouter()
	privateAPI.Use(h.AuthenticationMiddleware)

	privateAPI.HandleFunc("/ads", h.GetAds).Methods("GET")
	privateAPI.HandleFunc("/ads/{id:[0-9]+}", h.GetAdByID).Methods("GET")
	privateAPI.HandleFunc("/ads/search", h.SearchAds).Methods("GET", "POST")
	privateAPI.HandleFunc("/stats", h.GetStats).Methods("GET")

	return r
}

// AuthenticationMiddleware проверяет API ключ или JWT токен
func (h *Handler) AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Проверяем JWT токен
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if token, err := auth.ValidateJWT(tokenString, h.jwtSecret); err == nil && token.Valid {
				next.ServeHTTP(w, r)
				return
			}
		}

		// Проверяем API ключ
		clientKey := r.Header.Get("X-API-Key")
		if h.apiKey != "" && clientKey == h.apiKey {
			next.ServeHTTP(w, r)
			return
		}

		h.writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized", "Invalid or missing API key or JWT token")
	})
}

// Login аутентифицирует пользователя и возвращает JWT токен
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid request", "Invalid JSON")
		return
	}

	// TODO: Проверить логин и пароль в базе данных
	if creds.Username == "admin" && creds.Password == "password" {
		token, err := auth.GenerateJWT(creds.Username, h.jwtSecret)
		if err != nil {
			h.writeErrorResponse(w, http.StatusInternalServerError, "Failed to generate token", err.Error())
			return
		}
		h.writeJSONResponse(w, http.StatusOK, map[string]string{"token": token})
	} else {
		h.writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized", "Invalid credentials")
	}
}

// GetAds возвращает список объявлений с фильтрацией и пагинацией
func (h *Handler) GetAds(w http.ResponseWriter, r *http.Request) {
	// Парсим параметры запроса
	filters, err := h.parseFilters(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid filters", err.Error())
		return
	}

	pagination := h.parsePagination(r)

	// Валидируем фильтры
	if err := filters.Validate(); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid filters", err.Error())
		return
	}

	// Получаем данные из БД
	ads, totalCount, err := h.db.GetAdsWithFilters(filters, pagination)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Database error", err.Error())
		return
	}

	// Формируем ответ
	response := h.buildPaginatedResponse(ads, totalCount, pagination, &filters)

	h.writeJSONResponse(w, http.StatusOK, response)
}

// GetAdByID возвращает объявление по ID
func (h *Handler) GetAdByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid ID", "ID must be a number")
		return
	}

	// Получаем объявление с фильтром по ID (через лимит 1)
	filters := types.FilterParams{
		SortBy: stringPtr("id"),
	}
	pagination := types.PaginationParams{Page: 1, PageSize: 1}

	ads, _, err := h.db.GetAdsWithFilters(filters, pagination)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Database error", err.Error())
		return
	}

	// Ищем объявление с нужным ID
	var foundAd *types.AdResponse
	for _, ad := range ads {
		if ad.ID == id {
			foundAd = &ad
			break
		}
	}

	if foundAd == nil {
		h.writeErrorResponse(w, http.StatusNotFound, "Ad not found", fmt.Sprintf("Ad with ID %d not found", id))
		return
	}

	h.writeJSONResponse(w, http.StatusOK, foundAd)
}

// SearchAds выполняет поиск объявлений
func (h *Handler) SearchAds(w http.ResponseWriter, r *http.Request) {
	var query string
	var filters types.FilterParams
	var pagination types.PaginationParams

	if r.Method == "POST" {
		// POST запрос с JSON телом
		var searchReq types.SearchRequest
		if err := json.NewDecoder(r.Body).Decode(&searchReq); err != nil {
			h.writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON", err.Error())
			return
		}

		query = searchReq.Query
		filters = searchReq.Filters
		pagination = searchReq.Pagination
	} else {
		// GET запрос с query параметрами
		query = r.URL.Query().Get("q")
		var err error
		filters, err = h.parseFilters(r)
		if err != nil {
			h.writeErrorResponse(w, http.StatusBadRequest, "Invalid filters", err.Error())
			return
		}
		// Ensure the 'q' parameter from the URL is used as the search term,
		// especially if it's provided alongside other filter parameters.
		if query != "" {
			filters.Search = &query
		}
		pagination = h.parsePagination(r)
	}

	// Валидируем фильтры
	if err := filters.Validate(); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid filters", err.Error())
		return
	}

	// Выполняем поиск
	ads, totalCount, err := h.db.SearchAds(query, filters, pagination)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Database error", err.Error())
		return
	}

	// Формируем ответ
	response := h.buildPaginatedResponse(ads, totalCount, pagination, &filters)

	h.writeJSONResponse(w, http.StatusOK, response)
}

// GetStats возвращает статистику
func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.db.GetStats()
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Database error", err.Error())
		return
	}

	h.writeJSONResponse(w, http.StatusOK, stats)
}

// Health проверка здоровья API
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": fmt.Sprintf("%d", getCurrentTimestamp()),
		"version":   "1.0.0",
	}

	h.writeJSONResponse(w, http.StatusOK, health)
}

// GetDocs возвращает документацию API
func (h *Handler) GetDocs(w http.ResponseWriter, r *http.Request) {
	docs := map[string]interface{}{
		"name":        "Rental Ad Parser API",
		"version":     "1.0.0",
		"description": "REST API for rental advertisement data",
		"endpoints": map[string]interface{}{
			"GET /api/v1/ads": map[string]interface{}{
				"description": "Get ads with filtering and pagination",
				"parameters": map[string]string{
					"page":           "Page number (default: 1)",
					"page_size":      "Items per page (default: 20, max: 100)",
					"min_price":      "Minimum price filter",
					"max_price":      "Maximum price filter",
					"min_square":     "Minimum square filter",
					"max_square":     "Maximum square filter",
					"min_floor":      "Minimum floor filter",
					"max_floor":      "Maximum floor filter",
					"search":         "Search in title and address",
					"city":           "Filter by city",
					"updated_after":  "Filter by creation date (YYYY-MM-DD)",
					"updated_before": "Filter by creation date (YYYY-MM-DD)",
					"sort_by":        "Sort field (price, square, floor, updated, created_at)",
					"sort_order":     "Sort order (asc, desc)",
				},
			},
			"GET /api/v1/ads/{id}": map[string]interface{}{
				"description": "Get specific ad by ID",
			},
			"GET /api/v1/ads/search": map[string]interface{}{
				"description": "Search ads by query string",
				"parameters": map[string]string{
					"q": "Search query",
				},
			},
			"POST /api/v1/ads/search": map[string]interface{}{
				"description": "Advanced search with JSON body",
				"body": map[string]interface{}{
					"query":      "Search query string",
					"filters":    "Filter object",
					"pagination": "Pagination object",
				},
			},
			"GET /api/v1/stats": map[string]interface{}{
				"description": "Get database statistics",
			},
			"GET /api/v1/health": map[string]interface{}{
				"description": "API health check",
			},
		},
	}

	h.writeJSONResponse(w, http.StatusOK, docs)
}

// parseFilters парсит фильтры из HTTP запроса
func (h *Handler) parseFilters(r *http.Request) (types.FilterParams, error) {
	filters := DefaultFilters()
	query := r.URL.Query()

	// Цена
	if minPrice := query.Get("min_price"); minPrice != "" {
		if val, err := strconv.Atoi(minPrice); err == nil {
			filters.MinPrice = &val
		} else {
			return filters, fmt.Errorf("invalid min_price: %s", minPrice)
		}
	}

	if maxPrice := query.Get("max_price"); maxPrice != "" {
		if val, err := strconv.Atoi(maxPrice); err == nil {
			filters.MaxPrice = &val
		} else {
			return filters, fmt.Errorf("invalid max_price: %s", maxPrice)
		}
	}

	// Площадь
	if minSquare := query.Get("min_square"); minSquare != "" {
		if val, err := strconv.Atoi(minSquare); err == nil {
			filters.MinSquare = &val
		} else {
			return filters, fmt.Errorf("invalid min_square: %s", minSquare)
		}
	}

	if maxSquare := query.Get("max_square"); maxSquare != "" {
		if val, err := strconv.Atoi(maxSquare); err == nil {
			filters.MaxSquare = &val
		} else {
			return filters, fmt.Errorf("invalid max_square: %s", maxSquare)
		}
	}

	// Этаж
	if minFloor := query.Get("min_floor"); minFloor != "" {
		if val, err := strconv.Atoi(minFloor); err == nil {
			filters.MinFloor = &val
		} else {
			return filters, fmt.Errorf("invalid min_floor: %s", minFloor)
		}
	}

	if maxFloor := query.Get("max_floor"); maxFloor != "" {
		if val, err := strconv.Atoi(maxFloor); err == nil {
			filters.MaxFloor = &val
		} else {
			return filters, fmt.Errorf("invalid max_floor: %s", maxFloor)
		}
	}

	// Поиск
	if search := query.Get("search"); search != "" {
		filters.Search = &search
	}

	// Город
	if city := query.Get("city"); city != "" {
		filters.City = &city
	}

	// Даты
	if updatedAfter := query.Get("updated_after"); updatedAfter != "" {
		filters.UpdatedAfter = &updatedAfter
	}

	if updatedBefore := query.Get("updated_before"); updatedBefore != "" {
		filters.UpdatedBefore = &updatedBefore
	}

	// Сортировка
	if sortBy := query.Get("sort_by"); sortBy != "" {
		filters.SortBy = &sortBy
	}

	if sortOrder := query.Get("sort_order"); sortOrder != "" {
		filters.SortOrder = &sortOrder
	}

	return filters, nil
}

// parsePagination парсит параметры пагинации
func (h *Handler) parsePagination(r *http.Request) types.PaginationParams {
	pagination := DefaultPagination()
	query := r.URL.Query()

	if page := query.Get("page"); page != "" {
		if val, err := strconv.Atoi(page); err == nil && val > 0 {
			pagination.Page = val
		}
	}

	if pageSize := query.Get("page_size"); pageSize != "" {
		if val, err := strconv.Atoi(pageSize); err == nil && val > 0 {
			pagination.PageSize = val
		}
	}

	return pagination
}

// buildPaginatedResponse строит ответ с пагинацией
func (h *Handler) buildPaginatedResponse(ads []types.AdResponse, totalCount int64, pagination types.PaginationParams, filters *types.FilterParams) types.PaginatedResponse {
	pagination.CalculateOffset()

	totalPages := int((totalCount + int64(pagination.PageSize) - 1) / int64(pagination.PageSize))

	paginationInfo := types.PaginationInfo{
		Page:        pagination.Page,
		PageSize:    pagination.PageSize,
		TotalItems:  totalCount,
		TotalPages:  totalPages,
		HasNext:     pagination.Page < totalPages,
		HasPrevious: pagination.Page > 1,
	}

	if paginationInfo.HasNext {
		nextPage := pagination.Page + 1
		paginationInfo.NextPage = &nextPage
	}

	if paginationInfo.HasPrevious {
		previousPage := pagination.Page - 1
		paginationInfo.PreviousPage = &previousPage
	}

	// Вычисляем статистику по текущим результатам
	var stats *types.ResponseStats
	if len(ads) > 0 {
		stats = h.calculateResponseStats(ads)
	}

	return types.PaginatedResponse{
		Data:       ads,
		Pagination: paginationInfo,
		Filters:    filters,
		Stats:      stats,
	}
}

// calculateResponseStats вычисляет статистику по результатам
func (h *Handler) calculateResponseStats(ads []types.AdResponse) *types.ResponseStats {
	if len(ads) == 0 {
		return nil
	}

	var totalPrice, totalSquare int
	minPrice, maxPrice := ads[0].Price, ads[0].Price
	minSquare, maxSquare := ads[0].Square, ads[0].Square
	var totalPricePerSquare float64
	validPricePerSquareCount := 0

	for _, ad := range ads {
		totalPrice += ad.Price
		totalSquare += ad.Square

		if ad.Price < minPrice {
			minPrice = ad.Price
		}
		if ad.Price > maxPrice {
			maxPrice = ad.Price
		}

		if ad.Square < minSquare {
			minSquare = ad.Square
		}
		if ad.Square > maxSquare {
			maxSquare = ad.Square
		}

		if ad.PricePerSquare != nil {
			totalPricePerSquare += *ad.PricePerSquare
			validPricePerSquareCount++
		}
	}

	avgPricePerSquare := 0.0
	if validPricePerSquareCount > 0 {
		avgPricePerSquare = totalPricePerSquare / float64(validPricePerSquareCount)
	}

	return &types.ResponseStats{
		Count:                 len(ads),
		AveragePrice:          float64(totalPrice) / float64(len(ads)),
		MinPrice:              minPrice,
		MaxPrice:              maxPrice,
		AverageSquare:         float64(totalSquare) / float64(len(ads)),
		MinSquare:             minSquare,
		MaxSquare:             maxSquare,
		AveragePricePerSquare: avgPricePerSquare,
	}
}

// writeJSONResponse отправляет JSON ответ
func (h *Handler) writeJSONResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}

// writeErrorResponse отправляет ответ с ошибкой
func (h *Handler) writeErrorResponse(w http.ResponseWriter, status int, error, message string) {
	response := types.ErrorResponse{
		Error:   error,
		Message: message,
		Code:    status,
	}

	h.writeJSONResponse(w, status, response)
}

// getCurrentTimestamp возвращает текущий timestamp
func getCurrentTimestamp() int64 {
	return 1704067200 // 2024-01-01 00:00:00 UTC (заглушка)
}

// stringPtr возвращает указатель на строку
func stringPtr(s string) *string {
	return &s
}

// Middleware для логирования запросов
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := getCurrentTimestamp()

		// Логируем запрос
		fmt.Printf("[%s] %s %s\n",
			"INFO", // уровень лога
			r.Method,
			r.URL.Path,
		)

		// Выполняем запрос
		next.ServeHTTP(w, r)

		// Логируем время выполнения
		duration := getCurrentTimestamp() - start
		fmt.Printf("[%s] Request completed in %dms\n", "INFO", duration)
	})
}

// Middleware для CORS
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
