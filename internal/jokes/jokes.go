package jokes

import (
	"math/rand"
	"time"
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

// Jokes contains a collection of text jokes
var Jokes = []string{
	"Why don't scientists trust atoms? Because they make up everything!",
	"I told my wife she was drawing her eyebrows too high. She looked surprised.",
	"Why don't skeletons fight each other? They don't have the guts.",
	"I invented a new word: Plagiarism!",
	"Why did the scarecrow win an award? He was outstanding in his field!",
	"I'm reading a book about anti-gravity. It's impossible to put down!",
	"Did you hear about the mathematician who's afraid of negative numbers? He'll stop at nothing to avoid them!",
	"Why do we never tell secrets on a farm? Because the potatoes have eyes and the corn has ears!",
	"What do you call a fake noodle? An impasta!",
	"Why did the coffee file a police report? It got mugged!",
	"I used to hate facial hair, but then it grew on me.",
	"Why don't programmers like nature? It has too many bugs.",
	"What's the best thing about Switzerland? I don't know, but the flag is a big plus.",
	"Why did the bicycle fall over? Because it was two-tired!",
	"What do you call a bear with no teeth? A gummy bear!",
	"Why don't eggs tell jokes? They'd crack each other up!",
	"What's orange and sounds like a parrot? A carrot!",
	"Why did the cookie go to the doctor? Because it felt crumbly!",
	"What do you call a sleeping bull? A bulldozer!",
	"Why don't scientists trust stairs? Because they're always up to something!",
	"I'm terrified of elevators, so I'm going to start taking steps to avoid them.",
	"What did the ocean say to the beach? Nothing, it just waved!",
	"Why did the golfer bring two pairs of pants? In case he got a hole in one!",
	"What do you call a dinosaur that crashes his car? Tyrannosaurus Wrecks!",
	"Why don't some couples go to the gym? Because some relationships don't work out!",
}

// Memes contains meme-worthy one-liners and references
var Memes = []string{
	"This is fine. 🔥☕🔥",
	"Stonks 📈",
	"To the moon! 🚀🌙",
	"It's free real estate 🏠",
	"But wait, there's more!",
	"I see this as an absolute win!",
	"Outstanding move!",
	"Task failed successfully ✅❌",
	"Press F to pay respects",
	"Big brain time 🧠",
	"Confused stonks 📉❓",
	"Always has been 👨‍🚀🔫👨‍🚀",
	"Number 15: Burger King Foot Lettuce",
	"We don't do that here",
	"I'm gonna do what's called a pro gamer move",
	"Parkour! 🤸‍♂️",
	"And I took that personally",
	"Perfectly balanced, as all things should be",
	"Reality is often disappointing",
	"I am inevitable",
	"69 nice 😎",
	"420 blaze it 🌿",
	"Sus 😳",
	"When the imposter is sus! 📮",
	"Amogus",
}

// Emojis contains various emoji reactions
var Emojis = []string{
	"😂", "🤣", "😭", "💀", "😎", "🔥", "💯", "👀", "🤔", "🙄",
	"😴", "🤯", "😵", "🥴", "🤪", "😜", "🤭", "😏", "😤", "🥵",
	"🥶", "😱", "🤡", "👻", "💩", "🤖", "👽", "🦄", "🐸", "🦆",
	"🎯", "🎪", "🎭", "🎨", "🎵", "⚡", "☄️", "🌈", "🔮", "🎲",
	"🍕", "🍔", "🌮", "🍩", "🍪", "🎂", "☕", "🧋", "🍺", "🥃",
}

// GetRandomJoke returns a random joke from the jokes collection
func GetRandomJoke() string {
	if len(Jokes) == 0 {
		return "I'm all out of jokes! 😅"
	}
	return Jokes[rng.Intn(len(Jokes))]
}

// GetRandomMeme returns a random meme line from the memes collection
func GetRandomMeme() string {
	if len(Memes) == 0 {
		return "No memes found! This is not the way 😔"
	}
	return Memes[rng.Intn(len(Memes))]
}

// GetRandomEmoji returns a random emoji from the emoji collection
func GetRandomEmoji() string {
	if len(Emojis) == 0 {
		return "🤷‍♂️"
	}
	return Emojis[rng.Intn(len(Emojis))]
}

// GetRandomContent returns random content from any of the collections
// This is used for random replies when probability triggers
func GetRandomContent() string {
	contentTypes := []func() string{
		GetRandomJoke,
		GetRandomMeme,
		GetRandomEmoji,
	}

	// Sometimes combine emoji with joke/meme (20% chance)
	if rng.Float64() < 0.2 {
		if rng.Float64() < 0.5 {
			return GetRandomJoke() + " " + GetRandomEmoji()
		} else {
			return GetRandomMeme() + " " + GetRandomEmoji()
		}
	}

	// Otherwise return single content type
	randomType := contentTypes[rng.Intn(len(contentTypes))]
	return randomType()
}

// GetRandomEmojiReaction returns a random emoji suitable for reactions
func GetRandomEmojiReaction() string {
	reactions := []string{
		"😂", "🤣", "😎", "🔥", "💯", "👀", "🤔", "😜", "😏", "🤯",
		"💀", "🙄", "🤪", "🎯", "⚡", "🌈", "🎲", "👻", "🤡", "🦄",
	}

	return reactions[rng.Intn(len(reactions))]
}
