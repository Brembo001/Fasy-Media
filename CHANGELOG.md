# Changelog

All notable changes to **Fasy Media** are documented in this file.

## [0.1.2] - 2026-12-21

### Added
- **Interactive Update Prompt (Yes / No)**: Both Dashboard and Changelog now ask whether you want to download and install available updates, with explicit **Yes, Update** and **No** choices.
- **Detailed Changelog View**: Displays categorized change badges, commit descriptions, and the exact modified files for every release/commit.

## [0.1.1] - 2026-12-21

### Security
- **Fixed all Dependabot vulnerabilities (19/19)**:
  - Upgraded `github.com/go-chi/chi/v5` from `v5.2.1` to `v5.5.0` (fixes IP spoofing in `RealIP` / `ClientIPFromXFF` and Host header open redirect).
  - Upgraded `golang.org/x/crypto` from `v0.36.0` to `v0.62.0` and `golang.org/x/sys` to `v0.51.0` (fixes all SSH/crypto CVEs).
- **Fixed all CodeQL code-scanning alerts (6/6)**:
  - Added strict path-traversal validation (`..` rejection, `http.Dir`, regex segment/language sanitization) in `router.go`, `stream_handler.go`, `library_handler.go`, `scanner.go`, and `subtitles.go`.
  - Replaced unanchored YouTube URL regex check with strict hostname + path validation in `youtube/client.go`.
- **GitHub Security & CI**: Enabled Dependabot alerts, Dependabot security updates, Secret Scanning with Push Protection, Private Vulnerability Reporting, and CodeQL CI workflows.

## [0.1.0] - 2026-12-21

### Added
- **Core Server & Auth**: Go HTTP/WebSocket server, pure-Go SQLite (`modernc.org/sqlite` in WAL mode), JWT authentication, Admin & Standard User roles, interactive Localhost (`127.0.0.1`) vs LAN (`0.0.0.0`) network access selector.
- **Personal Media Library**: Movies, TV Shows (Seasons & Episodes), Personal Videos, Music, automatic scanner, poster/backdrop detection, external `.srt`/`.vtt` subtitles, direct browser upload with progress bar.
- **Metadata & Subtitles APIs**: TMDb, OMDb, and OpenSubtitles REST API integration in Settings and Video Player.
- **Modern Media Player**: Direct Play (HTTP Range) + on-demand FFmpeg HLS transcoding with hardware acceleration (`VA-API`, `NVENC`, `QSV`), Skip Intro, Auto-Next Episode countdown, Watch Together WebSocket rooms, and persistent Mini Audio Player.
- **Zero-Key YouTube Monitoring**: Follow channels by URL, `@handle`, video link, or `UC...` ID without an API key; full-channel `/videos` scraping excluding Shorts; custom categories, keyword auto-hide rules, OPML/NewPipe/Takeout import, inline YouTube player with SponsorBlock auto-skip, and real-time notifications.
- **Watch Time & Updates**: Live total watch time tracker across local media and YouTube, plus GitHub update checker, changelog viewer, and safe in-place auto-updater.
