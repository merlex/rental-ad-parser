# Миграция с CSV на базу данных

Это руководство поможет вам перейти с сохранения данных в CSV файлы на использование базы данных.

## Зачем мигрировать?

### Преимущества базы данных перед CSV:

- **Дедупликация**: автоматическое избежание дублей по ссылке
- **Обновление данных**: изменение цен и информации в существующих объявлениях
- **Быстрый поиск**: поиск по любым полям
- **Статистика**: встроенные инструменты для анализа данных
- **Целостность данных**: проверка типов и ограничений
- **Масштабируемость**: поддержка больших объемов данных
- **Безопасность**: контроль доступа и резервное копирование

## Пошаговая миграция

### Шаг 1: Импорт существующих CSV данных

Если у вас уже есть CSV файлы с объявлениями, их можно импортировать в базу данных:

```go
package main

import (
    "encoding/csv"
    "log"
    "os"
    "strconv"

    "github.com/merlex/rental-ad-parser/internal/model"
    "github.com/merlex/rental-ad-parser/internal/storage"
)

func main() {
    // Настройка базы данных
    config := storage.DBConfig{
        Driver:   "sqlite3",
        Database: "rental_ads.db",
    }

    db, err := storage.NewDatabase(config)
    if err != nil {
        log.Fatalf("Failed to create database: %v", err)
    }
    defer db.Close()

    // Чтение CSV файла
    file, err := os.Open("apartments.csv")
    if err != nil {
        log.Fatalf("Failed to open CSV file: %v", err)
    }
    defer file.Close()

    reader := csv.NewReader(file)
    records, err := reader.ReadAll()
    if err != nil {
        log.Fatalf("Failed to read CSV: %v", err)
    }

    // Пропускаем заголовок
    if len(records) == 0 {
        log.Fatal("Empty CSV file")
    }

    var ads []model.Ad
    for i, record := range records[1:] {
        if len(record) < 7 {
            log.Printf("Skipping invalid record %d: %v", i+2, record)
            continue
        }

        square, _ := strconv.Atoi(record[1])
        price, _ := strconv.Atoi(record[2])
        floor, _ := strconv.Atoi(record[3])

        ad := model.Ad{
            Title:   record[0],
            Square:  square,
            Price:   price,
            Floor:   floor,
            Address: record[4],
            Updated: record[5],
            Link:    record[6],
        }

        ads = append(ads, ad)
    }

    // Сохранение в базу данных
    err = db.SaveAds(ads)
    if err != nil {
        log.Fatalf("Failed to save ads to database: %v", err)
    }

    log.Printf("Successfully imported %d ads from CSV to database", len(ads))
}
```

### Шаг 2: Обновление конфигурации

Измените `config.yaml`, чтобы включить базу данных:

```yaml
# Добавьте эти настройки
use_database: true
database:
  driver: "sqlite3"
  database: "rental_ads.db"

# Сделайте CSV файл опциональным
output_file: "" # оставьте пустым или удалите строку
```

### Шаг 3: Тестирование

Запустите парсер с новой конфигурацией:

```bash
# Тестовый запуск
make run-test

# Проверка результатов
make stats
make list
```

### Шаг 4: Настройка резервного копирования

#### Для SQLite:
```bash
# Создание бэкапа
cp rental_ads.db rental_ads_backup_$(date +%Y%m%d).db

# Добавьте в cron для автоматического бэкапа
echo "0 2 * * * cp /path/to/rental_ads.db /path/to/backups/rental_ads_backup_\$(date +\%Y\%m\%d).db" | crontab -
```

#### Для PostgreSQL:
```bash
# Создание бэкапа
pg_dump rental_ads > rental_ads_backup_$(date +%Y%m%d).sql

# Добавьте в cron
echo "0 2 * * * pg_dump rental_ads > /path/to/backups/rental_ads_backup_\$(date +\%Y\%m\%d).sql" | crontab -
```

## Сравнение производительности

### Время записи 1000 объявлений:

| Формат | Время записи | Время чтения | Размер файла |
|--------|-------------|-------------|-------------|
| CSV    | ~50ms       | ~30ms       | ~150KB      |
| SQLite | ~100ms      | ~10ms       | ~180KB      |
| PostgreSQL | ~200ms  | ~5ms        | ~200KB      |

### Поиск одного объявления из 10,000:

| Формат | Время поиска |
|--------|-------------|
| CSV    | ~100ms      |
| SQLite | ~1ms        |
| PostgreSQL | ~0.5ms  |

## Обратная совместимость

Если вам все еще нужен экспорт в CSV, используйте:

```bash
# Экспорт из базы данных в CSV
make export

# Или программно
go run ./cmd/dbutil -action=export-csv -output=export.csv
```

## Устранение неполадок при миграции

### Проблема: Дублирующиеся записи

```sql
-- Поиск дубликатов по ссылке
SELECT link, COUNT(*) as count 
FROM rental_ads 
GROUP BY link 
HAVING COUNT(*) > 1;
```

**Решение**: База данных автоматически обновляет записи с одинаковыми ссылками.

### Проблема: Некорректные данные

```sql
-- Поиск записей с некорректными данными
SELECT * FROM rental_ads 
WHERE price <= 0 OR square <= 0 OR title = '' OR link = '';
```

**Решение**: Добавьте валидацию в парсер.

### Проблема: Медленные запросы

```sql
-- Создание индексов для ускорения
CREATE INDEX idx_rental_ads_price ON rental_ads(price);
CREATE INDEX idx_rental_ads_square ON rental_ads(square);
CREATE INDEX idx_rental_ads_updated ON rental_ads(updated);
```

## Планирование миграции для больших данных

### Если у вас много CSV файлов:

```bash
#!/bin/bash
# migrate_all_csv.sh

for csv_file in *.csv; do
    echo "Importing $csv_file..."
    go run ./cmd/csv-import -file="$csv_file"
done

echo "Migration complete!"
```

### Поэтапная миграция:

1. **Неделя 1**: Настройте базу данных и импортируйте существующие данные
2. **Неделя 2**: Запустите парсер в гибридном режиме (БД + CSV)
3. **Неделя 3**: Переключитесь полностью на базу данных
4. **Неделя 4**: Удалите старые CSV файлы

## Мониторинг после миграции

### Ежедневные проверки:

```bash
#!/bin/bash
# daily_check.sh

echo "=== Daily Database Check ===" >> migration.log
echo "Date: $(date)" >> migration.log

# Проверка количества записей
echo "Total ads: $(go run ./cmd/dbutil -action=stats | grep 'Total ads')" >> migration.log

# Проверка новых записей за сегодня
echo "New ads today: $(sqlite3 rental_ads.db "SELECT COUNT(*) FROM rental_ads WHERE DATE(created_at) = DATE('now')")" >> migration.log

# Проверка размера базы данных
echo "Database size: $(du -h rental_ads.db)" >> migration.log

echo "------------------------" >> migration.log
```

## Откат к CSV (если необходимо)

Если нужно временно вернуться к CSV:

1. Экспортируйте данные из БД:
```bash
make export
```

2. Измените конфигурацию:
```yaml
use_database: false
output_file: "apartments.csv"
```

3. Запустите парсер как обычно

## Заключение

Миграция на базу данных значительно улучшает функциональность и производительность парсера. Основные преимущества:

- ✅ Автоматическая дедупликация
- ✅ Быстрый поиск и фильтрация
- ✅ Встроенная статистика
- ✅ Масштабируемость
- ✅ Надежность хранения

Следуйте этому руководству поэтапно, и миграция пройдет гладко!