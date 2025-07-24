package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	content := `
urls:
  - "http://test1"
  - "http://test2"
pages: 2
output_file: "test.csv"
request_timeout: 10
user_agent: "TestAgent"
`
	f, err := os.CreateTemp("", "config_test_*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(content)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	cfg, err := LoadConfig(f.Name())
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if len(cfg.Urls) != 2 || cfg.Pages != 2 || cfg.OutputFile != "test.csv" {
		t.Errorf("Config fields not loaded: %+v", cfg)
	}
}
