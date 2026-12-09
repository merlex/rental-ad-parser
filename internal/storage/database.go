package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	"github.com/merlex/rental-ad-parser/internal/dbconfig"
	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/types"
)

// Errors
var (
	// ErrNotFound is returned when a record is not found in the database.
	ErrNotFound = errors.New("not found")
)

// Database defines the interface for database operations.
type Database interface {
	SaveAds(ads []model.Ad) error
	GetAdByLink(link string) (*model.Ad, error)
	GetAdByID(id int64) (*types.AdResponse, error)
	GetAllAds() ([]model.Ad, error)
	GetAdsWithFilters(filters types.FilterParams, pagination types.PaginationParams) ([]types.AdResponse, int64, error)
	GetStats() (*types.StatsResponse, error)
	SearchAds(query string, filters types.FilterParams, pagination types.PaginationParams) ([]types.AdResponse, int64, error)
	GetLatestAds(limit int) ([]model.Ad, error)
	Clear() error
	Close() error
}

// PostgreSQLDB is the implementation of the Database interface for PostgreSQL.
type PostgreSQLDB struct {
	db *sql.DB
}

// SQLiteDB is the implementation of the Database interface for SQLite.
type SQLiteDB struct {
	db *sql.DB
}

// NewDatabase creates a new database connection based on the provided configuration.
// It supports "postgres" and "sqlite3" drivers.
//
// Parameters:
//   - config: The database configuration.
//
// Returns:
//   - A Database interface implementation.
//   - An error if the driver is unsupported or the connection fails.
func NewDatabase(config dbconfig.DBConfig) (Database, error) {
	switch config.Driver {
	case "postgres":
		return NewPostgreSQLDB(config)
	case "sqlite3":
		return NewSQLiteDB(config)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", config.Driver)
	}
}

// NewPostgreSQLDB creates a new PostgreSQL database connection.
//
// Parameters:
//   - config: The PostgreSQL database configuration.
//
// Returns:
//   - A pointer to a PostgreSQLDB instance.
//   - An error if the connection fails.
func NewPostgreSQLDB(config dbconfig.DBConfig) (*PostgreSQLDB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.Database, config.SSLMode)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	pgDB := &PostgreSQLDB{db: db}
	if err := pgDB.createTable(); err != nil {
		return nil, err
	}

	return pgDB, nil
}

// NewSQLiteDB creates a new SQLite database connection.
//
// Parameters:
//   - config: The SQLite database configuration.
//
// Returns:
//   - A pointer to a SQLiteDB instance.
//   - An error if the connection fails.
func NewSQLiteDB(config dbconfig.DBConfig) (*SQLiteDB, error) {
	db, err := sql.Open("sqlite3", config.Database)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	sqliteDB := &SQLiteDB{db: db}
	if err := sqliteDB.createTable(); err != nil {
		return nil, err
	}

	return sqliteDB, nil
}

