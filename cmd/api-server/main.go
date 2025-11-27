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

	// Загружаем конфигурацию
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if !cfg.UseDatabase {
		log.Fatal("Database must be enabled to run API server. Set 'use_database: true' in config.")
	}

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

	// Создаем обработчик API
	handler := api.NewHandler(db, cfg.APIServer.APIKey, cfg.APIServer.JWTSecret)

	// Настраиваем маршруты
	router := handler.SetupRoutes()

	// Добавляем middleware для логирования
	router.Use(api.LoggingMiddleware)

	// Настраиваем CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // В продакшене укажите конкретные домены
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

	// Добавляем статические маршруты
	addStaticRoutes(router)

	// Применяем CORS middleware
	corsHandler := c.Handler(router)

	// Создаем HTTP сервер
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", *host, *port),
		Handler:      corsHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Запускаем сервер в горутине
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

	// Ожидаем сигнал завершения
	waitForShutdown(server)
}

// addStaticRoutes добавляет статические маршруты
func addStaticRoutes(router *mux.Router) {
	// Главная страница с информацией об API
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
        <p>REST API для получения данных об объявлениях аренды недвижимости</p>

        <div class="stats">
            <div class="stat-card">
                <h3>📖 Документация</h3>
                <a href="/api/v1/docs" class="link">API Docs</a>
            </div>
            <div class="stat-card">
                <h3>💚 Статус</h3>
                <a href="/api/v1/health" class="link">Health Check</a>
            </div>
            <div class="stat-card">
                <h3>📊 Статистика</h3>
                <a href="/api/v1/stats" class="link">Database Stats</a>
            </div>
        </div>

        <h2>📍 Основные эндпоинты</h2>

        <div class="endpoint">
            <div><span class="method">GET</span> <code>/api/v1/ads</code></div>
            <p>Получить список объявлений с фильтрацией и пагинацией</p>
            <p><strong>Примеры:</strong></p>
            <ul>
                <li><a href="/api/v1/ads" class="link">/api/v1/ads</a> - все объявления</li>
                <li><a href="/api/v1/ads?min_price=500&max_price=1000" class="link">/api/v1/ads?min_price=500&max_price=1000</a> - цена от 500 до 1000</li>
                <li><a href="/api/v1/ads?city=Батуми&sort_by=price" class="link">/api/v1/ads?city=Батуми&sort_by=price</a> - квартиры в Батуми, сортировка по цене</li>
            </ul>
        </div>

        <div class="endpoint">
            <div><span class="method">GET</span> <code>/api/v1/ads/search</code></div>
            <p>Поиск объявлений по тексту</p>
            <p><strong>Пример:</strong> <a href="/api/v1/ads/search?q=центр" class="link">/api/v1/ads/search?q=центр</a></p>
        </div>

        <div class="endpoint">
            <div><span class="method">GET</span> <code>/api/v1/ads/{id}</code></div>
            <p>Получить конкретное объявление по ID</p>
        </div>

        <h2>🔧 Параметры фильтрации</h2>
        <ul>
            <li><code>min_price, max_price</code> - диапазон цен</li>
            <li><code>min_square, max_square</code> - диапазон площади</li>
            <li><code>min_floor, max_floor</code> - диапазон этажей</li>
            <li><code>search</code> - поиск по тексту в названии и адресе</li>
            <li><code>city</code> - фильтр по городу</li>
            <li><code>sort_by</code> - сортировка (price, square, floor, updated, created_at)</li>
            <li><code>sort_order</code> - порядок сортировки (asc, desc)</li>
            <li><code>page, page_size</code> - пагинация</li>
        </ul>

        <h2>📝 Формат ответа</h2>
        <p>Все ответы возвращаются в формате JSON. Список объявлений включает информацию о пагинации и статистику.</p>

        <p><strong>Версия API:</strong> v1.0.0</p>
        <p><strong>Документация:</strong> <a href="/api/v1/docs" class="link">Подробная документация</a></p>
    </div>
</body>
</html>`

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(html))
	}).Methods("GET")

	// Favicon (чтобы избежать 404 ошибок)
	router.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}).Methods("GET")
}

// waitForShutdown ожидает сигнал завершения и gracefully останавливает сервер
func waitForShutdown(server *http.Server) {
	// Создаем канал для получения сигналов ОС
	sigChan := make(chan os.Signal, 1)

	// Регистрируем канал для получения SIGINT и SIGTERM
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Блокируемся до получения сигнала
	sig := <-sigChan
	log.Printf("Received signal: %v. Starting graceful shutdown...", sig)

	// Создаем контекст с таймаутом для graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Пытаемся gracefully остановить сервер
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Failed to gracefully shutdown server: %v", err)

		// Если graceful shutdown не удался, принудительно закрываем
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
