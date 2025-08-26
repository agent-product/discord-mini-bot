package bot

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"

	"discord-mini-bot/internal/config"
	"discord-mini-bot/internal/logic"
)

// Bot represents the Discord bot instance
type Bot struct {
	session *discordgo.Session
	config  *config.Config
	logic   *logic.BotLogic
	ctx     context.Context
	cancel  context.CancelFunc
}

// New creates a new Discord bot instance
func New(cfg *config.Config) (*Bot, error) {
	// Create Discord session
	session, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create Discord session: %v", err)
	}

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())

	// Create bot logic
	botLogic := logic.NewBotLogic(cfg)

	bot := &Bot{
		session: session,
		config:  cfg,
		logic:   botLogic,
		ctx:     ctx,
		cancel:  cancel,
	}

	// Set up event handlers
	bot.setupHandlers()

	return bot, nil
}

// setupHandlers configures Discord event handlers
func (b *Bot) setupHandlers() {
	// Ready handler
	b.session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Bot is ready! Logged in as: %s#%s", r.User.Username, r.User.Discriminator)
		log.Printf("Bot is in %d servers", len(r.Guilds))

		// Set bot status
		err := s.UpdateGameStatus(0, "!help for commands 🤖")
		if err != nil {
			log.Printf("Failed to set bot status: %v", err)
		}
	})

	// Guild join handler
	b.session.AddHandler(func(s *discordgo.Session, g *discordgo.GuildCreate) {
		if g.Guild.Unavailable {
			return
		}
		log.Printf("Joined server: %s (ID: %s) with %d members",
			g.Guild.Name, g.Guild.ID, g.Guild.MemberCount)
	})

	// Message handler
	b.session.AddHandler(b.handleMessage)

	// Set intents
	b.session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsDirectMessages
}

// handleMessage processes incoming Discord messages
func (b *Bot) handleMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Ignore messages from bots (including ourselves)
	if m.Author.Bot {
		return
	}

	// Ignore empty messages
	if strings.TrimSpace(m.Content) == "" {
		return
	}

	// Handle with panic recovery
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in message handler: %v", r)
		}
	}()

	// Check if we can reply (cooldowns, whitelist, etc.)
	if !b.logic.CanReply(m.Author.ID, m.ChannelID) {
		return
	}

	// Parse potential command
	command, args, isCommand := b.logic.ParseCommand(m.Content)

	if isCommand {
		// Handle command
		b.handleCommand(s, m, command, args)
	} else {
		// Handle regular message (random reply)
		b.handleRegularMessage(s, m)
	}
}

// handleCommand processes bot commands
func (b *Bot) handleCommand(s *discordgo.Session, m *discordgo.MessageCreate, command string, args []string) {
	log.Printf("Command received from %s in %s: %s %v",
		m.Author.Username, m.ChannelID, command, args)

	// Handle command
	response, handled := b.logic.HandleCommand(command, args)

	if !handled {
		response = fmt.Sprintf("Unknown command: `%s`. Use `!help` to see available commands.", command)
	}

	// Send response
	if err := b.sendMessage(s, m.ChannelID, response); err != nil {
		log.Printf("Failed to send command response: %v", err)
		return
	}

	// Set cooldowns after successful response
	b.logic.SetCooldowns(m.Author.ID, m.ChannelID)
}

// handleRegularMessage processes non-command messages for random replies
func (b *Bot) handleRegularMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Check if we should reply randomly
	if !b.logic.ShouldReplyRandomly() {
		return
	}

	log.Printf("Random reply triggered for message from %s in %s",
		m.Author.Username, m.ChannelID)

	// Get random reply
	reply := b.logic.GetRandomReply()

	// Send reply
	if err := b.sendMessage(s, m.ChannelID, reply); err != nil {
		log.Printf("Failed to send random reply: %v", err)
		return
	}

	// Set cooldowns after successful reply
	b.logic.SetCooldowns(m.Author.ID, m.ChannelID)
}

// sendMessage sends a message to a Discord channel with error handling
func (b *Bot) sendMessage(s *discordgo.Session, channelID, content string) error {
	// Limit message length (Discord has a 2000 character limit)
	if len(content) > 2000 {
		content = content[:1997] + "..."
	}

	_, err := s.ChannelMessageSend(channelID, content)
	if err != nil {
		return fmt.Errorf("failed to send message to channel %s: %v", channelID, err)
	}

	return nil
}

// Start starts the Discord bot
func (b *Bot) Start() error {
	log.Println("Starting Discord bot...")

	// Open Discord session
	if err := b.session.Open(); err != nil {
		return fmt.Errorf("failed to open Discord session: %v", err)
	}

	log.Println("Discord bot started successfully! Press Ctrl+C to stop.")

	// Wait for interrupt signal
	b.waitForShutdown()

	return nil
}

// Stop gracefully stops the Discord bot
func (b *Bot) Stop() error {
	log.Println("Shutting down Discord bot...")

	// Cancel context
	b.cancel()

	// Close Discord session
	if err := b.session.Close(); err != nil {
		log.Printf("Error closing Discord session: %v", err)
		return err
	}

	log.Println("Discord bot stopped successfully.")
	return nil
}

// waitForShutdown waits for interrupt signals and handles graceful shutdown
func (b *Bot) waitForShutdown() {
	// Create channel to receive OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Wait for signal or context cancellation
	select {
	case sig := <-sigChan:
		log.Printf("Received signal: %v", sig)
	case <-b.ctx.Done():
		log.Println("Context cancelled")
	}

	// Graceful shutdown with timeout
	log.Println("Initiating graceful shutdown...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	// Create a channel to signal shutdown completion
	done := make(chan error, 1)

	go func() {
		done <- b.Stop()
	}()

	// Wait for shutdown completion or timeout
	select {
	case err := <-done:
		if err != nil {
			log.Printf("Error during shutdown: %v", err)
		}
	case <-shutdownCtx.Done():
		log.Println("Shutdown timeout reached, forcing exit")
	}
}

// GetStats returns bot statistics
func (b *Bot) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})

	if b.session != nil && b.session.State != nil {
		stats["guilds"] = len(b.session.State.Guilds)
		stats["user"] = b.session.State.User.Username
		stats["ready"] = b.session.State.Ready
	}

	stats["reply_probability"] = b.logic.GetReplyProbability()
	stats["cooldown_seconds"] = b.config.CooldownSec
	stats["command_prefix"] = b.config.CommandPrefix

	if len(b.config.ChannelWhitelist) > 0 {
		stats["whitelisted_channels"] = len(b.config.ChannelWhitelist)
	} else {
		stats["whitelisted_channels"] = "all"
	}

	return stats
}
