# rental-ad-parser

Парсер объявлений о сдаче недвижимости в аренду с поддержкой сохранения в базу данных.

## Возможности

- Парсинг объявлений с сайтов myhome.ge, ss.ge, avito
- Многопоточная обработка страниц
- Сохранение результатов в CSV файл
- **Сохранение результатов в базу данных (SQLite/PostgreSQL)**
- Дедупликация объявлений по ссылке
- Утилиты для управления базой данных
- Настраиваемая конфигурация

## Установка

```bash
git clone https://github.com/merlex/rental-ad-parser
cd rental-ad-parser
go mod tidy
```

## Быстрый старт

### 1. Настройка конфигурации

Скопируйте и отредактируйте файл конфигурации:

```bash
cp config.yaml my-config.yaml
```

Основные настройки в `config.yaml`:

```yaml
# URL для парсинга
urls:
  - "https://www.myhome.ge/ru/s/..."
  - "https://home.ss.ge/ru/..."

# Количество страниц для обработки
pages: 20

# Файл для экспорта в CSV (опционально)
output_file: "apartments.csv"

# Настройки базы данных
use_database: true
database:
  driver: "sqlite3"  # "sqlite3" или "postgres"
  database: "rental_ads.db"
```

### 2. Запуск парсера

```bash
# Использует config.yaml
go run ./cmd/parser

# Или с другим конфигом
go run ./cmd/parser -config=my-config.yaml
```

### 3. Просмотр результатов

```bash
# Статистика по базе данных
go run ./cmd/dbutil -action=stats

# Список всех объявлений
go run ./cmd/dbutil -action=list

# Экспорт в CSV
go run ./cmd/dbutil -action=export-csv -output=export.csv
```

## Структура проекта

```
├── cmd/
│   ├── parser/          # Основное приложение парсера
│   ├── dbutil/          # Утилита управления БД
│   └── test-db/         # Тестовый пример работы с БД
├── internal/
│   ├── config/          # Загрузка конфигурации
│   ├── fetcher/         # HTTP клиент
│   ├── model/           # Модели данных
│   ├── parser/          # Парсеры для разных сайтов
│   └── storage/         # Работа с хранилищем (CSV, БД)
├── config.yaml          # Пример конфигурации
└── DATABASE.md          # Подробная документация по БД
```

## База данных

Поддерживаются SQLite и PostgreSQL. Подробности в [DATABASE.md](DATABASE.md).

### SQLite (рекомендуется)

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

## Использование

### Парсинг с сохранением в БД

```bash
go run ./cmd/parser
```

### Управление базой данных

```bash
# Показать статистику
go run ./cmd/dbutil -action=stats

# Показать все объявления
go run ./cmd/dbutil -action=list

# Экспорт в CSV
go run ./cmd/dbutil -action=export-csv -output=export.csv
```

### Программное использование

```go
package main

import (
    "github.com/merlex/rental-ad-parser/internal/model"
    "github.com/merlex/rental-ad-parser/internal/storage"
)

func main() {
    // Подключение к БД
    config := storage.DBConfig{
        Driver:   "sqlite3",
        Database: "rental_ads.db",
    }
    
    db, err := storage.NewDatabase(config)
    if err != nil {
        panic(err)
    }
    defer db.Close()
    
    // Получение всех объявлений
    ads, err := db.GetAllAds()
    if err != nil {
        panic(err)
    }
    
    // Поиск по ссылке
    ad, err := db.GetAdByLink("https://example.com/ad1")
    if err != nil {
        panic(err)
    }
}
```

## Тестирование

```bash
# Запуск всех тестов
go test ./...

# Тесты работы с БД
go test ./internal/storage -v

# Пример работы с БД
go run ./cmd/test-db
```

## Модель данных

```go
type Ad struct {
    Link    string // Ссылка на объявление
    Title   string // Заголовок объявления
    Address string // Адрес
    Price   int    // Цена
    Square  int    // Площадь
    Floor   int    // Этаж
    Updated string // Дата обновления
}
```

## Поддерживаемые сайты

- **myhome.ge** - парсинг объявлений о сдаче квартир
- **ss.ge** - парсинг объявлений о недвижимости
- **avito** - базовая поддержка (требует доработки)

## Конфигурация

Полный пример `config.yaml`:

```yaml
# URL для парсинга
urls:
  - "https://www.myhome.ge/ru/s/qiravdeba-bina-Batumshi/..."
  - "https://home.ss.ge/ru/недвижимость/..."

# Количество страниц
pages: 20

# Файл для экспорта в CSV (если нужен)
output_file: "apartments.csv"

# Таймаут запросов (секунды)
request_timeout: 30

# User-Agent для запросов
user_agent: "Mozilla/5.0 ..."

# Настройки базы данных
use_database: true
database:
  driver: "sqlite3"
  host: "localhost"      # для PostgreSQL
  port: 5432            # для PostgreSQL
  user: "user"          # для PostgreSQL
  password: "password"   # для PostgreSQL
  database: "rental_ads.db"
  sslmode: "disable"    # для PostgreSQL
```

## Производительность

- **SQLite**: подходит для до 100,000 объявлений
- **PostgreSQL**: для больших объемов и высокой нагрузки
- **Многопоточность**: параллельная обработка страниц
- **Дедупликация**: автоматическое избежание дублей по ссылке

## Лицензия

MIT License - см. [LICENSE](LICENSE)

## Вклад в проект

1. Fork проекта
2. Создайте feature branch (`git checkout -b feature/amazing-feature`)
3. Commit изменения (`git commit -m 'Add amazing feature'`)
4. Push в branch (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

## TODO

- [ ] Поддержка новых сайтов
- [ ] Веб-интерфейс для просмотра данных
- [ ] API для доступа к данным
- [ ] Автоматические миграции БД
- [ ] Docker контейнер
- [ ] Мониторинг и алерты