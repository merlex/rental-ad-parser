package config

import (
	"os"

	"github.com/merlex/rental-ad-parser/internal/dbconfig"
	"gopkg.in/yaml.v3"
)

// Config описывает параметры запуска парсера
// Может быть расширен по мере необходимости

type Config struct {
	Urls           []string          `yaml:"urls"`
	Pages          int               `yaml:"pages"`
	OutputFile     string            `yaml:"output_file"`
	RequestTimeout int               `yaml:"request_timeout"`
	UserAgent      string            `yaml:"user_agent"`
	Database       dbconfig.DBConfig `yaml:"database"`
	UseDatabase    bool              `yaml:"use_database"`
	APIServer      APIServerConfig   `yaml:"api_server"`
	Telegram       TelegramConfig    `yaml:"telegram"`
}

// TelegramConfig настройки для Telegram уведомлений
type TelegramConfig struct {
	Enabled   bool   `yaml:"enabled"`
	BotToken  string `yaml:"bot_token"`
	ChannelID string `yaml:"channel_id"`
}

// APIServerConfig конфигурация API сервера
type APIServerConfig struct {
	Enabled   bool       `yaml:"enabled"`
	Host      string     `yaml:"host"`
	Port      string     `yaml:"port"`
	APIKey    string     `yaml:"api_key"`
	JWTSecret string     `yaml:"jwt_secret"`
	CORS      CORSConfig `yaml:"cors"`
}

// CORSConfig настройки CORS
type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins"`
	AllowedMethods []string `yaml:"allowed_methods"`
	AllowedHeaders []string `yaml:"allowed_headers"`
}

// LoadConfig загружает конфиг из файла или переменных окружения
func LoadConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
