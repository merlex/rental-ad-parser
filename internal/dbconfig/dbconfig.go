package dbconfig

// DBConfig holds the configuration for the database connection.
// It supports both PostgreSQL and SQLite3 drivers.
type DBConfig struct {
	Driver   string `yaml:"driver"`   // "postgres" or "sqlite3"
	Host     string `yaml:"host"`     // Server host (for PostgreSQL)
	Port     int    `yaml:"port"`     // Server port (for PostgreSQL)
	User     string `yaml:"user"`     // Username (for PostgreSQL)
	Password string `yaml:"password"` // Password (for PostgreSQL)
	Database string `yaml:"database"` // Database name or file path
	SSLMode  string `yaml:"sslmode"`  // SSL mode (for PostgreSQL)
}
