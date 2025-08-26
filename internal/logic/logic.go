package logic

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"discord-mini-bot/internal/config"
	"discord-mini-bot/internal/jokes"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// CooldownManager handles rate limiting for users and channels
type CooldownManager struct {
	mu               sync.RWMutex
	userCooldowns    map[string]time.Time
	channelCooldowns map[string]time.Time
	cooldownDuration time.Duration
}

// NewCooldownManager creates a new cooldown manager
func NewCooldownManager(cooldownSec int) *CooldownManager {
	return &CooldownManager{
		userCooldowns:    make(map[string]time.Time),
		channelCooldowns: make(map[string]time.Time),
		cooldownDuration: time.Duration(cooldownSec) * time.Second,
	}
}

// IsUserOnCooldown checks if a user is currently on cooldown
func (cm *CooldownManager) IsUserOnCooldown(userID string) bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if lastTime, exists := cm.userCooldowns[userID]; exists {
		return time.Since(lastTime) < cm.cooldownDuration
	}
	return false
}

// IsChannelOnCooldown checks if a channel is currently on cooldown
func (cm *CooldownManager) IsChannelOnCooldown(channelID string) bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if lastTime, exists := cm.channelCooldowns[channelID]; exists {
		return time.Since(lastTime) < cm.cooldownDuration
	}
	return false
}

// SetUserCooldown sets a cooldown for a user
func (cm *CooldownManager) SetUserCooldown(userID string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.userCooldowns[userID] = time.Now()
}

// SetChannelCooldown sets a cooldown for a channel
func (cm *CooldownManager) SetChannelCooldown(channelID string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.channelCooldowns[channelID] = time.Now()
}

// CleanupOldCooldowns removes expired cooldowns from memory
func (cm *CooldownManager) CleanupOldCooldowns() {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	now := time.Now()

	// Clean user cooldowns
	for userID, lastTime := range cm.userCooldowns {
		if now.Sub(lastTime) > cm.cooldownDuration {
			delete(cm.userCooldowns, userID)
		}
	}

	// Clean channel cooldowns
	for channelID, lastTime := range cm.channelCooldowns {
		if now.Sub(lastTime) > cm.cooldownDuration {
			delete(cm.channelCooldowns, channelID)
		}
	}
}

// BotLogic handles the main bot logic including probability and commands
type BotLogic struct {
	config          *config.Config
	cooldownManager *CooldownManager
	replyProb       float64
	mu              sync.RWMutex
}

// NewBotLogic creates a new bot logic instance
func NewBotLogic(cfg *config.Config) *BotLogic {
	logic := &BotLogic{
		config:          cfg,
		cooldownManager: NewCooldownManager(cfg.CooldownSec),
		replyProb:       cfg.ReplyProb,
	}

	// Start cleanup routine for cooldowns
	go logic.startCooldownCleanup()

	return logic
}

// startCooldownCleanup runs a background cleanup routine
func (bl *BotLogic) startCooldownCleanup() {
	ticker := time.NewTicker(5 * time.Minute) // Clean every 5 minutes
	defer ticker.Stop()

	for range ticker.C {
		bl.cooldownManager.CleanupOldCooldowns()
	}
}

// ShouldReplyRandomly determines if the bot should reply based on probability
func (bl *BotLogic) ShouldReplyRandomly() bool {
	bl.mu.RLock()
	prob := bl.replyProb
	bl.mu.RUnlock()

	return rng.Float64() < prob
}

// CanReply checks if the bot can reply considering cooldowns and channel whitelist
func (bl *BotLogic) CanReply(userID, channelID string) bool {
	// Check channel whitelist
	if !bl.config.IsChannelAllowed(channelID) {
		return false
	}

	// Check cooldowns
	if bl.cooldownManager.IsUserOnCooldown(userID) {
		return false
	}

	if bl.cooldownManager.IsChannelOnCooldown(channelID) {
		return false
	}

	return true
}

