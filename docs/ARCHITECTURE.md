# Fasy Media — Architecture & Technical Specification

## 1. Complete Architecture

Fasy Media is a single-binary-friendly, modular, self-hosted media server written in **Go** with an embedded/served **React + TypeScript + Tailwind CSS** web application.

```
┌───────────────────────────────────────────────────────────────────────┐
│                         Clients (Browsers)                            │
│        Desktop · Laptop · Tablet · Phone (LAN or Localhost)           │
└───────────────────────────────┬───────────────────────────────────────┘
                                │ HTTP / Range / HLS / WebSocket
┌───────────────────────────────▼───────────────────────────────────────┐
│                      Go HTTP & WebSocket Server                       │
│  ┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐  │
│  │ Auth & Users │ │ Media Library│ │ YouTube RSS  │ │  Streaming   │  │
│  │ JWT + bcrypt │ │ Scanner+Meta │ │ Zero-Key Bot │ │ Direct + HLS │  │
│  └──────┬───────┘ └──────┬───────┘ └──────┬───────┘ └──────┬───────┘  │
│         └────────────────┴────────────────┴────────────────┘          │
│                                  │                                    │
│  ┌───────────────────────────────▼──────────────────────────────────┐ │
│  │              Background Worker Scheduler & WS Hub                │ │
│  │     Periodic YouTube RSS Poller · Periodic Library Scanner       │ │
│  └───────────────────────────────┬──────────────────────────────────┘ │
└──────────────────────────────────┼────────────────────────────────────┘
                                   │
          ┌────────────────────────┼────────────────────────┐
          ▼                        ▼                        ▼
   ┌─────────────┐         ┌──────────────┐        ┌────────────────┐
   │   SQLite    │         │  Local Media │        │ FFmpeg/FFprobe │
   │ (Pure Go)   │         │  Filesystem  │        │ (Transcode &   │
   │ WAL Mode    │         │ Movies/TV/   │        │  Stream Probe) │
   │             │         │ Music/Videos │        │                │
   └─────────────┘         └──────────────┘        └────────────────┘
```

### Core Design Decisions
- **Pure-Go SQLite (`modernc.org/sqlite`)**: Zero CGO requirement, WAL mode enabled for concurrent reads/writes, single-file persistence.
- **Zero-API-Key YouTube Engine**: Resolves any YouTube channel URL (`@handle`, `/channel/UC...`, `/c/...`, `/user/...`) or raw ID directly to its official Atom RSS feed (`https://www.youtube.com/feeds/videos.xml?channel_id=...`). No Google Cloud project or API key is required.
- **Hybrid Streaming**: Serves browser-native formats (MP4/H.264/AAC, WebM, MP3, FLAC, etc.) via HTTP `Range` requests for instant seeking; falls back to on-demand FFmpeg HLS transcoding for unsupported containers/codecs (e.g., MKV, HEVC, DTS).
- **Real-Time Events**: WebSocket hub pushes live notifications when followed YouTube channels publish new videos or when library scans complete.
- **Network Access Control**: Interactive startup prompt & config option to bind strictly to `127.0.0.1` (localhost only) or `0.0.0.0` (LAN / all interfaces).

---

## 2. Project Folder Structure

```
fasy-media/
├── cmd/server/main.go              # Entrypoint, interactive bind prompt, server & graceful shutdown
├── internal/
│   ├── api/                        # HTTP handlers, router, JWT/admin middleware
│   ├── auth/                       # JWT signing/verification & bcrypt hashing
│   ├── config/                     # Environment & .env configuration loader
│   ├── db/                         # SQLite connection & SQL migrations
│   ├── library/                    # Filesystem scanner & filename/NFO metadata parser
│   ├── models/                     # Domain models & API DTOs
│   ├── streaming/                  # FFprobe inspection, Direct Play, FFmpeg HLS transcoder
│   ├── worker/                     # Background scheduler (YouTube poller & library scanner)
│   ├── ws/                         # WebSocket hub for real-time notifications
│   └── youtube/                    # Channel URL/handle resolver & Atom RSS feed parser
├── web/                            # React + TypeScript + Tailwind CSS + Vite frontend
├── deploy/fasy-media.service       # Linux systemd unit
├── docs/ARCHITECTURE.md            # Architecture, schema, API spec & roadmap
├── Dockerfile & docker-compose.yml # Containerized deployment
└── LICENSE, README.md, CONTRIBUTING.md, SECURITY.md
```

---

## 3. Database Schema (SQLite)

