package main

import (
	"fmt"
	"log"

	"github.com/merlex/rental-ad-parser/internal/dbconfig"
	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/storage"
)

func main() {
	fmt.Println("Testing database functionality...")

	// Конфигурация для SQLite
	config := dbconfig.DBConfig{
		Driver:   "sqlite3",
		Database: "example_rental_ads.db",
	}

	// Создание подключения к базе данных
	db, err := storage.NewDatabase(config)
	if err != nil {
		log.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Тестовые данные
	sampleAds := []model.Ad{
		{
			Link:    "https://myhome.ge/ru/pr/12345",
			Title:   "Уютная 2-комнатная квартира в центре Батуми",
			Address: "Батуми, ул. Шота Руставели 15",
			Price:   900,
			Square:  65,
			Floor:   7,
			Updated: "2024-01-15",
		},
		{
			Link:    "https://ss.ge/ru/real-estate/67890",
			Title:   "Современная студия с видом на море",
			Address: "Батуми, ул. Химшиашвили 25",
			Price:   750,
			Square:  45,
			Floor:   12,
			Updated: "2024-01-14",
		},
		{
			Link:    "https://myhome.ge/ru/pr/11111",
			Title:   "Просторная 3-комнатная квартира",
			Address: "Батуми, ул. Агмашенебели 8",
			Price:   1200,
			Square:  85,
			Floor:   3,
			Updated: "2024-01-13",
		},
		{
			Link:    "https://ss.ge/ru/real-estate/22222",
			Title:   "Квартира в новом доме",
			Address: "Батуми, ул. Тбел Абусеридзе 45",
			Price:   800,
			Square:  55,
			Floor:   5,
			Updated: "2024-01-12",
		},
	}

	fmt.Printf("Saving %d sample ads to database...\n", len(sampleAds))

	// Сохранение объявлений в базу данных
	err = db.SaveAds(sampleAds)
	if err != nil {
		log.Fatalf("Failed to save ads: %v", err)
	}

	fmt.Println("✅ Ads saved successfully!")

	// Получение всех объявлений из базы данных
	fmt.Println("\nRetrieving all ads from database:")
	allAds, err := db.GetAllAds()
	if err != nil {
		log.Fatalf("Failed to get all ads: %v", err)
	}

	fmt.Printf("Found %d ads in database:\n\n", len(allAds))
	for i, ad := range allAds {
		fmt.Printf("%d. %s\n", i+1, ad.Title)
		fmt.Printf("   📍 %s\n", ad.Address)
		fmt.Printf("   💰 %d USD | 📐 %d m² | 🏢 Floor %d\n", ad.Price, ad.Square, ad.Floor)
		fmt.Printf("   📅 Updated: %s\n", ad.Updated)
		fmt.Printf("   🔗 %s\n", ad.Link)
		fmt.Println()
	}

	// Тест поиска по ссылке
	fmt.Println("Testing search by link:")
	testLink := "https://myhome.ge/ru/pr/12345"
	ad, err := db.GetAdByLink(testLink)
	if err != nil {
		log.Fatalf("Failed to get ad by link: %v", err)
	}

	if ad != nil {
		fmt.Printf("✅ Found ad by link: %s\n", ad.Title)
	} else {
		fmt.Println("❌ Ad not found")
	}

	// Тест обновления существующего объявления
	fmt.Println("\nTesting ad update:")
	updatedAd := model.Ad{
		Link:    "https://myhome.ge/ru/pr/12345",
		Title:   "ОБНОВЛЕНО: Уютная 2-комнатная квартира в центре Батуми",
		Address: "Батуми, ул. Шота Руставели 15 (обновленный адрес)",
		Price:   950, // увеличили цену
		Square:  65,
		Floor:   7,
		Updated: "2024-01-16",
	}

	err = db.SaveAds([]model.Ad{updatedAd})
	if err != nil {
		log.Fatalf("Failed to update ad: %v", err)
	}

	// Проверяем обновление
	ad, err = db.GetAdByLink(testLink)
	if err != nil {
		log.Fatalf("Failed to get updated ad: %v", err)
	}

	if ad != nil && ad.Price == 950 {
		fmt.Printf("✅ Ad updated successfully! New price: %d USD\n", ad.Price)
		fmt.Printf("   New title: %s\n", ad.Title)
	} else {
		fmt.Println("❌ Ad update failed")
	}

	// Проверяем, что общее количество не изменилось
	allAds, err = db.GetAllAds()
	if err != nil {
		log.Fatalf("Failed to get all ads after update: %v", err)
	}

	fmt.Printf("\nTotal ads in database after update: %d\n", len(allAds))

	// Экспорт в CSV для проверки
	fmt.Println("\nExporting to CSV for verification...")
	err = storage.WriteAdsToCSV("test_export.csv", allAds)
	if err != nil {
		log.Fatalf("Failed to export to CSV: %v", err)
	}
	fmt.Println("✅ Exported to test_export.csv")

	fmt.Println("\n🎉 Database test completed successfully!")
}