// createTable creates the rental_ads table for PostgreSQL if it doesn't exist.
func (p *PostgreSQLDB) createTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS rental_ads (
		id SERIAL PRIMARY KEY,
		link VARCHAR(500) UNIQUE NOT NULL,
		title VARCHAR(500) NOT NULL,
		address VARCHAR(500) NOT NULL,
		price INTEGER NOT NULL,
		square INTEGER NOT NULL,
		floor INTEGER NOT NULL,
		updated VARCHAR(100) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`

	_, err := p.db.Exec(query)
	return err
}

// createTable creates the rental_ads table for SQLite if it doesn't exist.
func (s *SQLiteDB) createTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS rental_ads (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		link TEXT UNIQUE NOT NULL,
		title TEXT NOT NULL,
		address TEXT NOT NULL,
		price INTEGER NOT NULL,
		square INTEGER NOT NULL,
		floor INTEGER NOT NULL,
		updated TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	_, err := s.db.Exec(query)
	return err
}

// Clear removes all records from the rental_ads table for PostgreSQL.
func (s *PostgreSQLDB) Clear() error {
	_, err := s.db.Exec("DELETE FROM rental_ads")
	return err
}

// Clear removes all records from the rental_ads table for SQLite.
func (s *SQLiteDB) Clear() error {
	_, err := s.db.Exec("DELETE FROM rental_ads")
	return err
}

// SaveAds saves a slice of ads to the PostgreSQL database.
// It uses ON CONFLICT to update existing ads.
//
// Parameters:
//   - ads: A slice of model.Ad to save.
//
// Returns:
//   - An error if the transaction fails.
func (p *PostgreSQLDB) SaveAds(ads []model.Ad) error {
	tx, err := p.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO rental_ads (link, title, address, price, square, floor, updated, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (link) DO UPDATE SET
			title = EXCLUDED.title,
			address = EXCLUDED.address,
			price = EXCLUDED.price,
			square = EXCLUDED.square,
			floor = EXCLUDED.floor,
			updated = EXCLUDED.updated,
			updated_at = EXCLUDED.updated_at
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, ad := range ads {
		_, err := stmt.Exec(ad.Link, ad.Title, ad.Address, ad.Price, ad.Square, ad.Floor, ad.Updated, time.Now())
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// SaveAds saves a slice of ads to the SQLite database.
// It uses INSERT OR REPLACE to update existing ads.
//
// Parameters:
//   - ads: A slice of model.Ad to save.
//
// Returns:
//   - An error if the transaction fails.
func (s *SQLiteDB) SaveAds(ads []model.Ad) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO rental_ads (link, title, address, price, square, floor, updated, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, ad := range ads {
		_, err := stmt.Exec(ad.Link, ad.Title, ad.Address, ad.Price, ad.Square, ad.Floor, ad.Updated, time.Now())
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetAdByLink retrieves an ad by its link from the PostgreSQL database.
//
// Parameters:
//   - link: The link of the ad to retrieve.
//
// Returns:
//   - A pointer to the model.Ad if found, otherwise nil.
//   - An error if the query fails.
func (p *PostgreSQLDB) GetAdByLink(link string) (*model.Ad, error) {
	var ad model.Ad
	query := `SELECT link, title, address, price, square, floor, updated FROM rental_ads WHERE link = $1`

	err := p.db.QueryRow(query, link).Scan(&ad.Link, &ad.Title, &ad.Address, &ad.Price, &ad.Square, &ad.Floor, &ad.Updated)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &ad, nil
}

// GetAdByLink retrieves an ad by its link from the SQLite database.
//
// Parameters:
//   - link: The link of the ad to retrieve.
//
// Returns:
//   - A pointer to the model.Ad if found, otherwise nil.
//   - An error if the query fails.
func (s *SQLiteDB) GetAdByLink(link string) (*model.Ad, error) {
	var ad model.Ad
	query := `SELECT link, title, address, price, square, floor, updated FROM rental_ads WHERE link = ?`

	err := s.db.QueryRow(query, link).Scan(&ad.Link, &ad.Title, &ad.Address, &ad.Price, &ad.Square, &ad.Floor, &ad.Updated)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &ad, nil
}

// GetAllAds retrieves all ads from the PostgreSQL database.
//
// Returns:
//   - A slice of model.Ad.
//   - An error if the query fails.
func (p *PostgreSQLDB) GetAllAds() ([]model.Ad, error) {
	query := `SELECT link, title, address, price, square, floor, updated FROM rental_ads ORDER BY created_at DESC`

	rows, err := p.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ads []model.Ad
	for rows.Next() {
		var ad model.Ad
		err := rows.Scan(&ad.Link, &ad.Title, &ad.Address, &ad.Price, &ad.Square, &ad.Floor, &ad.Updated)
		if err != nil {
			return nil, err
		}
		ads = append(ads, ad)
	}

	return ads, rows.Err()
}

// GetAllAds retrieves all ads from the SQLite database.
//
// Returns:
//   - A slice of model.Ad.
//   - An error if the query fails.
func (s *SQLiteDB) GetAllAds() ([]model.Ad, error) {
	query := `SELECT link, title, address, price, square, floor, updated FROM rental_ads ORDER BY created_at DESC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ads []model.Ad
	for rows.Next() {
		var ad model.Ad
		err := rows.Scan(&ad.Link, &ad.Title, &ad.Address, &ad.Price, &ad.Square, &ad.Floor, &ad.Updated)
		if err != nil {
			return nil, err
		}
		ads = append(ads, ad)
	}

	return ads, rows.Err()
}

// Close closes the PostgreSQL database connection.
func (p *PostgreSQLDB) Close() error {
	return p.db.Close()
}

