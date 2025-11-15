package main

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"sync"

	"github.com/merlex/rental-ad-parser/internal/config"
	"github.com/merlex/rental-ad-parser/internal/fetcher"
	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/parser"
	"github.com/merlex/rental-ad-parser/internal/storage"
)

// selectParser returns the appropriate parser for a given URL.
// It checks the URL for known domains and returns the corresponding parser.
//
// Parameters:
//   - url: The URL to select a parser for.
//
// Returns:
//   - An implementation of the parser.AdParser interface, or nil if no parser is found.
func selectParser(url string) parser.AdParser {
	if strings.Contains(url, "myhome.ge") {
		return &parser.MyHomeParser{}
	}
	if strings.Contains(url, "ss.ge") {
		return &parser.SsGeParser{}
	}
	if strings.Contains(url, "avito") {
		return &parser.AvitoParser{}
	}
	return nil
}

// main is the entry point for the parser application.
// It loads the configuration, fetches and parses ads from the specified URLs,
// and saves the results to a database and/or CSV file.
func main() {
	log.Println("Starting parser...")

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	var allAds []model.Ad
	fetch := fetcher.NewFetcher(time.Duration(cfg.RequestTimeout)*time.Second, cfg.UserAgent)
	ctx := context.Background()

	adCh := make(chan []model.Ad, 10)
	var wg sync.WaitGroup

	for _, baseUrl := range cfg.Urls {
		parserImpl := selectParser(baseUrl)
		if parserImpl == nil {
			log.Printf("No parser for url: %s", baseUrl)
			continue
		}
		for i := 1; i <= cfg.Pages; i++ {
			url := baseUrl + "&page=" + strconv.Itoa(i)
			wg.Add(1)
			go func(url string, baseUrl string, page int) {
				defer wg.Done()
				ads, err := parserImpl.Parse(ctx, fetch, url)
				if err != nil {
					log.Printf("error parsing %s page %d: %v", baseUrl, page, err)
					return
				}
				adCh <- ads
			}(url, baseUrl, i)
		}
	}

	go func() {
		wg.Wait()
		close(adCh)
	}()

	for ads := range adCh {
		allAds = append(allAds, ads...)
	}

	if cfg.UseDatabase {
		db, err := storage.NewDatabase(cfg.Database)
		if err != nil {
			log.Fatalf("failed to connect to database: %v", err)
		}
		defer db.Close()

		err = db.SaveAds(allAds)
		if err != nil {
			log.Fatalf("failed to save ads to database: %v", err)
		}
		log.Printf("Saved %d ads to database", len(allAds))
	}

	if cfg.OutputFile != "" {
		err = storage.WriteAdsToCSV(cfg.OutputFile, allAds)
		if err != nil {
			log.Fatalf("failed to write CSV: %v", err)
		}
		log.Println("Results also saved to CSV:", cfg.OutputFile)
	}

	log.Printf("Parsing complete. Processed %d ads total", len(allAds))
}
