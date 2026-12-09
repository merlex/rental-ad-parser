package main

import (
	"flag"
	"log"

	"github.com/merlex/rental-ad-parser/internal/config"
	"github.com/merlex/rental-ad-parser/internal/notifier"
	"github.com/merlex/rental-ad-parser/internal/storage"
)

func main() {
	var configPath = flag.String("config", "config.yaml", "Path to config file")
	flag.Parse()

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if !cfg.UseDatabase {
		log.Fatal("Database must be enabled to run telegram notifier. Set 'use_database: true' in config.")
	}

	db, err := storage.NewDatabase(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	ads, err := db.GetLatestAds(10)
	if err != nil {
		log.Fatalf("Failed to get latest ads: %v", err)
	}

	tn, err := notifier.NewTelegramNotifier(cfg.Telegram.BotToken, cfg.Telegram.ChannelID)
	if err != nil {
		log.Fatalf("Failed to create telegram notifier: %v", err)
	}

	if err := tn.SendAds(ads); err != nil {
		log.Fatalf("Failed to send ads to telegram: %v", err)
	}

	log.Println("Successfully sent latest 10 ads to Telegram.")
}
