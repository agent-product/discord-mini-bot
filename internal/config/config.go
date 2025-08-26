package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// Config holds all configuration for the Discord bot
type Config struct {
	DiscordToken     string
	ChannelWhitelist []string
	ReplyProb        float64
	CooldownSec      int
	CommandPrefix    string
}

// Load reads configuration from environment variables with sensible defaults
func Load() (*Config, error) {
	cfg := &Config{
		CommandPrefix: "!",
		ReplyProb:     0.1, // Default 10% chance
		CooldownSec:   10,  // Default 10 seconds
	}

	// Required: Discord token
	cfg.DiscordToken = os.Getenv("DISCORD_TOKEN")
	if cfg.DiscordToken == "" {
		return nil, fmt.Errorf("DISCORD_TOKEN environment variable is required")
	}

	// Optional: Channel whitelist
	if whitelist := os.Getenv("CHANNEL_WHITELIST"); whitelist != "" {
		cfg.ChannelWhitelist = strings.Split(whitelist, ",")
		// Trim spaces from each channel ID
		for i, ch := range cfg.ChannelWhitelist {
			cfg.ChannelWhitelist[i] = strings.TrimSpace(ch)
		}
	}

	// Optional: Reply probability
	if probStr := os.Getenv("REPLY_PROB"); probStr != "" {
		prob, err := strconv.ParseFloat(probStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid REPLY_PROB value: %v", err)
		}
		if prob < 0 || prob > 1 {
			return nil, fmt.Errorf("REPLY_PROB must be between 0 and 1, got: %f", prob)
		}
		cfg.ReplyProb = prob
	}

	// Optional: Cooldown seconds
	if cooldownStr := os.Getenv("COOLDOWN_SEC"); cooldownStr != "" {
		cooldown, err := strconv.Atoi(cooldownStr)
		if err != nil {
			return nil, fmt.Errorf("invalid COOLDOWN_SEC value: %v", err)
		}
		if cooldown < 0 {
			return nil, fmt.Errorf("COOLDOWN_SEC must be non-negative, got: %d", cooldown)
		}
		cfg.CooldownSec = cooldown
	}

	return cfg, nil
}

// Print logs the configuration (masking sensitive data)
func (c *Config) Print() {
	maskedToken := "***MASKED***"
	if len(c.DiscordToken) > 0 {
		maskedToken = c.DiscordToken[:4] + "..." + c.DiscordToken[len(c.DiscordToken)-4:]
	}

	log.Printf("Discord Bot Configuration:")
	log.Printf("  Token: %s", maskedToken)
	log.Printf("  Reply Probability: %.2f", c.ReplyProb)
	log.Printf("  Cooldown: %d seconds", c.CooldownSec)
	log.Printf("  Command Prefix: %s", c.CommandPrefix)

	if len(c.ChannelWhitelist) > 0 {
		log.Printf("  Channel Whitelist: %v", c.ChannelWhitelist)
	} else {
		log.Printf("  Channel Whitelist: All channels (no restrictions)")
	}
}

// IsChannelAllowed checks if a channel ID is in the whitelist
// Returns true if no whitelist is configured or if the channel is whitelisted
func (c *Config) IsChannelAllowed(channelID string) bool {
	if len(c.ChannelWhitelist) == 0 {
		return true // No whitelist means all channels are allowed
	}

	for _, allowedID := range c.ChannelWhitelist {
		if allowedID == channelID {
			return true
		}
	}
	return false
}
