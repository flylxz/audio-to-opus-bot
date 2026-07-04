# Audio to Opus Telegram Bot

Telegram bot that accepts a direct audio URL or YouTube link, lets the user pick an Opus preset, and sends back a `.opus` file.

## Presets

| Preset | Bitrate | Profile |
|--------|---------|---------|
| Speech 24k | 24 kbps | voip |
| Speech 32k | 32 kbps | voip |
| Music 96k | 96 kbps | audio |

## Requirements

- Go 1.22+
- `ffmpeg` in `PATH`
- `yt-dlp` in `PATH`
- Telegram bot token from [@BotFather](https://t.me/BotFather)

## Setup

```bash
cp .env.example .env
# edit .env and set TELEGRAM_BOT_TOKEN
```

## Run locally

```bash
export $(grep -v '^#' .env | xargs)
go run ./cmd/bot
```

## Build

```bash
go build -o bot ./cmd/bot
./bot
```

## Docker

```bash
docker build -t audio-to-opus-bot .
docker run --rm -e TELEGRAM_BOT_TOKEN=your_token_here audio-to-opus-bot
```

## Usage

1. Send `/start`
2. Send a direct audio URL or YouTube link
3. Tap one of the inline preset buttons
4. Receive the converted `.opus` document

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `TELEGRAM_BOT_TOKEN` | required | Telegram bot token |
| `MAX_CONCURRENT_JOBS` | `3` | Max parallel conversions |
| `DOWNLOAD_TIMEOUT_SEC` | `300` | Download timeout |
| `FFMPEG_TIMEOUT_SEC` | `120` | ffmpeg timeout |
| `PENDING_JOB_TTL_MIN` | `10` | Preset selection TTL |
| `TEMP_DIR` | system temp | Base directory for temp files |

## Notes

- Telegram document limit is 50 MB
- Pending URL selections are stored in memory and expire after TTL
- YouTube downloads require a recent `yt-dlp`
