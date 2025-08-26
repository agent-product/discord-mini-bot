package jokes

import (
	"testing"
)

func TestGetRandomJoke(t *testing.T) {
	joke := GetRandomJoke()
	if joke == "" {
		t.Error("Expected non-empty joke")
	}

	// Test that it returns different jokes (run multiple times)
	jokes := make(map[string]bool)
	for i := 0; i < 50; i++ {
		joke := GetRandomJoke()
		jokes[joke] = true
	}

	// Should have gotten at least a few different jokes
	if len(jokes) < 3 {
		t.Errorf("Expected at least 3 different jokes, got %d", len(jokes))
	}
}

func TestGetRandomMeme(t *testing.T) {
	meme := GetRandomMeme()
	if meme == "" {
		t.Error("Expected non-empty meme")
	}

	// Test that it returns different memes
	memes := make(map[string]bool)
	for i := 0; i < 50; i++ {
		meme := GetRandomMeme()
		memes[meme] = true
	}

	// Should have gotten at least a few different memes
	if len(memes) < 3 {
		t.Errorf("Expected at least 3 different memes, got %d", len(memes))
	}
}

func TestGetRandomEmoji(t *testing.T) {
	emoji := GetRandomEmoji()
	if emoji == "" {
		t.Error("Expected non-empty emoji")
	}

	// Test that it returns different emojis
	emojis := make(map[string]bool)
	for i := 0; i < 50; i++ {
		emoji := GetRandomEmoji()
		emojis[emoji] = true
	}

	// Should have gotten at least a few different emojis
	if len(emojis) < 3 {
		t.Errorf("Expected at least 3 different emojis, got %d", len(emojis))
	}
}

func TestGetRandomContent(t *testing.T) {
	content := GetRandomContent()
	if content == "" {
		t.Error("Expected non-empty content")
	}

	// Test that it returns varied content
	contents := make(map[string]bool)
	for i := 0; i < 100; i++ {
		content := GetRandomContent()
		contents[content] = true
	}

	// Should have gotten at least several different pieces of content
	if len(contents) < 10 {
		t.Errorf("Expected at least 10 different content pieces, got %d", len(contents))
	}
}

func TestGetRandomEmojiReaction(t *testing.T) {
	reaction := GetRandomEmojiReaction()
	if reaction == "" {
		t.Error("Expected non-empty emoji reaction")
	}

	// Test that it returns different reactions
	reactions := make(map[string]bool)
	for i := 0; i < 50; i++ {
		reaction := GetRandomEmojiReaction()
		reactions[reaction] = true
	}

	// Should have gotten at least a few different reactions
	if len(reactions) < 3 {
		t.Errorf("Expected at least 3 different reactions, got %d", len(reactions))
	}
}

func TestCollectionSizes(t *testing.T) {
	if len(Jokes) < 20 {
		t.Errorf("Expected at least 20 jokes, got %d", len(Jokes))
	}

	if len(Memes) < 20 {
		t.Errorf("Expected at least 20 memes, got %d", len(Memes))
	}

	if len(Emojis) < 20 {
		t.Errorf("Expected at least 20 emojis, got %d", len(Emojis))
	}
}

func TestEmptyCollectionHandling(t *testing.T) {
	// Save original collections
	originalJokes := Jokes
	originalMemes := Memes
	originalEmojis := Emojis

	// Test with empty collections
	defer func() {
		Jokes = originalJokes
		Memes = originalMemes
		Emojis = originalEmojis
	}()

	// Test empty jokes
	Jokes = []string{}
	joke := GetRandomJoke()
	if joke == "" {
		t.Error("Expected fallback message for empty jokes")
	}

	// Test empty memes
	Memes = []string{}
	meme := GetRandomMeme()
	if meme == "" {
		t.Error("Expected fallback message for empty memes")
	}

	// Test empty emojis
	Emojis = []string{}
	emoji := GetRandomEmoji()
	if emoji == "" {
		t.Error("Expected fallback emoji for empty collection")
	}
}
