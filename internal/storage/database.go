package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
	"github.com/merlex/rental-ad-parser/internal/model"
)

// Database интерфейс для работы с базой данных
type Database interface {
	SaveAds(ads []model.Ad) error
	GetAdByLink(link string) (*model.Ad, error)
	GetAllAds() ([]model.Ad, error)
	Close() error
}

// DBConfig конфигурация базы данных
type DBConfig struct {
	Driver   string // "postgres" или "sqlite3"
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
}

// PostgreSQLDB реализация для PostgreSQL
type PostgreSQLDB struct {
	db *sql.DB
}

// SQLiteDB реализация для SQLite
type SQLiteDB struct {
	db *sql.DB
}

// NewDatabase создает новое подключение к базе данных
func NewDatabase(config DBConfig) (Database, error) {
	switch config.Driver {
	case "postgres":
		return NewPostgreSQLDB(config)
	case "sqlite3":
		return NewSQLiteDB(config)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", config.Driver)
	}
}

// NewPostgreSQLDB создает подключение к PostgreSQL
func NewPostgreSQLDB(config DBConfig) (*PostgreSQLDB, error) {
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

// NewSQLiteDB создает подключение к SQLite
func NewSQLiteDB(config DBConfig) (*SQLiteDB, error) {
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

// createTable создает таблицу для PostgreSQL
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

// createTable создает таблицу для SQLite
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

// SaveAds сохраняет объявления в PostgreSQL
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

// SaveAds сохраняет объявления в SQLite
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

// GetAdByLink получает объявление по ссылке из PostgreSQL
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

// GetAdByLink получает объявление по ссылке из SQLite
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

// GetAllAds получает все объявления из PostgreSQL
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

// GetAllAds получает все объявления из SQLite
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

// Close закрывает соединение с PostgreSQL
func (p *PostgreSQLDB) Close() error {
	return p.db.Close()
}

// Close закрывает соединение с SQLite
func (s *SQLiteDB) Close() error {
	return s.db.Close()
}