// SetCooldowns sets both user and channel cooldowns
func (bl *BotLogic) SetCooldowns(userID, channelID string) {
	bl.cooldownManager.SetUserCooldown(userID)
	bl.cooldownManager.SetChannelCooldown(channelID)
}

// GetReplyProbability returns the current reply probability
func (bl *BotLogic) GetReplyProbability() float64 {
	bl.mu.RLock()
	defer bl.mu.RUnlock()
	return bl.replyProb
}

// SetReplyProbability sets a new reply probability
func (bl *BotLogic) SetReplyProbability(prob float64) error {
	if prob < 0 || prob > 1 {
		return fmt.Errorf("probability must be between 0 and 1, got: %f", prob)
	}

	bl.mu.Lock()
	bl.replyProb = prob
	bl.mu.Unlock()

	return nil
}

// Command represents a bot command
type Command struct {
	Name        string
	Description string
	Handler     func(args []string) string
}

// GetCommands returns all available bot commands
func (bl *BotLogic) GetCommands() map[string]Command {
	return map[string]Command{
		"ping": {
			Name:        "ping",
			Description: "Responds with pong",
			Handler: func(args []string) string {
				return "pong! 🏓"
			},
		},
		"joke": {
			Name:        "joke",
			Description: "Tells a random joke",
			Handler: func(args []string) string {
				return jokes.GetRandomJoke()
			},
		},
		"meme": {
			Name:        "meme",
			Description: "Shares a random meme line",
			Handler: func(args []string) string {
				return jokes.GetRandomMeme()
			},
		},
		"prob": {
			Name:        "prob",
			Description: "Shows or sets the reply probability (0-1)",
			Handler: func(args []string) string {
				if len(args) == 0 {
					// Show current probability
					return fmt.Sprintf("Current reply probability: %.2f (%.1f%%)",
						bl.GetReplyProbability(), bl.GetReplyProbability()*100)
				}

				// Set new probability
				if len(args) != 1 {
					return "Usage: !prob [0.0-1.0]\nExample: !prob 0.15"
				}

				newProb, err := strconv.ParseFloat(args[0], 64)
				if err != nil {
					return "Invalid probability value. Use a number between 0 and 1."
				}

				if err := bl.SetReplyProbability(newProb); err != nil {
					return fmt.Sprintf("Error: %v", err)
				}

				return fmt.Sprintf("Reply probability updated to %.2f (%.1f%%) ✅",
					newProb, newProb*100)
			},
		},
		"help": {
			Name:        "help",
			Description: "Shows available commands",
			Handler: func(args []string) string {
				help := "🤖 **Available Commands:**\n"
				help += "`!ping` - Responds with pong\n"
				help += "`!joke` - Tells a random joke\n"
				help += "`!meme` - Shares a random meme line\n"
				help += "`!prob` - Shows current reply probability\n"
				help += "`!prob <value>` - Sets reply probability (0-1)\n"
				help += "`!help` - Shows this help message\n\n"
				help += "I also randomly reply to messages based on the probability setting! 🎲"
				return help
			},
		},
	}
}

// ParseCommand parses a message and returns the command and arguments
func (bl *BotLogic) ParseCommand(content string) (string, []string, bool) {
	content = strings.TrimSpace(content)

	// Check if message starts with command prefix
	if !strings.HasPrefix(content, bl.config.CommandPrefix) {
		return "", nil, false
	}

	// Remove prefix and split into parts
	content = strings.TrimPrefix(content, bl.config.CommandPrefix)
	parts := strings.Fields(content)

	if len(parts) == 0 {
		return "", nil, false
	}

	command := strings.ToLower(parts[0])
	args := parts[1:]

	return command, args, true
}

// HandleCommand processes a command and returns the response
func (bl *BotLogic) HandleCommand(command string, args []string) (string, bool) {
	commands := bl.GetCommands()

	if cmd, exists := commands[command]; exists {
		response := cmd.Handler(args)
		return response, true
	}

	return "", false
}

// GetRandomReply returns a random reply for non-command messages
func (bl *BotLogic) GetRandomReply() string {
	return jokes.GetRandomContent()
}
