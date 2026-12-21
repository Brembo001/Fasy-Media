# Fasy Media

**A modern, self-hosted media platform & YouTube channel monitor for Linux.**

Fasy Media unifies your personal movie, TV show, music, and video library with an automated, API-key-free YouTube channel monitoring feed — wrapped in a clean, minimalist dark interface.

![Fasy Media Dashboard](docs/screenshots/dashboard.png)

---

## Key Features

- **Personal Media Library** — Organize Movies, TV Shows (with Seasons & Episodes), Personal Videos, and Music. Automatic filesystem scanning, metadata & subtitle detection, watch history, continue watching, and favorites.
- **Zero-Key YouTube Monitoring** — Follow any YouTube channel simply by pasting its URL, `@handle`, or channel ID. No Google API key required. Automatic RSS polling, custom categories, unified feed, watched/unwatched tracking, Watch Later queue, and real-time notifications.
- **Modern Media Player** — Direct Play via HTTP Range requests for compatible formats, plus on-demand FFmpeg HLS transcoding. Supports external WebVTT/SRT subtitles, playback speed, keyboard shortcuts, fullscreen, and automatic resume position.
- **Customizable Dashboard** — Continue Watching, Recently Added Movies & Episodes, Latest YouTube Uploads, Recommended Library Picks, Favorite Channels, and Media Statistics.
- **Multi-User & Roles** — Administrator and Standard User accounts with individual watch histories, favorites, and preferences.
- **Flexible Network Access** — Choose at startup (or in Settings) between **Localhost only (`127.0.0.1`)** or **LAN / Anyone (`0.0.0.0`)**.

---

## Quick Start

### Option 1: Native Linux (Go + Node)

```bash
# 1. Clone the repository
git clone https://github.com/Brembo001/Fasy-Media.git
cd Fasy-Media

# 2. Copy environment config (optional)
cp .env.example .env

# 3. Build frontend & backend
make build

# 4. Run Fasy Media (prompts for Localhost vs Network access if FASY_HOST is not set)
./bin/fasy-media
```

Open `http://localhost:8096` in your browser to create your administrator account.

### Option 2: Docker Compose

```bash
cp .env.example .env
# Edit .env and set a strong FASY_JWT_SECRET and MEDIA_DIR
docker compose up -d --build
```

### Option 3: Linux `systemd` Service

1. Build the binary (`make build`) and copy `bin/fasy-media`, `web/dist`, and `.env` to `/opt/fasy-media`.
2. Create a dedicated system user: `sudo useradd -r -s /bin/false fasy-media`.
3. Install the service:
   ```bash
   sudo cp deploy/fasy-media.service /etc/systemd/system/
   sudo systemctl daemon-reload
   sudo systemctl enable --now fasy-media
   ```

---

## Architecture & Roadmap

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the complete system architecture, SQLite schema, REST/WebSocket API specification, and future roadmap (Android TV, Mobile, DLNA, Plugins, i18n).

## Legal & Compliance

Fasy Media respects YouTube's Terms of Service and copyright. It uses official RSS/Atom feeds to monitor channel uploads and links to YouTube for playback — it does **not** download YouTube videos or bypass access controls.

## License

[MIT](LICENSE)