// Close closes the SQLite database connection.
func (s *SQLiteDB) Close() error {
	return s.db.Close()
}

// GetAdsWithFilters retrieves ads from PostgreSQL with filtering and pagination.
//
// Parameters:
//   - filters: The filter parameters.
//   - pagination: The pagination parameters.
//
// Returns:
//   - A slice of types.AdResponse.
//   - The total number of ads matching the filters.
//   - An error if the query fails.
func (p *PostgreSQLDB) GetAdsWithFilters(filters types.FilterParams, pagination types.PaginationParams) ([]types.AdResponse, int64, error) {
	baseQuery := `
		SELECT id, link, title, address, price, square, floor, updated, created_at, updated_at
		FROM rental_ads`

	countQuery := `SELECT COUNT(*) FROM rental_ads`

	whereConditions, args := p.buildWhereConditions(filters)
	if len(whereConditions) > 0 {
		whereClause := " WHERE " + strings.Join(whereConditions, " AND ")
		baseQuery += whereClause
		countQuery += whereClause
	}

	orderBy := " ORDER BY "
	if filters.SortBy != nil {
		orderBy += *filters.SortBy
	} else {
		orderBy += "created_at"
	}

	if filters.SortOrder != nil && *filters.SortOrder == "asc" {
		orderBy += " ASC"
	} else {
		orderBy += " DESC"
	}

	baseQuery += orderBy

	types.CalculateOffset(&pagination)
	baseQuery += fmt.Sprintf(" LIMIT %d OFFSET %d", pagination.PageSize, pagination.Offset)

	var totalCount int64
	err := p.db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	rows, err := p.db.Query(baseQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var ads []types.AdResponse
	for rows.Next() {
		var ad types.AdResponse
		err := rows.Scan(
			&ad.ID, &ad.Link, &ad.Title, &ad.Address,
			&ad.Price, &ad.Square, &ad.Floor, &ad.Updated,
			&ad.CreatedAt, &ad.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if ad.Square > 0 {
			pricePerSquare := float64(ad.Price) / float64(ad.Square)
			ad.PricePerSquare = &pricePerSquare
		}

		ads = append(ads, ad)
	}

	return ads, totalCount, rows.Err()
}

// GetAdsWithFilters retrieves ads from SQLite with filtering and pagination.
//
// Parameters:
//   - filters: The filter parameters.
//   - pagination: The pagination parameters.
//
// Returns:
//   - A slice of types.AdResponse.
//   - The total number of ads matching the filters.
//   - An error if the query fails.
func (s *SQLiteDB) GetAdsWithFilters(filters types.FilterParams, pagination types.PaginationParams) ([]types.AdResponse, int64, error) {
	baseQuery := `
		SELECT id, link, title, address, price, square, floor, updated, created_at, updated_at
		FROM rental_ads`

	countQuery := `SELECT COUNT(*) FROM rental_ads`

	whereConditions, args := s.buildWhereConditions(filters)
	if len(whereConditions) > 0 {
		whereClause := " WHERE " + strings.Join(whereConditions, " AND ")
		baseQuery += whereClause
		countQuery += whereClause
	}

	orderBy := " ORDER BY "
	if filters.SortBy != nil {
		orderBy += *filters.SortBy
	} else {
		orderBy += "created_at"
	}

	if filters.SortOrder != nil && *filters.SortOrder == "asc" {
		orderBy += " ASC"
	} else {
		orderBy += " DESC"
	}

	baseQuery += orderBy

	types.CalculateOffset(&pagination)
	baseQuery += fmt.Sprintf(" LIMIT %d OFFSET %d", pagination.PageSize, pagination.Offset)

	var totalCount int64
	err := s.db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(baseQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var ads []types.AdResponse
	for rows.Next() {
		var ad types.AdResponse
		err := rows.Scan(
			&ad.ID, &ad.Link, &ad.Title, &ad.Address,
			&ad.Price, &ad.Square, &ad.Floor, &ad.Updated,
			&ad.CreatedAt, &ad.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if ad.Square > 0 {
			pricePerSquare := float64(ad.Price) / float64(ad.Square)
			ad.PricePerSquare = &pricePerSquare
		}

		ads = append(ads, ad)
	}

	return ads, totalCount, rows.Err()
}

// buildWhereConditions builds the WHERE clause for PostgreSQL queries.
func (p *PostgreSQLDB) buildWhereConditions(filters types.FilterParams) ([]string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if filters.MinPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price >= $%d", argIndex))
		args = append(args, *filters.MinPrice)
		argIndex++
	}

	if filters.MaxPrice != nil {
		conditions = append(conditions, fmt.Sprintf("price <= $%d", argIndex))
		args = append(args, *filters.MaxPrice)
		argIndex++
	}

	if filters.MinSquare != nil {
		conditions = append(conditions, fmt.Sprintf("square >= $%d", argIndex))
		args = append(args, *filters.MinSquare)
		argIndex++
	}

	if filters.MaxSquare != nil {
		conditions = append(conditions, fmt.Sprintf("square <= $%d", argIndex))
		args = append(args, *filters.MaxSquare)
		argIndex++
	}

	if filters.MinFloor != nil {
		conditions = append(conditions, fmt.Sprintf("floor >= $%d", argIndex))
		args = append(args, *filters.MinFloor)
		argIndex++
	}

	if filters.MaxFloor != nil {
		conditions = append(conditions, fmt.Sprintf("floor <= $%d", argIndex))
		args = append(args, *filters.MaxFloor)
		argIndex++
	}

	if filters.Search != nil && *filters.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR address ILIKE $%d)", argIndex, argIndex+1))
		searchPattern := "%" + *filters.Search + "%"
		args = append(args, searchPattern, searchPattern)
		argIndex += 2
	}

	if filters.City != nil && *filters.City != "" {
		conditions = append(conditions, fmt.Sprintf("address ILIKE $%d", argIndex))
		args = append(args, "%"+*filters.City+"%")
		argIndex++
	}

	if filters.UpdatedAfter != nil && *filters.UpdatedAfter != "" {
		conditions = append(conditions, fmt.Sprintf("DATE(created_at) >= $%d", argIndex))
		args = append(args, *filters.UpdatedAfter)
		argIndex++
	}

	if filters.UpdatedBefore != nil && *filters.UpdatedBefore != "" {
		conditions = append(conditions, fmt.Sprintf("DATE(created_at) <= $%d", argIndex))
		args = append(args, *filters.UpdatedBefore)
		argIndex++
	}

	return conditions, args
}

// buildWhereConditions builds the WHERE clause for SQLite queries.
func (s *SQLiteDB) buildWhereConditions(filters types.FilterParams) ([]string, []interface{}) {
	var conditions []string
	var args []interface{}

	if filters.MinPrice != nil {
		conditions = append(conditions, "price >= ?")
		args = append(args, *filters.MinPrice)
	}

	if filters.MaxPrice != nil {
		conditions = append(conditions, "price <= ?")
		args = append(args, *filters.MaxPrice)
	}

	if filters.MinSquare != nil {
		conditions = append(conditions, "square >= ?")
		args = append(args, *filters.MinSquare)
	}

	if filters.MaxSquare != nil {
		conditions = append(conditions, "square <= ?")
		args = append(args, *filters.MaxSquare)
	}

	if filters.MinFloor != nil {
		conditions = append(conditions, "floor >= ?")
		args = append(args, *filters.MinFloor)
	}

	if filters.MaxFloor != nil {
		conditions = append(conditions, "floor <= ?")
		args = append(args, *filters.MaxFloor)
	}

	if filters.Search != nil && *filters.Search != "" {
		conditions = append(conditions, "(title LIKE ? OR address LIKE ?)")
		searchPattern := "%" + *filters.Search + "%"
		args = append(args, searchPattern, searchPattern)
	}

	if filters.City != nil && *filters.City != "" {
		conditions = append(conditions, "address LIKE ?")
		args = append(args, "%"+*filters.City+"%")
	}

	if filters.UpdatedAfter != nil && *filters.UpdatedAfter != "" {
		conditions = append(conditions, "DATE(created_at) >= ?")
		args = append(args, *filters.UpdatedAfter)
	}

	if filters.UpdatedBefore != nil && *filters.UpdatedBefore != "" {
		conditions = append(conditions, "DATE(created_at) <= ?")
		args = append(args, *filters.UpdatedBefore)
	}

	return conditions, args
}

// GetStats retrieves statistics from the PostgreSQL database.
//
// Returns:
//   - A pointer to a types.StatsResponse.
//   - An error if the query fails.
func (p *PostgreSQLDB) GetStats() (*types.StatsResponse, error) {
	stats := &types.StatsResponse{}

	query := `
		SELECT
			COUNT(*) as total_ads,
			AVG(price) as avg_price,
			MIN(price) as min_price,
			MAX(price) as max_price,
			AVG(square) as avg_square,
			MIN(square) as min_square,
			MAX(square) as max_square,
			AVG(CASE WHEN square > 0 THEN CAST(price AS FLOAT) / CAST(square AS FLOAT) ELSE 0 END) as avg_price_per_square
		FROM rental_ads`

	err := p.db.QueryRow(query).Scan(
		&stats.TotalAds, &stats.AveragePrice, &stats.MinPrice, &stats.MaxPrice,
		&stats.AverageSquare, &stats.MinSquare, &stats.MaxSquare, &stats.AveragePricePerSquare,
	)
	if err != nil {
		return nil, err
	}

	stats.PriceDistribution = make(map[string]int)
	priceRanges := []struct {
		label string
		min   int
		max   int
	}{
		{"0-500", 0, 500},
		{"501-1000", 501, 1000},
		{"1001-1500", 1001, 1500},
		{"1501-2000", 1501, 2000},
		{"2000+", 2001, 999999},
	}

	for _, r := range priceRanges {
		var count int
		query := `SELECT COUNT(*) FROM rental_ads WHERE price >= $1 AND price <= $2`
		err := p.db.QueryRow(query, r.min, r.max).Scan(&count)
		if err == nil {
			stats.PriceDistribution[r.label] = count
		}
	}

	activityQuery := `
		SELECT DATE(created_at) as date, COUNT(*) as count
		FROM rental_ads
		WHERE created_at >= CURRENT_DATE - INTERVAL '30 days'
		GROUP BY DATE(created_at)
		ORDER BY date DESC
		LIMIT 30`

	rows, err := p.db.Query(activityQuery)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var daily types.DailyStats
			if err := rows.Scan(&daily.Date, &daily.Count); err == nil {
				stats.RecentActivity = append(stats.RecentActivity, daily)
			}
		}
	}

	return stats, nil
}

