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

// Handler handles HTTP requests for the API.
// It holds the database connection, API key, and JWT secret.
type Handler struct {
	db        storage.Database
	apiKey    string
	jwtSecret string
}

// NewHandler creates a new API handler.
// It takes a database connection, an API key for authentication, and a JWT secret.
//
// Parameters:
//   - db: The database interface for data access.
//   - apiKey: The secret key for API authentication.
//   - jwtSecret: The secret key for generating and validating JWT tokens.
//
// Returns:
//   - A pointer to the newly created Handler.
func NewHandler(db storage.Database, apiKey string, jwtSecret string) *Handler {
	return &Handler{db: db, apiKey: apiKey, jwtSecret: jwtSecret}
}

// SetupRoutes configures the API routes and returns the router.
// It defines public and private endpoints, and sets up authentication middleware.
//
// Returns:
//   - A pointer to the configured mux.Router.
func (h *Handler) SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	// API v1
	api := r.PathPrefix("/api/v1").Subrouter()

	// Public routes
	api.HandleFunc("/health", h.Health).Methods("GET")
	api.HandleFunc("/docs", h.GetDocs).Methods("GET")
	api.HandleFunc("/login", h.Login).Methods("POST")

	// Private routes
	privateAPI := api.PathPrefix("").Subrouter()
	privateAPI.Use(h.AuthenticationMiddleware)

	privateAPI.HandleFunc("/ads", h.GetAds).Methods("GET")
	privateAPI.HandleFunc("/ads/{id:[0-9]+}", h.GetAdByID).Methods("GET")
	privateAPI.HandleFunc("/ads/search", h.SearchAds).Methods("GET", "POST")
	privateAPI.HandleFunc("/stats", h.GetStats).Methods("GET")

	return r
}

// AuthenticationMiddleware checks for a valid API key or JWT token.
// It's a middleware that protects private routes.
//
// Parameters:
//   - next: The next http.Handler in the chain.
//
// Returns:
//   - An http.Handler that performs the authentication check.
func (h *Handler) AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check for JWT token
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			if token, err := auth.ValidateJWT(tokenString, h.jwtSecret); err == nil && token.Valid {
				next.ServeHTTP(w, r)
				return
			}
		}

		// Check for API key
		clientKey := r.Header.Get("X-API-Key")
		if h.apiKey != "" && clientKey == h.apiKey {
			next.ServeHTTP(w, r)
			return
		}

		h.writeErrorResponse(w, http.StatusUnauthorized, "Unauthorized", "Invalid or missing API key or JWT token")
	})
}

// Login authenticates a user and returns a JWT token.
// It expects a JSON body with "username" and "password".
//
// Parameters:
//   - w: The http.ResponseWriter to write the response to.
//   - r: The *http.Request containing the request details.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid request", "Invalid JSON")
		return
	}

	// TODO: Replace with database-driven authentication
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

// GetAds returns a paginated and filtered list of rental ads.
// It parses filter and pagination parameters from the request URL.
//
// Parameters:
//   - w: The http.ResponseWriter to write the response to.
//   - r: The *http.Request containing the request details.
func (h *Handler) GetAds(w http.ResponseWriter, r *http.Request) {
	// Parse request parameters
	filters, err := h.parseFilters(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid filters", err.Error())
		return
	}

	pagination := h.parsePagination(r)

	// Validate filters
	if err := filters.Validate(); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid filters", err.Error())
		return
	}

	// Fetch data from the database
	ads, totalCount, err := h.db.GetAdsWithFilters(filters, pagination)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Database error", err.Error())
		return
	}

	// Build and send the response
	response := h.buildPaginatedResponse(ads, totalCount, pagination, &filters)
	h.writeJSONResponse(w, http.StatusOK, response)
}

// GetAdByID returns a single rental ad by its ID.
// The ID is extracted from the URL path.
//
// Parameters:
//   - w: The http.ResponseWriter to write the response to.
//   - r: The *http.Request containing the request details.
func (h *Handler) GetAdByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid ID", "ID must be a number")
		return
	}

	// Fetch the ad by ID
	filters := types.FilterParams{
		SortBy: stringPtr("id"),
	}
	pagination := types.PaginationParams{Page: 1, PageSize: 1}

	ads, _, err := h.db.GetAdsWithFilters(filters, pagination)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Database error", err.Error())
		return
	}

	// Find the specific ad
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

