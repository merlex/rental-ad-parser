package main

import (
	"context"
	"flag"
	"log"
	"strconv"
	"strings"
	"time"

	"sync"

	"github.com/merlex/rental-ad-parser/internal/config"
	"github.com/merlex/rental-ad-parser/internal/fetcher"
	"github.com/merlex/rental-ad-parser/internal/model"
	"github.com/merlex/rental-ad-parser/internal/notifier"
	"github.com/merlex/rental-ad-parser/internal/parser"
	"github.com/merlex/rental-ad-parser/internal/storage"
)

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

func main() {
	var configPath = flag.String("config", "config.yaml", "Path to config file")
	flag.Parse()

	log.Printf("Starting Rental Ad Parser...")
	log.Printf("Config file: %s", *configPath)

	// Загружаем конфигурацию
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	var allAds []model.Ad
	fetch := fetcher.NewFetcher(time.Duration(cfg.RequestTimeout)*time.Second, cfg.UserAgent)
	ctx := context.Background()

	adCh := make(chan []model.Ad, 10)
	var wg sync.WaitGroup

	var tgNotifier *notifier.TelegramNotifier
	if cfg.Telegram.Enabled {
		var err error
		tgNotifier, err = notifier.NewTelegramNotifier(cfg.Telegram.BotToken, cfg.Telegram.ChannelID)
		if err != nil {
			log.Printf("failed to initialize Telegram notifier: %v", err)
			tgNotifier = nil // Disable notifier if initialization fails
		}
	}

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
				// Можно добавить time.Sleep(2 * time.Second) если нужно ограничить скорость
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

	// Сохранение в базу данных, если включено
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

		if tgNotifier != nil {
			// Получаем последние 10 объявлений из базы данных
			latestAds, err := db.GetLatestAds(10)
			if err != nil {
				log.Printf("failed to get latest ads from database for Telegram: %v", err)
			} else {
				log.Printf("Sending %d latest ads to Telegram...", len(latestAds))
				err = tgNotifier.SendAds(latestAds)
				if err != nil {
					log.Printf("failed to send ads to Telegram: %v", err)
				}
			}
		}
	} else if tgNotifier != nil && len(allAds) > 0 {
		// Если база данных не используется, но Telegram включен, отправляем все спаршенные объявления (до 10)
		numToSend := 10
		if len(allAds) < numToSend {
			numToSend = len(allAds)
		}
		latestParsedAds := allAds[len(allAds)-numToSend:] // Берем последние 'numToSend' из спаршенных
		log.Printf("Sending %d latest parsed ads to Telegram (database not used)...", len(latestParsedAds))
		err = tgNotifier.SendAds(latestParsedAds)
		if err != nil {
			log.Printf("failed to send ads to Telegram: %v", err)
		}
	}

	// Сохранение в CSV файл (опционально, если указан output_file)
	if cfg.OutputFile != "" {
		err = storage.WriteAdsToCSV(cfg.OutputFile, allAds)
		if err != nil {
			log.Fatalf("failed to write CSV: %v", err)
		}
		log.Println("Results also saved to CSV:", cfg.OutputFile)
	}

	log.Printf("Parsing complete. Processed %d ads total", len(allAds))
}
