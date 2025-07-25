package dbconfig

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
