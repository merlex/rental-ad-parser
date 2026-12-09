package main

import (
	"fmt"
	"log"

	"github.com/merlex/rental-ad-parser/internal/dbconfig"
	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/storage"
)

// main is the entry point for the database test application.
// It demonstrates the basic functionality of the storage package.
func main() {
	fmt.Println("Testing database functionality...")

	// Configuration for SQLite
	config := dbconfig.DBConfig{
		Driver:   "sqlite3",
		Database: "example_rental_ads.db",
	}

	// Create a database connection
	db, err := storage.NewDatabase(config)
	if err != nil {
		log.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Sample data
	sampleAds := []model.Ad{
		{
			Link:    "https://myhome.ge/ru/pr/12345",
			Title:   "Cozy 2-room apartment in the center of Batumi",
			Address: "Batumi, Shota Rustaveli St. 15",
			Price:   900,
			Square:  65,
			Floor:   7,
			Updated: "2024-01-15",
		},
		{
			Link:    "https://ss.ge/ru/real-estate/67890",
			Title:   "Modern studio with a sea view",
			Address: "Batumi, Khimshiashvili St. 25",
			Price:   750,
			Square:  45,
			Floor:   12,
			Updated: "2024-01-14",
		},
		{
			Link:    "https://myhome.ge/ru/pr/11111",
			Title:   "Spacious 3-room apartment",
			Address: "Batumi, Agmashenebeli St. 8",
			Price:   1200,
			Square:  85,
			Floor:   3,
			Updated: "2024-01-13",
		},
		{
			Link:    "https://ss.ge/ru/real-estate/22222",
			Title:   "Apartment in a new building",
			Address: "Batumi, Tbel Abuseridze St. 45",
			Price:   800,
			Square:  55,
			Floor:   5,
			Updated: "2024-01-12",
		},
	}

	fmt.Printf("Saving %d sample ads to database...\n", len(sampleAds))

	// Save ads to the database
	err = db.SaveAds(sampleAds)
	if err != nil {
		log.Fatalf("Failed to save ads: %v", err)
	}

	fmt.Println("✅ Ads saved successfully!")

	// Retrieve all ads from the database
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

	// Test search by link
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

	// Test updating an existing ad
	fmt.Println("\nTesting ad update:")
	updatedAd := model.Ad{
		Link:    "https://myhome.ge/ru/pr/12345",
		Title:   "UPDATED: Cozy 2-room apartment in the center of Batumi",
		Address: "Batumi, Shota Rustaveli St. 15 (updated address)",
		Price:   950, // increased price
		Square:  65,
		Floor:   7,
		Updated: "2024-01-16",
	}

	err = db.SaveAds([]model.Ad{updatedAd})
	if err != nil {
		log.Fatalf("Failed to update ad: %v", err)
	}

	// Verify the update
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

	// Verify that the total number of ads has not changed
	allAds, err = db.GetAllAds()
	if err != nil {
		log.Fatalf("Failed to get all ads after update: %v", err)
	}

	fmt.Printf("\nTotal ads in database after update: %d\n", len(allAds))

	// Export to CSV for verification
	fmt.Println("\nExporting to CSV for verification...")
	err = storage.WriteAdsToCSV("test_export.csv", allAds)
	if err != nil {
		log.Fatalf("Failed to export to CSV: %v", err)
	}
	fmt.Println("✅ Exported to test_export.csv")

	fmt.Println("\n🎉 Database test completed successfully!")
}
