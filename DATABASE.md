# База данных для rental-ad-parser

Этот документ описывает работу с базой данных в rental-ad-parser для хранения объявлений о сдаче недвижимости.

## Возможности

- Поддержка SQLite и PostgreSQL
- Автоматическое создание таблиц
- Дедупликация объявлений по ссылке
- Обновление существующих объявлений
- Экспорт данных в CSV
- Статистика по объявлениям

## Настройка

### SQLite (рекомендуется для начала)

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
  user: "your_username"
  password: "your_password"
  database: "rental_ads"
  sslmode: "disable"
```

## Структура таблицы

```sql
CREATE TABLE rental_ads (
    id INTEGER/SERIAL PRIMARY KEY,
    link TEXT/VARCHAR(500) UNIQUE NOT NULL,
    title TEXT/VARCHAR(500) NOT NULL,
    address TEXT/VARCHAR(500) NOT NULL,
    price INTEGER NOT NULL,
    square INTEGER NOT NULL,
    floor INTEGER NOT NULL,
    updated TEXT/VARCHAR(100) NOT NULL,
    created_at DATETIME/TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME/TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Использование

### Запуск парсера с сохранением в БД

```bash
# Использует настройки из config.yaml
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

# Очистка базы данных (не реализовано)
go run ./cmd/dbutil -action=clear
```

### Использование другого конфига

```bash
go run ./cmd/dbutil -config=custom-config.yaml -action=stats
```

## Программное использование

```go
package main

import (
    "github.com/merlex/rental-ad-parser/internal/model"
    "github.com/merlex/rental-ad-parser/internal/storage"
)

func main() {
    // Конфигурация
    config := storage.DBConfig{
        Driver:   "sqlite3",
        Database: "my_ads.db",
    }

    // Подключение
    db, err := storage.NewDatabase(config)
    if err != nil {
        panic(err)
    }
    defer db.Close()

    // Сохранение объявлений
    ads := []model.Ad{
        {
            Link:    "https://example.com/ad1",
            Title:   "Квартира",
            Address: "Батуми",
            Price:   800,
            Square:  60,
            Floor:   5,
            Updated: "2024-01-01",
        },
    }

    err = db.SaveAds(ads)
    if err != nil {
        panic(err)
    }

    // Получение всех объявлений
    allAds, err := db.GetAllAds()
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

## Особенности работы

### Дедупликация

Объявления дедуплицируются по полю `link`. Если объявление с такой ссылкой уже существует, оно будет обновлено новыми данными.

### Обновление данных

При повторном сохранении объявления с существующей ссылкой:
- Все поля обновляются новыми значениями
- Поле `updated_at` устанавливается в текущее время
- Поле `created_at` остается неизменным

### Производительность

- SQLite: подходит для небольших объемов данных (до 100,000 объявлений)
- PostgreSQL: подходит для больших объемов и высокой нагрузки

## Миграции

При изменении структуры таблицы требуется ручная миграция данных. В будущих версиях планируется добавить автоматические миграции.

## Резервное копирование

### SQLite

```bash
# Создание резервной копии
cp rental_ads.db rental_ads_backup.db

# Восстановление
cp rental_ads_backup.db rental_ads.db
```

### PostgreSQL

```bash
# Создание резервной копии
pg_dump rental_ads > backup.sql

# Восстановление
psql rental_ads < backup.sql
```

## Мониторинг

### Статистика через dbutil

```bash
go run ./cmd/dbutil -action=stats
```

Показывает:
- Общее количество объявлений
- Статистику по ценам (среднее, минимум, максимум)
- Статистику по площади
- Распределение по ценовым диапазонам

### SQL запросы для мониторинга

```sql
-- Количество объявлений по дням
SELECT DATE(created_at) as date, COUNT(*) as count 
FROM rental_ads 
GROUP BY DATE(created_at) 
ORDER BY date DESC;

-- Средняя цена за м²
SELECT AVG(CAST(price AS FLOAT) / CAST(square AS FLOAT)) as avg_price_per_sqm 
FROM rental_ads 
WHERE square > 0;

-- Топ-10 самых дорогих объявлений
SELECT title, price, square, address 
FROM rental_ads 
ORDER BY price DESC 
LIMIT 10;
```

## Устранение неполадок

### Ошибка подключения к SQLite

- Проверьте права доступа к файлу базы данных
- Убедитесь, что директория существует

### Ошибка подключения к PostgreSQL

- Проверьте настройки подключения
- Убедитесь, что PostgreSQL запущен
- Проверьте права пользователя

### Ошибки при сохранении

- Проверьте уникальность ссылок
- Убедитесь, что все обязательные поля заполнены
- Проверьте размеры данных (длина строк)

## Планы развития

- [ ] Автоматические миграции
- [ ] Индексы для ускорения поиска
- [ ] Поддержка других СУБД (MySQL, MongoDB)
- [ ] API для внешнего доступа
- [ ] Веб-интерфейс для просмотра данных
- [ ] Настройка retention policy
- [ ] Метрики и алерты