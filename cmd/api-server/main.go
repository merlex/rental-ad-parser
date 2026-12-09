package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/merlex/rental-ad-parser/internal/api"
	"github.com/merlex/rental-ad-parser/internal/config"
	"github.com/merlex/rental-ad-parser/internal/storage"
	"github.com/rs/cors"
)

// main is the entry point for the API server.
// It initializes the configuration, database connection, and HTTP server.
func main() {
	var (
		configPath = flag.String("config", "config.yaml", "Path to config file")
		port       = flag.String("port", "8080", "Port to run server on")
		host       = flag.String("host", "0.0.0.0", "Host to bind server to")
	)
	flag.Parse()

	log.Printf("Starting Rental Ad Parser API Server...")
	log.Printf("Config file: %s", *configPath)
	log.Printf("Server will run on %s:%s", *host, *port)

	// Load configuration
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if !cfg.UseDatabase {
		log.Fatal("Database must be enabled to run API server. Set 'use_database: true' in config.")
	}

	// Connect to the database
	// Переопределяем конфигурацию из переменных окружения (для Docker)
	overrideConfigWithEnv(cfg)

	// Подключаемся к базе данных
	log.Printf("Connecting to %s database...", cfg.Database.Driver)
	db, err := storage.NewDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("Database connected successfully!")

	// Create API handler
	handler := api.NewHandler(db, cfg.APIServer.APIKey, cfg.APIServer.JWTSecret)

	// Set up routes
	router := handler.SetupRoutes()

	// Add logging middleware
	router.Use(api.LoggingMiddleware)

	// Configure CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // Use specific domains in production
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			"X-CSRF-Token",
		},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	})

	// Add static routes
	addStaticRoutes(router)

	// Apply CORS middleware
	corsHandler := c.Handler(router)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", *host, *port),
		Handler:      corsHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start the server in a goroutine
	go func() {
		log.Printf("🚀 API Server started on http://%s:%s", *host, *port)
		log.Printf("📖 API Documentation: http://%s:%s/api/v1/docs", *host, *port)
		log.Printf("💚 Health Check: http://%s:%s/api/v1/health", *host, *port)
		log.Printf("📊 Statistics: http://%s:%s/api/v1/stats", *host, *port)
		log.Printf("🏠 Ads Endpoint: http://%s:%s/api/v1/ads", *host, *port)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for a shutdown signal
	waitForShutdown(server)
}

