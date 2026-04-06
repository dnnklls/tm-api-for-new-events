# Ticketmaster SG monitor

Runs every hour, fetches events for Singapore (excluding Harry Potter), and sends a Discord webhook only when something changes (new, removed, or updated events).

## Setup

1. Copy env example and set your values:
   ```bash
   cp .env.example .env
   ```
   Edit `.env`:
   - `TM_API_KEY` – Ticketmaster Discovery API key
   - `DISCORD_WEBHOOK_URL` – Discord webhook URL (e.g. `https://discord.com/api/webhooks/...`)
   - `COUNTRY_CODE` – default `SG`

2. Run the monitor:
   ```bash
   go run .
   ```
   Or build and run:
   ```bash
   go build -o tm-events .
   ./tm-events
   ```

First run saves state to `state.json`; subsequent runs (every hour) compare with that file and only POST to Discord when there are changes.
