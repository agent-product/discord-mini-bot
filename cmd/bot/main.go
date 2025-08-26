package main

import (
	"log"
	"os"

	"discord-mini-bot/internal/bot"
	"discord-mini-bot/internal/config"
)

func main() {
	// Set up logging
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetOutput(os.Stdout)

	log.Println("🤖 Discord Mini Bot Starting...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Print configuration (with masked sensitive data)
	cfg.Print()

	// Create bot instance
	discordBot, err := bot.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	// Start bot (this blocks until shutdown)
	if err := discordBot.Start(); err != nil {
		log.Fatalf("Bot encountered an error: %v", err)
	}

	log.Println("Bot shutdown complete. Goodbye! 👋")
}
