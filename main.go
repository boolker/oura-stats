package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/yourusername/oura-stats/config"
	"github.com/yourusername/oura-stats/oura"
	"github.com/yourusername/oura-stats/storage"
)

func main() {
	log.Println("Starting Oura Stats Fetcher...")

	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	client := oura.NewClient(cfg.OuraAPIToken)
	store, err := storage.New(cfg.DataDirectory)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	log.Printf("Configuration loaded:")
	log.Printf("  - Data directory: %s", cfg.DataDirectory)
	log.Printf("  - Fetch interval: %v", cfg.FetchInterval)
	log.Printf("  - Date range: %s to %s", cfg.StartDate, cfg.EndDate)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	ticker := time.NewTicker(cfg.FetchInterval)
	defer ticker.Stop()

	fetchData(client, store, cfg)

	log.Printf("Next fetch scheduled in %v", cfg.FetchInterval)

	for {
		select {
		case <-ticker.C:
			fetchData(client, store, cfg)
			log.Printf("Next fetch scheduled in %v", cfg.FetchInterval)
		case <-sigChan:
			log.Println("Shutting down gracefully...")
			return
		}
	}
}

func fetchData(client *oura.Client, store *storage.Storage, cfg *config.Config) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	log.Printf("[%s] Fetching Oura data for period: %s to %s", timestamp, cfg.StartDate, cfg.EndDate)

	log.Println("  - Fetching daily activity...")
	activity, err := client.GetDailyActivity(cfg.StartDate, cfg.EndDate)
	if err != nil {
		log.Printf("ERROR: Failed to fetch daily activity: %v", err)
	} else {
		if err := store.SaveData("daily_activity", activity); err != nil {
			log.Printf("ERROR: Failed to save daily activity: %v", err)
		} else {
			log.Printf("    ✓ Saved %d daily activity records", len(activity))
		}
	}

	log.Println("  - Fetching sleep data...")
	sleep, err := client.GetSleep(cfg.StartDate, cfg.EndDate)
	if err != nil {
		log.Printf("ERROR: Failed to fetch sleep data: %v", err)
	} else {
		if err := store.SaveData("sleep", sleep); err != nil {
			log.Printf("ERROR: Failed to save sleep data: %v", err)
		} else {
			log.Printf("    ✓ Saved %d sleep records", len(sleep))
		}
	}

	log.Println("  - Fetching heart rate data...")
	heartRate, err := client.GetHeartRate(cfg.StartDate, cfg.EndDate)
	if err != nil {
		log.Printf("ERROR: Failed to fetch heart rate data: %v", err)
	} else {
		if err := store.SaveData("heart_rate", heartRate); err != nil {
			log.Printf("ERROR: Failed to save heart rate data: %v", err)
		} else {
			log.Printf("    ✓ Saved %d heart rate records", len(heartRate))
		}
	}

	log.Println("Data fetch completed successfully!")
}
