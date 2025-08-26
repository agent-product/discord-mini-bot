package logic

import (
	"testing"
	"time"

	"discord-mini-bot/internal/config"
)

func TestCooldownManager(t *testing.T) {
	cm := NewCooldownManager(1) // 1 second cooldown

	userID := "user123"
	channelID := "channel456"

	t.Run("no initial cooldown", func(t *testing.T) {
		if cm.IsUserOnCooldown(userID) {
			t.Error("Expected no initial user cooldown")
		}
		if cm.IsChannelOnCooldown(channelID) {
			t.Error("Expected no initial channel cooldown")
		}
	})

	t.Run("cooldown after setting", func(t *testing.T) {
		cm.SetUserCooldown(userID)
		cm.SetChannelCooldown(channelID)

		if !cm.IsUserOnCooldown(userID) {
			t.Error("Expected user cooldown after setting")
		}
		if !cm.IsChannelOnCooldown(channelID) {
			t.Error("Expected channel cooldown after setting")
		}
	})

	t.Run("cooldown expires", func(t *testing.T) {
		// Wait for cooldown to expire
		time.Sleep(1100 * time.Millisecond) // Slightly more than 1 second

		if cm.IsUserOnCooldown(userID) {
			t.Error("Expected user cooldown to expire")
		}
		if cm.IsChannelOnCooldown(channelID) {
			t.Error("Expected channel cooldown to expire")
		}
	})
}

func TestBotLogic_Probability(t *testing.T) {
	cfg := &config.Config{
		ReplyProb:   0.0, // Start with 0% probability
		CooldownSec: 1,
	}
	bl := NewBotLogic(cfg)

	t.Run("zero probability never triggers", func(t *testing.T) {
		// Test multiple times to ensure it never triggers
		for i := 0; i < 100; i++ {
			if bl.ShouldReplyRandomly() {
				t.Error("Expected no random replies with 0% probability")
				break
			}
		}
	})

	t.Run("set probability to 100%", func(t *testing.T) {
		err := bl.SetReplyProbability(1.0)
		if err != nil {
			t.Fatalf("Unexpected error setting probability: %v", err)
		}

		// Should always trigger now
		for i := 0; i < 10; i++ {
			if !bl.ShouldReplyRandomly() {
				t.Error("Expected random reply with 100% probability")
				break
			}
		}
	})

	t.Run("invalid probability values", func(t *testing.T) {
		err := bl.SetReplyProbability(-0.1)
		if err == nil {
			t.Error("Expected error for negative probability")
		}

		err = bl.SetReplyProbability(1.1)
		if err == nil {
			t.Error("Expected error for probability > 1")
		}
	})

	t.Run("get probability", func(t *testing.T) {
		bl.SetReplyProbability(0.5)
		if bl.GetReplyProbability() != 0.5 {
			t.Errorf("Expected probability 0.5, got %f", bl.GetReplyProbability())
		}
	})
}

func TestBotLogic_CanReply(t *testing.T) {
	cfg := &config.Config{
		ChannelWhitelist: []string{"allowed_channel"},
		ReplyProb:        0.5,
		CooldownSec:      1,
	}
	bl := NewBotLogic(cfg)

	userID := "user123"
	allowedChannel := "allowed_channel"
	blockedChannel := "blocked_channel"

	t.Run("can reply to whitelisted channel", func(t *testing.T) {
		if !bl.CanReply(userID, allowedChannel) {
			t.Error("Expected to be able to reply to whitelisted channel")
		}
	})

	t.Run("cannot reply to non-whitelisted channel", func(t *testing.T) {
		if bl.CanReply(userID, blockedChannel) {
			t.Error("Expected not to be able to reply to non-whitelisted channel")
		}
	})

	t.Run("cannot reply during cooldown", func(t *testing.T) {
		// Set cooldown
		bl.SetCooldowns(userID, allowedChannel)

		if bl.CanReply(userID, allowedChannel) {
			t.Error("Expected not to be able to reply during cooldown")
		}
	})
}

