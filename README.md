# Rental Ad Parser

A parser for real estate rental advertisements with support for saving to a database.

## Features

- Parsing ads from myhome.ge, ss.ge, and avito
- Multithreaded page processing
- Saving results to a CSV file
- **Saving results to a database (SQLite/PostgreSQL)**
- Deduplication of ads by link
- Database management utilities
- Configurable settings

## Installation

```bash
git clone https://github.com/merlex/rental-ad-parser
cd rental-ad-parser
go mod tidy
```

## Quick Start

### 1. Configuration

Copy and edit the configuration file:

```bash
cp config.yaml my-config.yaml
```

Main settings in `config.yaml`:

```yaml
# URLs for parsing
urls:
  - "https://www.myhome.ge/en/s/..."
  - "https://home.ss.ge/en/..."

# Number of pages to process
pages: 20

# File for CSV export (optional)
output_file: "apartments.csv"

# Database settings
use_database: true
database:
  driver: "sqlite3"  # "sqlite3" or "postgres"
  database: "rental_ads.db"
```

### 2. Running the Parser

```bash
# Uses config.yaml
go run ./cmd/parser

# Or with a different config
go run ./cmd/parser -config=my-config.yaml
```

### 3. Viewing Results

```bash
# Database statistics
go run ./cmd/dbutil -action=stats

# List all ads
go run ./cmd/dbutil -action=list

# Export to CSV
go run ./cmd/dbutil -action=export-csv -output=export.csv
```

## Project Structure

```
├── cmd/
│   ├── parser/          # Main parser application
│   ├── dbutil/          # Database management utility
│   └── test-db/         # Test example for database interaction
├── internal/
│   ├── config/          # Configuration loading
│   ├── fetcher/         # HTTP client
│   ├── model/           # Data models
│   ├── parser/          # Parsers for different websites
│   └── storage/         # Storage operations (CSV, DB)
├── config.yaml          # Example configuration
└── DATABASE.md          # Detailed database documentation
```

## Database

Supports SQLite and PostgreSQL. Details in [DATABASE.md](DATABASE.md).

### SQLite (recommended)

```yaml
use_database: true
database:
  driver: "sqlite3"
  database: "rental_ads.db"
```

### PostgreSQL

```yaml
use_database: true
database:
  driver: "postgres"
  host: "localhost"
  port: 5432
  user: "username"
  password: "password"
  database: "rental_ads"
  sslmode: "disable"
```

## REST API

The server provides a REST API for working with ads. The API is available at `http://localhost:8080/api/v1`.

### Starting the API Server

```bash
# Start the API server
make api-server

# Or directly
go run ./cmd/api-server
```

### Available Endpoints

#### Get a list of ads
```
GET /api/v1/ads
```

Request parameters:
- `page` - page number (default 1)
- `page_size` - number of records per page (default 20)
- `min_price` - minimum price
- `max_price` - maximum price
- `min_square` - minimum square footage
- `max_square` - maximum square footage
- `rooms` - number of rooms (multiple can be specified, comma-separated)
- `source` - ad source (myhome, ss, avito)
- `sort_by` - sorting field (price, square, created_at)
- `sort_order` - sorting order (asc, desc)

Example response:
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": 1,
        "title": "2-room apartment",
        "price": 1200,
        "square": 65,
        "rooms": 2,
        "address": "Tbilisi, Vake",
        "source": "myhome",
        "link": "https://www.myhome.ge/en/...",
        "created_at": "2025-07-25T10:00:00Z"
      }
    ],
    "pagination": {
      "current_page": 1,
      "page_size": 20,
      "total_items": 1,
      "total_pages": 1
    },
    "stats": {
      "count": 1,
      "min_price": 1200,
      "max_price": 1200,
      "avg_price": 1200,
      "min_square": 65,
      "max_square": 65,
      "avg_square": 65
    }
  },
  "timestamp": 1688203200
}
```

#### Get an ad by ID
```
GET /api/v1/ads/{id}
```

#### Search for ads
```
GET /api/v1/ads/search
POST /api/v1/ads/search
```

Supports the same parameters as `GET /api/v1/ads`, but allows passing JSON in the request body.

#### Get statistics
```
GET /api/v1/stats
```

Returns general statistics for all ads in the database.

#### Health check
```
GET /api/v1/health
```

Returns the API's operational status.

#### API Documentation
```
GET /api/v1/docs
```

Returns API documentation in OpenAPI format.

### Authentication

API access is protected by a key. Pass your key in the `X-API-Key` header.

```bash
curl -H "X-API-Key: your-secret-api-key" http://localhost:8080/api/v1/ads
```

### Error Handling

In case of an error, the API returns JSON in the following format:
```json
{
  "success": false,
  "error": {
    "code": "error_code",
    "message": "Error description"
  },
  "timestamp": 1688203200
}
```

## Usage

### Parsing with database saving

```bash
go run ./cmd/parser
```

### Database Management

```bash
# Show statistics
go run ./cmd/dbutil -action=stats

