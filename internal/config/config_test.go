package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Save original env vars
	originalToken := os.Getenv("DISCORD_TOKEN")
	originalProb := os.Getenv("REPLY_PROB")
	originalCooldown := os.Getenv("COOLDOWN_SEC")
	originalWhitelist := os.Getenv("CHANNEL_WHITELIST")

	// Clean up after test
	defer func() {
		os.Setenv("DISCORD_TOKEN", originalToken)
		os.Setenv("REPLY_PROB", originalProb)
		os.Setenv("COOLDOWN_SEC", originalCooldown)
		os.Setenv("CHANNEL_WHITELIST", originalWhitelist)
	}()

	t.Run("missing discord token", func(t *testing.T) {
		os.Unsetenv("DISCORD_TOKEN")
		_, err := Load()
		if err == nil {
			t.Error("Expected error when DISCORD_TOKEN is missing")
		}
	})

	t.Run("valid configuration with defaults", func(t *testing.T) {
		os.Setenv("DISCORD_TOKEN", "test_token")
		os.Unsetenv("REPLY_PROB")
		os.Unsetenv("COOLDOWN_SEC")
		os.Unsetenv("CHANNEL_WHITELIST")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if cfg.DiscordToken != "test_token" {
			t.Errorf("Expected token 'test_token', got '%s'", cfg.DiscordToken)
		}
		if cfg.ReplyProb != 0.1 {
			t.Errorf("Expected default reply prob 0.1, got %f", cfg.ReplyProb)
		}
		if cfg.CooldownSec != 10 {
			t.Errorf("Expected default cooldown 10, got %d", cfg.CooldownSec)
		}
		if len(cfg.ChannelWhitelist) != 0 {
			t.Errorf("Expected empty whitelist, got %v", cfg.ChannelWhitelist)
		}
	})

	t.Run("custom configuration", func(t *testing.T) {
		os.Setenv("DISCORD_TOKEN", "custom_token")
		os.Setenv("REPLY_PROB", "0.25")
		os.Setenv("COOLDOWN_SEC", "15")
		os.Setenv("CHANNEL_WHITELIST", "123,456,789")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}

		if cfg.ReplyProb != 0.25 {
			t.Errorf("Expected reply prob 0.25, got %f", cfg.ReplyProb)
		}
		if cfg.CooldownSec != 15 {
			t.Errorf("Expected cooldown 15, got %d", cfg.CooldownSec)
		}
		expectedWhitelist := []string{"123", "456", "789"}
		if len(cfg.ChannelWhitelist) != len(expectedWhitelist) {
			t.Errorf("Expected whitelist length %d, got %d", len(expectedWhitelist), len(cfg.ChannelWhitelist))
		}
		for i, expected := range expectedWhitelist {
			if cfg.ChannelWhitelist[i] != expected {
				t.Errorf("Expected whitelist[%d] = '%s', got '%s'", i, expected, cfg.ChannelWhitelist[i])
			}
		}
	})

	t.Run("invalid reply probability", func(t *testing.T) {
		os.Setenv("DISCORD_TOKEN", "test_token")
		os.Setenv("REPLY_PROB", "1.5")

		_, err := Load()
		if err == nil {
			t.Error("Expected error for invalid reply probability")
		}
	})

	t.Run("negative cooldown", func(t *testing.T) {
		os.Setenv("DISCORD_TOKEN", "test_token")
		os.Setenv("COOLDOWN_SEC", "-5")

		_, err := Load()
		if err == nil {
			t.Error("Expected error for negative cooldown")
		}
	})
}

func TestIsChannelAllowed(t *testing.T) {
	t.Run("no whitelist allows all", func(t *testing.T) {
		cfg := &Config{ChannelWhitelist: []string{}}
		if !cfg.IsChannelAllowed("123") {
			t.Error("Expected channel to be allowed when no whitelist is set")
		}
	})

	t.Run("whitelist allows only specified channels", func(t *testing.T) {
		cfg := &Config{ChannelWhitelist: []string{"123", "456"}}

		if !cfg.IsChannelAllowed("123") {
			t.Error("Expected whitelisted channel to be allowed")
		}
		if !cfg.IsChannelAllowed("456") {
			t.Error("Expected whitelisted channel to be allowed")
		}
		if cfg.IsChannelAllowed("789") {
			t.Error("Expected non-whitelisted channel to be denied")
		}
	})
}