// GetStats retrieves statistics from the SQLite database.
//
// Returns:
//   - A pointer to a types.StatsResponse.
//   - An error if the query fails.
func (s *SQLiteDB) GetStats() (*types.StatsResponse, error) {
	stats := &types.StatsResponse{}

	query := `
		SELECT
			COUNT(*) as total_ads,
			AVG(price) as avg_price,
			MIN(price) as min_price,
			MAX(price) as max_price,
			AVG(square) as avg_square,
			MIN(square) as min_square,
			MAX(square) as max_square,
			AVG(CASE WHEN square > 0 THEN CAST(price AS REAL) / CAST(square AS REAL) ELSE 0 END) as avg_price_per_square
		FROM rental_ads`

	err := s.db.QueryRow(query).Scan(
		&stats.TotalAds, &stats.AveragePrice, &stats.MinPrice, &stats.MaxPrice,
		&stats.AverageSquare, &stats.MinSquare, &stats.MaxSquare, &stats.AveragePricePerSquare,
	)
	if err != nil {
		return nil, err
	}

	stats.PriceDistribution = make(map[string]int)
	priceRanges := []struct {
		label string
		min   int
		max   int
	}{
		{"0-500", 0, 500},
		{"501-1000", 501, 1000},
		{"1001-1500", 1001, 1500},
		{"1501-2000", 1501, 2000},
		{"2000+", 2001, 999999},
	}

	for _, r := range priceRanges {
		var count int
		query := `SELECT COUNT(*) FROM rental_ads WHERE price >= ? AND price <= ?`
		err := s.db.QueryRow(query, r.min, r.max).Scan(&count)
		if err == nil {
			stats.PriceDistribution[r.label] = count
		}
	}

	activityQuery := `
		SELECT DATE(created_at) as date, COUNT(*) as count
		FROM rental_ads
		WHERE created_at >= DATE('now', '-30 days')
		GROUP BY DATE(created_at)
		ORDER BY date DESC
		LIMIT 30`

	rows, err := s.db.Query(activityQuery)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var daily types.DailyStats
			if err := rows.Scan(&daily.Date, &daily.Count); err == nil {
				stats.RecentActivity = append(stats.RecentActivity, daily)
			}
		}
	}

	return stats, nil
}

