# Blundersen Mini App

This folder contains a static Telegram Mini App for puzzle filters.

## How it applies settings

The page serializes settings JSON and opens a Telegram deep-link:

`https://t.me/<bot_username>?start=prefs_v1.<settings>.<themeMask>`

The bot decodes payload inside `/start` and updates user preferences.

`settings` is 4 chars:
- `difficultyMode`: `0=off`, `1=manual`, `2=auto`
- `puzzleDifficulty`: `0=easiest`, `1=easier`, `2=normal`, `3=harder`, `4=hardest`
- `puzzleColor`: `0=random`, `1=white`, `2=black`
- `puzzleNotation`: `0=piece_summary`, `1=move_order`

`themeMask` is a base36 bitmask over fixed theme list in `index.html` and `/start` decoder.

## Bot configuration

Set `TELEGRAM_MINIAPP_URL` to your deployed page URL.

Example:

```bash
export TELEGRAM_MINIAPP_URL="https://example.com/blundersen-miniapp/index.html"
```

Then use `/preferences` in Telegram and open `Mini App`.
If Telegram opens chat with a Start button, press it once to deliver payload.
