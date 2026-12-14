# OpenAI Telegram Bot

[![CI](https://github.com/dasmfm/openai-telegram-bot/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/dasmfm/openai-telegram-bot/actions/workflows/ci.yml)
[![Publish](https://github.com/dasmfm/openai-telegram-bot/actions/workflows/publish.yml/badge.svg)](https://github.com/dasmfm/openai-telegram-bot/actions/workflows/publish.yml)
[![Latest Release](https://img.shields.io/github/v/release/dasmfm/openai-telegram-bot)](https://github.com/dasmfm/openai-telegram-bot/releases)
[![Coverage](https://codecov.io/gh/dasmfm/openai-telegram-bot/graph/badge.svg)](https://codecov.io/gh/dasmfm/openai-telegram-bot)

A practical Telegram bot powered by OpenAI: chat naturally, understand photos, generate or edit images, and transcribe voice notes, all in one conversation.

## Use Cases

- Family assistant chat with data safety.
- Quick image generation or edits directly from Telegram prompts.
- Voice notes to text, then continue the conversation from transcription.

## Features

- Conversational chat with per-chat memory.
- Photo understanding and follow-up questions.
- Image generation and image editing flows.
- Voice message transcription.
- Document context support for common text-like formats.
- Access control via Telegram user allowlist.

## Requirements

- Telegram bot token (create a bot via `@BotFather`).
- OpenAI API key.
- Docker + Docker Compose (recommended), or Go `1.27+` for local runs.

## Quick Start (Docker Compose)

1. Copy the template:

```bash
cp .env.example .env
```

2. Fill required values in `.env`.

3. Start:

```bash
docker compose up -d
```

Use `--build` when you want compose to rebuild the image from local source:

```bash
docker compose up -d --build
```

4. Logs:

```bash
docker compose logs -f
```

## Run Prebuilt Image (no clone)

```bash
docker run --rm \
  -e TELEGRAM_TOKEN=... \
  -e OPENAI_API_KEY=... \
  -e ALLOWED_TG_IDS=123456789 \
  -e SYSTEM_PROMPT="You are a helpful assistant" \
  ghcr.io/dasmfm/openai-telegram-bot:latest
```

## Local Run

```bash
go run ./cmd/bot
```

## Security Notes

- Restrict access with `ALLOWED_TG_IDS`; do not run with an empty allowlist.
- Keep `OPENAI_API_KEY` and `TELEGRAM_TOKEN` only in `.env` or your secret manager.
- Rotate tokens immediately if logs or shell history may have exposed them.

## Environment Variables

| Variable | Required | Default | Description | Example |
|---|---|---|---|---|
| `TELEGRAM_TOKEN` | Yes | - | Telegram Bot API token from BotFather. | `123456:ABC...` |
| `OPENAI_API_KEY` | Yes | - | OpenAI API key used for all model calls. | `sk-proj-...` |
| `ALLOWED_TG_IDS` | Yes | - | Comma-separated Telegram user IDs allowed to use the bot. | `123456789,987654321` |
| `OPENAI_MODEL` | No | `gpt-6.2-sol` | Main text model for chat responses. | `gpt-6.2-sol` |
| `IMAGE_MODEL` | No | `gpt-image-2.6-flare` | Model used for image generation/editing. | `gpt-image-2.6-flare` |
| `ROUTER_MODEL` | No | `gpt-6-luna` | Model used to route text vs image actions. | `gpt-6-luna` |
| `SYSTEM_PROMPT` | No | empty | Custom behavior prompt appended to base Telegram HTML prompt. | `You are a helpful assistant.` |
| `MAX_HISTORY_MSGS` | No | `20` | Max number of messages kept in memory per chat. | `20` |
| `MAX_FILE_MB` | No | `20` | Max downloaded file size from Telegram. | `20` |
| `REQUEST_TIMEOUT_SEC` | No | `120` | Timeout for OpenAI/Telegram request handling. | `120` |
| `TRANSCRIBE_MODEL` | No | `gpt-transcribe` | Model used for voice transcription. | `gpt-transcribe` |

If you set a custom `OPENAI_BASE_URL` for the bot process, use HTTPS.

## Commands

- `/help` — shows a short help message with supported input types.
- `/reset` — clears conversation memory for the current chat.

## Testing

See the [model migration audit](docs/model-migration.md) for compatibility checks,
behavior changes and remaining live validation. When upgrading an existing
deployment, update `OPENAI_MODEL` in your `.env` if it still selects an older model.

```bash
go test -count=1 ./...
```