// SearchAds performs a search for ads in the PostgreSQL database.
//
// Parameters:
//   - query: The search query.
//   - filters: The filter parameters.
//   - pagination: The pagination parameters.
//
// Returns:
//   - A slice of types.AdResponse.
//   - The total number of ads matching the search.
//   - An error if the query fails.
func (p *PostgreSQLDB) SearchAds(query string, filters types.FilterParams, pagination types.PaginationParams) ([]types.AdResponse, int64, error) {
	if query != "" {
		filters.Search = &query
	}

	return p.GetAdsWithFilters(filters, pagination)
}

// SearchAds performs a search for ads in the SQLite database.
//
// Parameters:
//   - query: The search query.
//   - filters: The filter parameters.
//   - pagination: The pagination parameters.
//
// Returns:
//   - A slice of types.AdResponse.
//   - The total number of ads matching the search.
//   - An error if the query fails.
func (s *SQLiteDB) SearchAds(query string, filters types.FilterParams, pagination types.PaginationParams) ([]types.AdResponse, int64, error) {
	if query != "" {
		filters.Search = &query
	}

	return s.GetAdsWithFilters(filters, pagination)
}

// GetLatestAds retrieves the latest ads from PostgreSQL
func (p *PostgreSQLDB) GetLatestAds(limit int) ([]model.Ad, error) {
	query := `
		SELECT link, title, address, price, square, floor, updated
		FROM rental_ads
		ORDER BY created_at DESC
		LIMIT $1`

	rows, err := p.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ads []model.Ad
	for rows.Next() {
		var ad model.Ad
		err := rows.Scan(&ad.Link, &ad.Title, &ad.Address, &ad.Price, &ad.Square, &ad.Floor, &ad.Updated)
		if err != nil {
			return nil, err
		}
		ads = append(ads, ad)
	}

	return ads, rows.Err()
}

