package config

import (
	"os"

	"github.com/merlex/rental-ad-parser/internal/storage"
	"gopkg.in/yaml.v3"
)

// Config описывает параметры запуска парсера
// Может быть расширен по мере необходимости

type Config struct {
	Urls           []string         `yaml:"urls"`
	Pages          int              `yaml:"pages"`
	OutputFile     string           `yaml:"output_file"`
	RequestTimeout int              `yaml:"request_timeout"`
	UserAgent      string           `yaml:"user_agent"`
	Database       storage.DBConfig `yaml:"database"`
	UseDatabase    bool             `yaml:"use_database"`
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
