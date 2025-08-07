package storage

import (
	"fmt"
	"os"
	"testing"

	"github.com/merlex/rental-ad-parser/internal/dbconfig"
	"github.com/merlex/rental-ad-parser/internal/model"
)

func TestSQLiteDB(t *testing.T) {
	// Создаем временную базу данных для тестов
	dbFile := "test_rental_ads.db"
	defer os.Remove(dbFile)

	config := dbconfig.DBConfig{
		Driver:   "sqlite3",
		Database: dbFile,
	}

	db, err := NewDatabase(config)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Тестовые данные
	testAds := []model.Ad{
		{
			Link:    "https://example.com/ad1",
			Title:   "Тестовая квартира 1",
			Address: "Батуми, ул. Тестовая 1",
			Price:   800,
			Square:  60,
			Floor:   5,
			Updated: "2024-01-01",
		},
		{
			Link:    "https://example.com/ad2",
			Title:   "Тестовая квартира 2",
			Address: "Батуми, ул. Тестовая 2",
			Price:   1200,
			Square:  80,
			Floor:   3,
			Updated: "2024-01-02",
		},
	}

	// Тест сохранения объявлений
	err = db.SaveAds(testAds)
	if err != nil {
		t.Fatalf("Failed to save ads: %v", err)
	}

	// Тест получения всех объявлений
	allAds, err := db.GetAllAds()
	if err != nil {
		t.Fatalf("Failed to get all ads: %v", err)
	}

	if len(allAds) != 2 {
		t.Errorf("Expected 2 ads, got %d", len(allAds))
	}

	// Тест получения объявления по ссылке
	ad, err := db.GetAdByLink("https://example.com/ad1")
	if err != nil {
		t.Fatalf("Failed to get ad by link: %v", err)
	}

	if ad == nil {
		t.Fatal("Expected ad, got nil")
	}

	if ad.Title != "Тестовая квартира 1" {
		t.Errorf("Expected title 'Тестовая квартира 1', got '%s'", ad.Title)
	}

	// Тест обновления существующего объявления
	updatedAd := model.Ad{
		Link:    "https://example.com/ad1",
		Title:   "Обновленная квартира 1",
		Address: "Батуми, ул. Обновленная 1",
		Price:   900,
		Square:  65,
		Floor:   5,
		Updated: "2024-01-03",
	}

	err = db.SaveAds([]model.Ad{updatedAd})
	if err != nil {
		t.Fatalf("Failed to update ad: %v", err)
	}

	// Проверяем, что объявление обновилось
	ad, err = db.GetAdByLink("https://example.com/ad1")
	if err != nil {
		t.Fatalf("Failed to get updated ad: %v", err)
	}

	if ad.Title != "Обновленная квартира 1" {
		t.Errorf("Expected updated title 'Обновленная квартира 1', got '%s'", ad.Title)
	}

	if ad.Price != 900 {
		t.Errorf("Expected updated price 900, got %d", ad.Price)
	}

	// Проверяем, что общее количество объявлений не изменилось
	allAds, err = db.GetAllAds()
	if err != nil {
		t.Fatalf("Failed to get all ads after update: %v", err)
	}

	if len(allAds) != 2 {
		t.Errorf("Expected 2 ads after update, got %d", len(allAds))
	}

	// Тест получения несуществующего объявления
	ad, err = db.GetAdByLink("https://example.com/nonexistent")
	if err != nil {
		t.Fatalf("Unexpected error when getting nonexistent ad: %v", err)
	}

	if ad != nil {
		t.Error("Expected nil for nonexistent ad, got ad")
	}
}

func TestInvalidDatabaseDriver(t *testing.T) {
	config := dbconfig.DBConfig{
		Driver: "invalid_driver",
	}

	_, err := NewDatabase(config)
	if err == nil {
		t.Error("Expected error for invalid driver, got nil")
	}
}

func BenchmarkSaveAds(b *testing.B) {
	dbFile := "bench_test.db"
	defer os.Remove(dbFile)

	config := dbconfig.DBConfig{
		Driver:   "sqlite3",
		Database: dbFile,
	}

	db, err := NewDatabase(config)
	if err != nil {
		b.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Создаем тестовые данные
	ads := make([]model.Ad, 100)
	for i := 0; i < 100; i++ {
		ads[i] = model.Ad{
			Link:    fmt.Sprintf("https://example.com/ad%d", i),
			Title:   fmt.Sprintf("Квартира %d", i),
			Address: fmt.Sprintf("Адрес %d", i),
			Price:   800 + i*10,
			Square:  50 + i,
			Floor:   i%10 + 1,
			Updated: "2024-01-01",
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := db.SaveAds(ads)
		if err != nil {
			b.Fatalf("Failed to save ads: %v", err)
		}
	}
}

func TestClearDatabase(t *testing.T) {
	// Создаем временную базу данных для тестов
	dbFile := "test_clear_rental_ads.db"
	defer os.Remove(dbFile)

	config := dbconfig.DBConfig{
		Driver:   "sqlite3",
		Database: dbFile,
	}

	db, err := NewDatabase(config)
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Тестовые данные
	testAds := []model.Ad{
		{
			Link:    "https://example.com/ad1",
			Title:   "Тестовая квартира 1",
			Address: "Батуми, ул. Тестовая 1",
			Price:   800,
			Square:  60,
			Floor:   5,
			Updated: "2024-01-01",
		},
		{
			Link:    "https://example.com/ad2",
			Title:   "Тестовая квартира 2",
			Address: "Батуми, ул. Тестовая 2",
			Price:   1200,
			Square:  80,
			Floor:   3,
			Updated: "2024-01-02",
		},
	}

	// Сохраняем объявления
	err = db.SaveAds(testAds)
	if err != nil {
		t.Fatalf("Failed to save ads: %v", err)
	}

	// Проверяем, что объявления сохранены
	allAds, err := db.GetAllAds()
	if err != nil {
		t.Fatalf("Failed to get all ads before clear: %v", err)
	}
	if len(allAds) != 2 {
		t.Errorf("Expected 2 ads before clear, got %d", len(allAds))
	}

	// Вызываем метод Clear
	err = db.Clear()
	if err != nil {
		t.Fatalf("Failed to clear database: %v", err)
	}

	// Проверяем, что все объявления удалены
	allAds, err = db.GetAllAds()
	if err != nil {
		t.Fatalf("Failed to get all ads after clear: %v", err)
	}
	if len(allAds) != 0 {
		t.Errorf("Expected 0 ads after clear, got %d", len(allAds))
	}
}