// GetLatestAds retrieves the latest ads from SQLite
func (s *SQLiteDB) GetLatestAds(limit int) ([]model.Ad, error) {
	query := `
		SELECT link, title, address, price, square, floor, updated
		FROM rental_ads
		ORDER BY created_at DESC
		LIMIT ?`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ads []model.Ad
	for rows.Next() {
		var ad model.Ad
		err := rows.Scan(&ad.Link, &ad.Title, &ad.Address, &ad.Price, &ad.Square, &ad.Floor, &ad.Updated)
		if err != nil {
			return nil, err
		}
		ads = append(ads, ad)
	}

	return ads, rows.Err()
}

// GetAdByID получает объявление по ID из PostgreSQL
func (p *PostgreSQLDB) GetAdByID(id int64) (*types.AdResponse, error) {
	query := `
		SELECT id, link, title, address, price, square, floor, updated, created_at, updated_at
		FROM rental_ads
		WHERE id = $1`

	var ad types.AdResponse
	err := p.db.QueryRow(query, id).Scan(
		&ad.ID, &ad.Link, &ad.Title, &ad.Address,
		&ad.Price, &ad.Square, &ad.Floor, &ad.Updated,
		&ad.CreatedAt, &ad.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// Вычисляем цену за квадратный метр
	if ad.Square > 0 {
		pricePerSquare := float64(ad.Price) / float64(ad.Square)
		ad.PricePerSquare = &pricePerSquare
	}

	return &ad, nil
}

// GetAdByID получает объявление по ID из SQLite
func (s *SQLiteDB) GetAdByID(id int64) (*types.AdResponse, error) {
	query := `
		SELECT id, link, title, address, price, square, floor, updated, created_at, updated_at
		FROM rental_ads
		WHERE id = ?`

	var ad types.AdResponse
	err := s.db.QueryRow(query, id).Scan(
		&ad.ID, &ad.Link, &ad.Title, &ad.Address,
		&ad.Price, &ad.Square, &ad.Floor, &ad.Updated,
		&ad.CreatedAt, &ad.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// Вычисляем цену за квадратный метр
	if ad.Square > 0 {
		pricePerSquare := float64(ad.Price) / float64(ad.Square)
		ad.PricePerSquare = &pricePerSquare
	}

	return &ad, nil
}