// addStaticRoutes adds static routes to the router.
// This includes the main page with API information and a favicon handler.
func addStaticRoutes(router *mux.Router) {
	// Main page with API information
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		html := `
<!DOCTYPE html>
<html>
<head>
    <title>Rental Ad Parser API</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; background-color: #f5f5f5; }
        .container { max-width: 800px; margin: 0 auto; background: white; padding: 30px; border-radius: 10px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); }
        h1 { color: #333; border-bottom: 2px solid #007cba; padding-bottom: 10px; }
        h2 { color: #555; margin-top: 30px; }
        .endpoint { background: #f8f9fa; padding: 15px; border-radius: 5px; margin: 10px 0; border-left: 4px solid #007cba; }
        .method { font-weight: bold; color: #007cba; }
        code { background: #e9ecef; padding: 2px 6px; border-radius: 3px; font-family: 'Courier New', monospace; }
        .link { color: #007cba; text-decoration: none; }
        .link:hover { text-decoration: underline; }
        .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 15px; margin: 20px 0; }
        .stat-card { background: #e3f2fd; padding: 15px; border-radius: 5px; text-align: center; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🏠 Rental Ad Parser API</h1>
        <p>REST API for retrieving data about rental advertisements</p>

        <div class="stats">
            <div class="stat-card">
                <h3>📖 Documentation</h3>
                <a href="/api/v1/docs" class="link">API Docs</a>
            </div>
            <div class="stat-card">
                <h3>💚 Status</h3>
                <a href="/api/v1/health" class="link">Health Check</a>
            </div>
            <div class="stat-card">
                <h3>📊 Statistics</h3>
                <a href="/api/v1/stats" class="link">Database Stats</a>
            </div>
        </div>

        <h2>📍 Main Endpoints</h2>

        <div class="endpoint">
            <div><span class="method">GET</span> <code>/api/v1/ads</code></div>
            <p>Get a list of ads with filtering and pagination</p>
            <p><strong>Examples:</strong></p>
            <ul>
                <li><a href="/api/v1/ads" class="link">/api/v1/ads</a> - all ads</li>
                <li><a href="/api/v1/ads?min_price=500&max_price=1000" class="link">/api/v1/ads?min_price=500&max_price=1000</a> - price from 500 to 1000</li>
                <li><a href="/api/v1/ads?city=Batumi&sort_by=price" class="link">/api/v1/ads?city=Batumi&sort_by=price</a> - apartments in Batumi, sorted by price</li>
            </ul>
        </div>

        <div class="endpoint">
            <div><span class="method">GET</span> <code>/api/v1/ads/search</code></div>
            <p>Search for ads by text</p>
            <p><strong>Example:</strong> <a href="/api/v1/ads/search?q=center" class="link">/api/v1/ads/search?q=center</a></p>
        </div>

        <div class="endpoint">
            <div><span class="method">GET</span> <code>/api/v1/ads/{id}</code></div>
            <p>Get a specific ad by ID</p>
        </div>

        <h2>🔧 Filter Parameters</h2>
        <ul>
            <li><code>min_price, max_price</code> - price range</li>
            <li><code>min_square, max_square</code> - square footage range</li>
            <li><code>min_floor, max_floor</code> - floor range</li>
            <li><code>search</code> - text search in title and address</li>
            <li><code>city</code> - filter by city</li>
            <li><code>sort_by</code> - sorting (price, square, floor, updated, created_at)</li>
            <li><code>sort_order</code> - sort order (asc, desc)</li>
            <li><code>page, page_size</code> - pagination</li>
        </ul>

        <h2>📝 Response Format</h2>
        <p>All responses are returned in JSON format. The list of ads includes pagination information and statistics.</p>

        <p><strong>API Version:</strong> v1.0.0</p>
        <p><strong>Documentation:</strong> <a href="/api/v1/docs" class="link">Detailed Documentation</a></p>
    </div>
</body>
</html>`

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(html))
	}).Methods("GET")

	// Favicon (to avoid 404 errors)
	router.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}).Methods("GET")
}

// waitForShutdown waits for a shutdown signal and gracefully stops the server.
func waitForShutdown(server *http.Server) {
	// Create a channel to receive OS signals
	sigChan := make(chan os.Signal, 1)

	// Register the channel to receive SIGINT and SIGTERM
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Block until a signal is received
	sig := <-sigChan
	log.Printf("Received signal: %v. Starting graceful shutdown...", sig)

	// Create a context with a timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt to gracefully shut down the server
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Failed to gracefully shutdown server: %v", err)

		// If graceful shutdown fails, force close the server
		if err := server.Close(); err != nil {
			log.Printf("Failed to close server: %v", err)
		}
	}

	log.Println("✅ Server stopped successfully")
}

// overrideConfigWithEnv переопределяет конфигурацию базы данных значениями из переменных окружения.
func overrideConfigWithEnv(cfg *config.Config) {
	if host := os.Getenv("DB_HOST"); host != "" {
		cfg.Database.Host = host
	}
	if portStr := os.Getenv("DB_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			cfg.Database.Port = port
		}
	}
	if user := os.Getenv("DB_USER"); user != "" {
		cfg.Database.User = user
	}
	if password := os.Getenv("DB_PASSWORD"); password != "" {
		cfg.Database.Password = password
	}
	if dbName := os.Getenv("DB_NAME"); dbName != "" {
		cfg.Database.Database = dbName
	}
}