# Show all ads
go run ./cmd/dbutil -action=list

# Export to CSV
go run ./cmd/dbutil -action=export-csv -output=export.csv
```

### Programmatic Usage

```go
package main

import (
    "github.com/merlex/rental-ad-parser/internal/model"
    "github.com/merlex/rental-ad-parser/internal/storage"
)

func main() {
    // Connect to the DB
    config := storage.DBConfig{
        Driver:   "sqlite3",
        Database: "rental_ads.db",
    }
    
    db, err := storage.NewDatabase(config)
    if err != nil {
        panic(err)
    }
    defer db.Close()
    
    // Get all ads
    ads, err := db.GetAllAds()
    if err != nil {
        panic(err)
    }
    
    // Search by link
    ad, err := db.GetAdByLink("https://example.com/ad1")
    if err != nil {
        panic(err)
    }
}
```

## Testing

```bash
# Run all tests
go test ./...

# Tests for database interaction
go test ./internal/storage -v

# Example of database interaction
go run ./cmd/test-db
```

## Data Model

```go
type Ad struct {
    Link    string // Link to the ad
    Title   string // Ad title
    Address string // Address
    Price   int    // Price
    Square  int    // Square footage
    Floor   int    // Floor
    Updated string // Last updated date
}
```

## Supported Websites

- **myhome.ge** - parsing apartment rental ads
- **ss.ge** - parsing real estate ads
- **avito** - basic support (requires improvement)

## Configuration

Full `config.yaml` example:

```yaml
# URLs for parsing
urls:
  - "https://www.myhome.ge/en/s/rent-apartment-Batumi/..."
  - "https://home.ss.ge/en/real-estate/..."

# Number of pages
pages: 20

# File for CSV export (if needed)
output_file: "apartments.csv"

# Request timeout (seconds)
request_timeout: 30

# User-Agent for requests
user_agent: "Mozilla/5.0 ..."

# Database settings
use_database: true
database:
  driver: "sqlite3"
  host: "localhost"      # for PostgreSQL
  port: 5432            # for PostgreSQL
  user: "user"          # for PostgreSQL
  password: "password"   # for PostgreSQL
  database: "rental_ads.db"
  sslmode: "disable"    # for PostgreSQL
```

## Performance

- **SQLite**: suitable for up to 100,000 ads
- **PostgreSQL**: for large volumes and high load
- **Multithreading**: parallel page processing
- **Deduplication**: automatic avoidance of duplicates by link

## License

MIT License - see [LICENSE](LICENSE)

## Contributing

1. Fork the project
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## TODO

- [ ] Support for new websites
- [ ] Web interface for data viewing
- [x] API for data access
- [ ] Automatic DB migrations
- [x] Docker container
- [ ] Monitoring and alerts

## Docker

Проект можно запустить с помощью Docker и Docker Compose.

### Быстрый старт с Docker

1.  **Сборка и запуск контейнеров**:

    ```bash
    docker-compose up --build
    ```

    Эта команда соберет образ для `api-server`, запустит контейнеры `api-server` и `postgres`, и подключит их к одной сети.

2.  **Проверка работы**:

    -   API сервер будет доступен по адресу `http://localhost:8080`.
    -   База данных PostgreSQL будет доступна по порту `5432`.

3.  **Остановка контейнеров**:

    ```bash
    docker-compose down
    ```

### Конфигурация

Конфигурация для Docker Compose находится в файле `docker-compose.yml`. Переменные окружения для подключения к базе данных передаются в `api-server` из этого файла.
