# Discord Mini Bot 🤖

A fun Discord bot written in Go that randomly replies with jokes, memes, and emojis. Perfect for adding some humor to your Discord servers!

## Features

- **Random Replies**: Responds to messages with configurable probability
- **Funny Content**: Large collection of jokes, memes, and emojis
- **Commands**: Simple prefix-based commands (`!ping`, `!joke`, `!meme`, etc.)
- **Rate Limiting**: Per-user and per-channel cooldowns to prevent spam
- **Channel Whitelist**: Optional channel restrictions
- **Graceful Shutdown**: Proper signal handling and cleanup

## Quick Start

### 1. Create a Discord Bot

1. Go to the [Discord Developer Portal](https://discord.com/developers/applications)
2. Click "New Application" and give it a name
3. Go to the "Bot" section in the sidebar
4. Click "Add Bot"
5. Copy the bot token (you'll need this for `DISCORD_TOKEN`)

### 2. Invite the Bot to Your Server

Create an invite URL with these permissions:
- **Scopes**: `bot`
- **Bot Permissions**: 
  - Send Messages
  - Read Message History
  - Use Slash Commands (optional)

Example invite URL:
```
https://discord.com/api/oauth2/authorize?client_id=YOUR_BOT_CLIENT_ID&permissions=3072&scope=bot
```

Replace `YOUR_BOT_CLIENT_ID` with your bot's Client ID from the OAuth2 section.

### 3. Run the Bot

#### Local Development

```bash
# Clone the repository
git clone <repository-url>
cd discord-mini-bot

# Set environment variables
export DISCORD_TOKEN="your_bot_token_here"
export REPLY_PROB=0.15
export COOLDOWN_SEC=10

# Run the bot
go run ./cmd/bot
```

#### Build and Run

```bash
# Build the binary
go build -o bin/discord-mini ./cmd/bot

# Run the binary
./bin/discord-mini
```

## Configuration

Configure the bot using environment variables:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DISCORD_TOKEN` | ✅ Yes | - | Your Discord bot token |
| `REPLY_PROB` | No | `0.1` | Probability of random replies (0.0-1.0) |
| `COOLDOWN_SEC` | No | `10` | Cooldown between replies in seconds |
| `CHANNEL_WHITELIST` | No | - | Comma-separated channel IDs to restrict bot activity |

### Example Configuration

```bash
export DISCORD_TOKEN="OTxxxxxxxxxxxxxxxxxxxxxxxx.YyyYyy.ZzZzZzZzZzZzZzZzZzZzZzZzZzZzZz"
export REPLY_PROB=0.2          # 20% chance of random replies
export COOLDOWN_SEC=15         # 15 second cooldown
export CHANNEL_WHITELIST="123456789,987654321"  # Only these channels
```

## Commands

All commands use the `!` prefix:

| Command | Description | Example |
|---------|-------------|---------|
| `!ping` | Simple ping-pong test | `!ping` → `pong! 🏓` |
| `!joke` | Random joke from the collection | `!joke` |
| `!meme` | Random meme line or reference | `!meme` |
| `!prob` | Show current reply probability | `!prob` |
| `!prob <value>` | Set new reply probability (0-1) | `!prob 0.25` |
| `!help` | Show all available commands | `!help` |

## Example Conversations

```
User: Hello everyone!
Bot: Why don't scientists trust atoms? Because they make up everything! 😂

User: !joke
Bot: I told my wife she was drawing her eyebrows too high. She looked surprised.

User: !meme  
Bot: This is fine. 🔥☕🔥

User: !prob
Bot: Current reply probability: 0.15 (15.0%)

User: !prob 0.3
Bot: Reply probability updated to 0.30 (30.0%) ✅

User: !ping
Bot: pong! 🏓
```

## Deployment

### Docker

Create a `Dockerfile`:

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o discord-mini ./cmd/bot

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/discord-mini .

CMD ["./discord-mini"]
```

Build and run:

```bash
# Build image
docker build -t discord-mini-bot .

# Run container
docker run -e DISCORD_TOKEN="your_token" -e REPLY_PROB=0.15 discord-mini-bot
```

### Docker Compose

Create `docker-compose.yml`:

```yaml
version: '3.8'
services:
  discord-bot:
    build: .
    environment:
      - DISCORD_TOKEN=${DISCORD_TOKEN}
      - REPLY_PROB=${REPLY_PROB:-0.1}
      - COOLDOWN_SEC=${COOLDOWN_SEC:-10}
      - CHANNEL_WHITELIST=${CHANNEL_WHITELIST}
    restart: unless-stopped
```

Run with: `docker-compose up -d`

### Systemd Service

Create `/etc/systemd/system/discord-mini-bot.service`:

```ini
[Unit]
Description=Discord Mini Bot
After=network.target

[Service]
Type=simple
User=discord-bot
WorkingDirectory=/opt/discord-mini-bot
ExecStart=/opt/discord-mini-bot/discord-mini
Environment=DISCORD_TOKEN=your_token_here
Environment=REPLY_PROB=0.15
Environment=COOLDOWN_SEC=10
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl daemon-reload
sudo systemctl enable discord-mini-bot
sudo systemctl start discord-mini-bot
```

### Heroku

Create a `Procfile`:
```
worker: ./bin/discord-mini
```

Deploy:
```bash
# Login to Heroku
heroku login

# Create app
heroku create your-discord-bot

# Set environment variables
heroku config:set DISCORD_TOKEN="your_token"
heroku config:set REPLY_PROB=0.15

# Deploy
git push heroku main

# Scale worker
heroku ps:scale worker=1
```

## Development

### Project Structure

```
discord-mini-bot/
├── cmd/bot/main.go              # Application entrypoint
├── internal/
│   ├── config/config.go         # Configuration management
│   ├── bot/bot.go              # Discord bot logic
│   ├── logic/logic.go          # Business logic & commands
│   └── jokes/jokes.go          # Content collections
├── go.mod                      # Go module definition
├── go.sum                      # Go module checksums
├── README.md                   # This file
└── Dockerfile                  # Container definition
```

### Adding New Content

To add more jokes, memes, or emojis, edit the collections in `internal/jokes/jokes.go`:

```go
// Add to the Jokes slice
var Jokes = []string{
    "Your new joke here!",
    // ... existing jokes
}

// Add to the Memes slice  
var Memes = []string{
    "Your new meme reference here!",
    // ... existing memes
}
```

### Adding New Commands

Add commands in `internal/logic/logic.go` in the `GetCommands()` method:

```go
"newcommand": {
    Name:        "newcommand",
    Description: "Description of your command",
    Handler: func(args []string) string {
        return "Your command response"
    },
},
```

## Troubleshooting

### Common Issues

1. **Bot doesn't respond**
   - Check the bot token is correct
   - Verify the bot has proper permissions in the server
   - Check if the channel is whitelisted (if using `CHANNEL_WHITELIST`)

2. **Bot responds too frequently/infrequently**
   - Adjust `REPLY_PROB` value (0.0 = never, 1.0 = always)
   - Use `!prob <value>` command to change it dynamically

3. **Bot gets rate limited**
   - Increase `COOLDOWN_SEC` value
   - Check if multiple bot instances are running

### Logs

The bot provides structured logging:
```
2024/01/15 10:30:00 🤖 Discord Mini Bot Starting...
2024/01/15 10:30:00 Discord Bot Configuration:
2024/01/15 10:30:00   Token: OTxx...ZzZz
2024/01/15 10:30:00   Reply Probability: 0.15
2024/01/15 10:30:00   Cooldown: 10 seconds
2024/01/15 10:30:00   Command Prefix: !
2024/01/15 10:30:00   Channel Whitelist: All channels (no restrictions)
2024/01/15 10:30:01 Bot is ready! Logged in as: MyBot#1234
2024/01/15 10:30:01 Discord bot started successfully! Press Ctrl+C to stop.
```

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes
4. Add tests if applicable
5. Commit your changes: `git commit -am 'Add feature'`
6. Push to the branch: `git push origin feature-name`
7. Create a Pull Request

## License

This project is licensed under the MIT License. See LICENSE file for details.

## Support

If you encounter any issues or have questions:

1. Check the [Troubleshooting](#troubleshooting) section
2. Review the logs for error messages
3. Open an issue on GitHub with:
   - Your configuration (with token masked)
   - Error messages from logs
   - Steps to reproduce the issue

---

Happy botting! 🎉