func TestBotLogic_ParseCommand(t *testing.T) {
	cfg := &config.Config{
		CommandPrefix: "!",
		ReplyProb:     0.1,
		CooldownSec:   10,
	}
	bl := NewBotLogic(cfg)

	tests := []struct {
		input       string
		expectCmd   string
		expectArgs  []string
		expectValid bool
	}{
		{"!ping", "ping", []string{}, true},
		{"!joke arg1 arg2", "joke", []string{"arg1", "arg2"}, true},
		{"!PING", "ping", []string{}, true},              // Case insensitive
		{"  !prob 0.5  ", "prob", []string{"0.5"}, true}, // Trim spaces
		{"hello world", "", nil, false},
		{"!", "", nil, false},
		{"", "", nil, false},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			cmd, args, valid := bl.ParseCommand(test.input)

			if valid != test.expectValid {
				t.Errorf("Expected valid=%v, got %v", test.expectValid, valid)
			}
			if cmd != test.expectCmd {
				t.Errorf("Expected command '%s', got '%s'", test.expectCmd, cmd)
			}
			if len(args) != len(test.expectArgs) {
				t.Errorf("Expected %d args, got %d", len(test.expectArgs), len(args))
			} else {
				for i, expectedArg := range test.expectArgs {
					if args[i] != expectedArg {
						t.Errorf("Expected arg[%d]='%s', got '%s'", i, expectedArg, args[i])
					}
				}
			}
		})
	}
}

func TestBotLogic_HandleCommand(t *testing.T) {
	cfg := &config.Config{
		CommandPrefix: "!",
		ReplyProb:     0.1,
		CooldownSec:   10,
	}
	bl := NewBotLogic(cfg)

	t.Run("ping command", func(t *testing.T) {
		response, handled := bl.HandleCommand("ping", []string{})
		if !handled {
			t.Error("Expected ping command to be handled")
		}
		if response != "pong! 🏓" {
			t.Errorf("Expected 'pong! 🏓', got '%s'", response)
		}
	})

	t.Run("prob command without args", func(t *testing.T) {
		response, handled := bl.HandleCommand("prob", []string{})
		if !handled {
			t.Error("Expected prob command to be handled")
		}
		// Should contain current probability
		if response == "" {
			t.Error("Expected non-empty response for prob command")
		}
	})

	t.Run("prob command with valid arg", func(t *testing.T) {
		response, handled := bl.HandleCommand("prob", []string{"0.25"})
		if !handled {
			t.Error("Expected prob command to be handled")
		}
		if bl.GetReplyProbability() != 0.25 {
			t.Errorf("Expected probability to be set to 0.25, got %f", bl.GetReplyProbability())
		}
		// Response should confirm the update
		if response == "" {
			t.Error("Expected non-empty response for prob set command")
		}
	})

	t.Run("unknown command", func(t *testing.T) {
		_, handled := bl.HandleCommand("unknown", []string{})
		if handled {
			t.Error("Expected unknown command not to be handled")
		}
	})

	t.Run("joke command", func(t *testing.T) {
		response, handled := bl.HandleCommand("joke", []string{})
		if !handled {
			t.Error("Expected joke command to be handled")
		}
		if response == "" {
			t.Error("Expected non-empty response for joke command")
		}
	})

	t.Run("meme command", func(t *testing.T) {
		response, handled := bl.HandleCommand("meme", []string{})
		if !handled {
			t.Error("Expected meme command to be handled")
		}
		if response == "" {
			t.Error("Expected non-empty response for meme command")
		}
	})

	t.Run("help command", func(t *testing.T) {
		response, handled := bl.HandleCommand("help", []string{})
		if !handled {
			t.Error("Expected help command to be handled")
		}
		if response == "" {
			t.Error("Expected non-empty response for help command")
		}
	})
}
