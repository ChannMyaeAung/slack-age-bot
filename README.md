# Slack Age Bot

A simple Slack bot that calculates your age based on your year of birth.

## Setup

1. Create a Slack app at https://api.slack.com/apps
2. Enable Socket Mode and get your tokens
3. Copy `.env.example` to `.env` and add your tokens:
   ```
   SLACK_BOT_TOKEN=xoxb-your-bot-token
   SLACK_APP_TOKEN=xapp-your-app-token
   ```

## Usage

Run the bot:

```bash
go run main.go
```

In Slack, use the command:

```
my yob is 1999
```

The bot will respond with your calculated age.

## Required Slack Permissions

- `chat:write`
- `app_mentions:read`
- `users:read` (optional, to avoid scope warnings)
