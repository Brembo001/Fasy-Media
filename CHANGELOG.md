# Changelog

All notable changes to **Fasy Media** are documented in this file.

## [0.1.0] - 2026-12-21

### Added
- **Core Server & Auth**: Go HTTP/WebSocket server, pure-Go SQLite (`modernc.org/sqlite` in WAL mode), JWT authentication, Admin & Standard User roles, interactive Localhost (`127.0.0.1`) vs LAN (`0.0.0.0`) network access selector.
- **Personal Media Library**: Movies, TV Shows (Seasons & Episodes), Personal Videos, Music, automatic scanner, poster/backdrop detection, external `.srt`/`.vtt` subtitles, direct browser upload with progress bar.
- **Metadata & Subtitles APIs**: TMDb, OMDb, and OpenSubtitles REST API integration in Settings and Video Player.
- **Modern Media Player**: Direct Play (HTTP Range) + on-demand FFmpeg HLS transcoding with hardware acceleration (`VA-API`, `NVENC`, `QSV`), Skip Intro, Auto-Next Episode countdown, Watch Together WebSocket rooms, and persistent Mini Audio Player.
- **Zero-Key YouTube Monitoring**: Follow channels by URL, `@handle`, video link, or `UC...` ID without an API key; full-channel `/videos` scraping excluding Shorts; custom categories, keyword auto-hide rules, OPML/NewPipe/Takeout import, inline YouTube player with SponsorBlock auto-skip, and real-time notifications.
- **Watch Time & Updates**: Live total watch time tracker across local media and YouTube, plus GitHub update checker, changelog viewer, and safe in-place auto-updater.
