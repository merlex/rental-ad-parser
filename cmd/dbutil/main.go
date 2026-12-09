package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/merlex/rental-ad-parser/internal/config"
	"github.com/merlex/rental-ad-parser/internal/storage"
)

// main is the entry point for the database utility.
// It provides command-line actions to interact with the database.
func main() {
	var (
		configPath = flag.String("config", "config.yaml", "Path to config file")
		action     = flag.String("action", "", "Action to perform: list, stats, export-csv, clear")
		output     = flag.String("output", "", "Output file for export-csv action")
	)
	flag.Parse()

	if *action == "" {
		fmt.Println("Available actions:")
		fmt.Println("  list        - List all ads in database")
		fmt.Println("  stats       - Show database statistics")
		fmt.Println("  export-csv  - Export ads to CSV file")
		fmt.Println("  clear       - Clear all ads from database")
		fmt.Println("")
		fmt.Println("Usage examples:")
		fmt.Println("  go run cmd/dbutil/main.go -action=stats")
		fmt.Println("  go run cmd/dbutil/main.go -action=list")
		fmt.Println("  go run cmd/dbutil/main.go -action=export-csv -output=export.csv")
		fmt.Println("  go run cmd/dbutil/main.go -action=clear")
		os.Exit(1)
	}

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if !cfg.UseDatabase {
		log.Fatal("Database is not enabled in config")
	}

	db, err := storage.NewDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	switch *action {
	case "list":
		listAds(db)
	case "stats":
		showStats(db)
	case "export-csv":
		if *output == "" {
			log.Fatal("Output file is required for export-csv action")
		}
		exportToCSV(db, *output)
	case "clear":
		clearDatabase(db)
	default:
		log.Fatalf("Unknown action: %s", *action)
	}
}

// listAds lists all ads in the database.
func listAds(db storage.Database) {
	ads, err := db.GetAllAds()
	if err != nil {
		log.Fatalf("Failed to get ads: %v", err)
	}

	if len(ads) == 0 {
		fmt.Println("No ads found in database")
		return
	}

	fmt.Printf("Found %d ads:\n\n", len(ads))
	for i, ad := range ads {
		fmt.Printf("%d. %s\n", i+1, ad.Title)
		fmt.Printf("   Address: %s\n", ad.Address)
		fmt.Printf("   Price: %d, Square: %d, Floor: %d\n", ad.Price, ad.Square, ad.Floor)
		fmt.Printf("   Updated: %s\n", ad.Updated)
		fmt.Printf("   Link: %s\n", ad.Link)
		fmt.Println()
	}
}

// showStats displays statistics about the ads in the database.
func showStats(db storage.Database) {
	ads, err := db.GetAllAds()
	if err != nil {
		log.Fatalf("Failed to get ads: %v", err)
	}

	if len(ads) == 0 {
		fmt.Println("No ads found in database")
		return
	}

	totalAds := len(ads)
	var totalPrice, totalSquare int
	var minPrice, maxPrice = ads[0].Price, ads[0].Price
	var minSquare, maxSquare = ads[0].Square, ads[0].Square

	priceRanges := map[string]int{
		"0-500":     0,
		"501-1000":  0,
		"1001-1500": 0,
		"1501-2000": 0,
		"2000+":     0,
	}

	for _, ad := range ads {
		totalPrice += ad.Price
		totalSquare += ad.Square

		if ad.Price < minPrice {
			minPrice = ad.Price
		}
		if ad.Price > maxPrice {
			maxPrice = ad.Price
		}

		if ad.Square < minSquare {
			minSquare = ad.Square
		}
		if ad.Square > maxSquare {
			maxSquare = ad.Square
		}

		switch {
		case ad.Price <= 500:
			priceRanges["0-500"]++
		case ad.Price <= 1000:
			priceRanges["501-1000"]++
		case ad.Price <= 1500:
			priceRanges["1001-1500"]++
		case ad.Price <= 2000:
			priceRanges["1501-2000"]++
		default:
			priceRanges["2000+"]++
		}
	}

	avgPrice := totalPrice / totalAds
	avgSquare := totalSquare / totalAds

	fmt.Println("=== Database Statistics ===")
	fmt.Printf("Total ads: %d\n\n", totalAds)

	fmt.Println("Price statistics:")
	fmt.Printf("  Average: %d\n", avgPrice)
	fmt.Printf("  Min: %d\n", minPrice)
	fmt.Printf("  Max: %d\n", maxPrice)
	fmt.Println()

	fmt.Println("Square statistics:")
	fmt.Printf("  Average: %d m²\n", avgSquare)
	fmt.Printf("  Min: %d m²\n", minSquare)
	fmt.Printf("  Max: %d m²\n", maxSquare)
	fmt.Println()

	fmt.Println("Price distribution:")
	for range_, count := range priceRanges {
		percentage := float64(count) / float64(totalAds) * 100
		fmt.Printf("  %s: %d (%.1f%%)\n", range_, count, percentage)
	}
}

// exportToCSV exports all ads from the database to a CSV file.
func exportToCSV(db storage.Database, filename string) {
	ads, err := db.GetAllAds()
	if err != nil {
		log.Fatalf("Failed to get ads: %v", err)
	}

	if len(ads) == 0 {
		fmt.Println("No ads found in database")
		return
	}

	err = storage.WriteAdsToCSV(filename, ads)
	if err != nil {
		log.Fatalf("Failed to export to CSV: %v", err)
	}

	fmt.Printf("Successfully exported %d ads to %s\n", len(ads), filename)
}

// clearDatabase clears all ads from the database after confirmation.
func clearDatabase(db storage.Database) {
	fmt.Print("Are you sure you want to clear all ads from the database? (y/N): ")
	var response string
	fmt.Scanln(&response)

	if response != "y" && response != "Y" {
		fmt.Println("Operation cancelled")
		return
	}

	err := db.Clear()
	if err != nil {
		log.Fatalf("Failed to clear ads: %v", err)
	}

	fmt.Println("Database cleared successfully.")
}