- `users`: `id`, `username`, `display_name`, `password_hash`, `role` (`admin` | `user`), `preferences_json`, `created_at`, `updated_at`
- `libraries`: `id`, `name`, `path`, `media_type` (`movies` | `shows` | `videos` | `music`), `scan_interval_minutes`, `last_scanned_at`, `created_at`
- `media_items`: `id`, `library_id`, `media_type` (`movie` | `episode` | `video` | `track`), `title`, `sort_title`, `overview`, `year`, `series_name`, `season_number`, `episode_number`, `artist`, `album`, `file_path`, `file_size`, `duration_seconds`, `video_codec`, `audio_codec`, `width`, `height`, `poster_path`, `backdrop_path`, `subtitles_json`, `audio_tracks_json`, `added_at`
- `watch_history`: `user_id`, `media_id`, `position_seconds`, `duration_seconds`, `completed`, `updated_at` (PK: `user_id, media_id`)
- `favorites`: `user_id`, `item_type` (`media` | `channel`), `item_id`, `created_at` (PK: `user_id, item_type, item_id`)
- `youtube_categories`: `id`, `user_id`, `name`, `color`, `sort_order`, `created_at`
- `youtube_channels`: `id`, `channel_id` (UC...), `handle`, `title`, `description`, `thumbnail_url`, `feed_url`, `channel_url`, `category_id`, `poll_interval_minutes`, `last_checked_at`, `last_error`, `created_at`
- `youtube_videos`: `id`, `video_id`, `channel_db_id`, `title`, `description`, `thumbnail_url`, `video_url`, `published_at`, `discovered_at`
- `youtube_user_state`: `user_id`, `video_db_id`, `watched`, `watch_later`, `updated_at` (PK: `user_id, video_db_id`)
- `notifications`: `id`, `user_id`, `type`, `title`, `message`, `link`, `read`, `created_at`
- `app_settings`: `key`, `value`, `updated_at`

---

## 4. API Endpoint Specification

### Authentication & Users
- `GET  /api/health` — Server health & setup status (`needs_setup`, `bind_host`, `ffmpeg_available`)
- `POST /api/auth/setup` — Initial admin account creation (only when 0 users exist)
- `POST /api/auth/login` — Authenticate and receive JWT + user profile
- `GET  /api/auth/me` — Current authenticated user
- `PUT  /api/auth/preferences` — Update current user's dashboard & player preferences
- `GET  /api/users` — List users (Admin)
- `POST /api/users` — Create user (Admin)
- `DELETE /api/users/:id` — Delete user (Admin)

### Dashboard & Stats
- `GET  /api/dashboard` — Aggregated dashboard (continue watching, recent movies, recent episodes, latest YouTube uploads, recommended, favorite channels, library stats)

### Personal Media Library
- `GET    /api/libraries` — List configured media libraries
- `POST   /api/libraries` — Add media library (Admin)
- `DELETE /api/libraries/:id` — Remove media library (Admin)
- `POST   /api/libraries/:id/scan` — Trigger immediate library scan (Admin)
- `GET    /api/media` — Query media (`type`, `library_id`, `q`, `series`, `limit`, `offset`)
- `GET    /api/media/shows` — List grouped TV series with episode counts
- `GET    /api/media/:id` — Get full media item details + user watch progress + favorite status
- `POST   /api/media/:id/progress` — Save playback position & completion state
- `POST   /api/media/:id/favorite` — Toggle favorite status

### Media Streaming & Artwork
- `GET /api/stream/:id/direct` — HTTP Range direct streaming
- `GET /api/stream/:id/hls/master.m3u8` — On-demand FFmpeg HLS playlist
- `GET /api/stream/:id/hls/:segment` — HLS `.ts` segment
- `GET /api/stream/:id/subtitle/:index` — Serve external `.srt`/`.vtt` subtitle (auto-converted to WebVTT)
- `GET /api/artwork/:id/:kind` — Serve local poster or backdrop image

### YouTube Monitoring (No API Key Required)
- `GET    /api/youtube/categories` — List user's channel categories
- `POST   /api/youtube/categories` — Create category
- `DELETE /api/youtube/categories/:id` — Delete category
- `GET    /api/youtube/channels` — List followed channels (with unread counts)
- `POST   /api/youtube/channels` — Follow channel by URL, `@handle`, or channel ID
- `PATCH  /api/youtube/channels/:id` — Update channel category or poll interval
- `DELETE /api/youtube/channels/:id` — Unfollow channel
- `POST   /api/youtube/channels/:id/refresh` — Force immediate RSS check
- `POST   /api/youtube/refresh-all` — Refresh all followed channels
- `GET    /api/youtube/feed` — Unified feed (`channel_id`, `category_id`, `watched`, `watch_later`, `q`, `limit`, `offset`)
- `POST   /api/youtube/videos/:id/state` — Set `watched` and/or `watch_later`

### Notifications, Network & System
- `GET  /api/notifications` — List user notifications
- `POST /api/notifications/read-all` — Mark all notifications read
- `GET  /api/system/network` — Get current bind mode (`localhost` vs `public`), local/LAN URLs
- `POST /api/system/network` — Save preferred bind mode (`127.0.0.1` or `0.0.0.0`) to `.env` (Admin)
- `GET  /api/ws` — WebSocket endpoint for real-time events

---

## 5. Development Roadmap

- **Phase 1 (Current — v0.1)**: Core Go server, SQLite schema, JWT auth & multi-user profiles, Media library scanner & FFmpeg/Direct playback, Zero-API-key YouTube RSS channel monitoring, Customizable dashboard, Responsive dark UI, Docker & systemd deployment.
- **Phase 2 (v0.2)**: Hardware-accelerated transcoding (VA-API / NVENC / QSV), TMDb/TVDB optional metadata enrichment, Watch-together rooms, OPML YouTube import/export.
- **Phase 3 (v0.3)**: Plugin system (Go/Webhooks), DLNA/UPnP & Chromecast casting, Public API keys, Multi-language i18n.
- **Phase 4 (v0.4+)**: Native Android TV & Mobile companion apps, Remote relay/reverse-proxy helper.