// SearchAds performs a search for rental ads.
// It supports both GET requests with URL parameters and POST requests with a JSON body.
//
// Parameters:
//   - w: The http.ResponseWriter to write the response to.
//   - r: The *http.Request containing the request details.
func (h *Handler) SearchAds(w http.ResponseWriter, r *http.Request) {
	var query string
	var filters types.FilterParams
	var pagination types.PaginationParams

	if r.Method == "POST" {
		// POST request with JSON body
		var searchReq types.SearchRequest
		if err := json.NewDecoder(r.Body).Decode(&searchReq); err != nil {
			h.writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON", err.Error())
			return
		}

		query = searchReq.Query
		filters = searchReq.Filters
		pagination = searchReq.Pagination
	} else {
		// GET request with query parameters
		query = r.URL.Query().Get("q")
		var err error
		filters, err = h.parseFilters(r)
		if err != nil {
			h.writeErrorResponse(w, http.StatusBadRequest, "Invalid filters", err.Error())
			return
		}
		if query != "" {
			filters.Search = &query
		}
		pagination = h.parsePagination(r)
	}

	// Validate filters
	if err := filters.Validate(); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid filters", err.Error())
		return
	}

	// Perform the search
	ads, totalCount, err := h.db.SearchAds(query, filters, pagination)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Database error", err.Error())
		return
	}

	// Build and send the response
	response := h.buildPaginatedResponse(ads, totalCount, pagination, &filters)
	h.writeJSONResponse(w, http.StatusOK, response)
}

// GetStats returns database statistics.
//
// Parameters:
//   - w: The http.ResponseWriter to write the response to.
//   - r: The *http.Request containing the request details.
func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.db.GetStats()
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, "Database error", err.Error())
		return
	}

	h.writeJSONResponse(w, http.StatusOK, stats)
}

// Health performs a health check of the API.
// It returns a "healthy" status along with a timestamp and version.
//
// Parameters:
//   - w: The http.ResponseWriter to write the response to.
//   - r: The *http.Request containing the request details.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": fmt.Sprintf("%d", getCurrentTimestamp()),
		"version":   "1.0.0",
	}

	h.writeJSONResponse(w, http.StatusOK, health)
}

// GetDocs returns the API documentation.
// It provides information about available endpoints and parameters.
//
// Parameters:
//   - w: The http.ResponseWriter to write the response to.
//   - r: The *http.Request containing the request details.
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

// parseFilters parses filter parameters from an HTTP request.
func (h *Handler) parseFilters(r *http.Request) (types.FilterParams, error) {
	filters := DefaultFilters()
	query := r.URL.Query()

	// Price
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

	// Square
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

	// Floor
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

	// Search
	if search := query.Get("search"); search != "" {
		filters.Search = &search
	}

	// City
	if city := query.Get("city"); city != "" {
		filters.City = &city
	}

	// Dates
	if updatedAfter := query.Get("updated_after"); updatedAfter != "" {
		filters.UpdatedAfter = &updatedAfter
	}

	if updatedBefore := query.Get("updated_before"); updatedBefore != "" {
		filters.UpdatedBefore = &updatedBefore
	}

	// Sorting
	if sortBy := query.Get("sort_by"); sortBy != "" {
		filters.SortBy = &sortBy
	}

	if sortOrder := query.Get("sort_order"); sortOrder != "" {
		filters.SortOrder = &sortOrder
	}

	return filters, nil
}

// parsePagination parses pagination parameters from an HTTP request.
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

// buildPaginatedResponse builds a paginated response structure.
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

	// Calculate statistics for the current results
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

// calculateResponseStats calculates statistics for a slice of ads.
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

// writeJSONResponse sends a JSON response.
func (h *Handler) writeJSONResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}

// writeErrorResponse sends an error response.
func (h *Handler) writeErrorResponse(w http.ResponseWriter, status int, error, message string) {
	response := types.ErrorResponse{
		Error:   error,
		Message: message,
		Code:    status,
	}

	h.writeJSONResponse(w, status, response)
}

// getCurrentTimestamp returns the current timestamp.
func getCurrentTimestamp() int64 {
	return 1704067200 // Placeholder: 2024-01-01 00:00:00 UTC
}

// stringPtr returns a pointer to a string.
func stringPtr(s string) *string {
	return &s
}

// LoggingMiddleware logs incoming HTTP requests.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := getCurrentTimestamp()

		// Log the request
		fmt.Printf("[%s] %s %s\n",
			"INFO", // Log level
			r.Method,
			r.URL.Path,
		)

		// Serve the request
		next.ServeHTTP(w, r)

		// Log the execution time
		duration := getCurrentTimestamp() - start
		fmt.Printf("[%s] Request completed in %dms\n", "INFO", duration)
	})
}

// CORSMiddleware adds CORS headers to the response.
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
