# Blundersen

## Run with Docker (bot + Postgres + miniapp)

1. Create env file:

```bash
cp .env.example .env
```

2. Set `TELEGRAM_API_TOKEN` in `.env`.

3. Start everything:

```bash
docker compose up --build -d
```

4. Check bot logs:

```bash
docker compose logs -f bot
```

Services:
- Bot container (Telegram long polling)
- PostgreSQL (`users` table is initialized automatically)
- Miniapp static server on `http://localhost:8080/index.html`

If users open miniapp from mobile Telegram, set `TELEGRAM_MINIAPP_URL` to a public HTTPS URL.
