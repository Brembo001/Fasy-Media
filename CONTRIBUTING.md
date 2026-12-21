# Contributing to Fasy Media

Thank you for your interest in contributing to **Fasy Media**!

## Principles

1. **Respect Copyright & Platform Terms**: Fasy Media does not include unauthorized media downloading, DRM circumvention, or access-control bypasses. All YouTube integrations must use official feeds (RSS/Atom) or the official YouTube Data API v3.
2. **Keep It Modular**: New features should fit cleanly into `internal/` packages with clear interfaces.
3. **No Placeholder Code**: Submit working, tested implementations.

## Development Setup

### Prerequisites

- Go 1.24+
- Node.js 20+ and npm
- FFmpeg & FFprobe (optional for development, required for transcoding/probing)

### Running Locally

1. Copy `.env.example` to `.env` and adjust settings if needed.
2. Install frontend dependencies and build (or run Vite dev server):
   ```bash
   cd web && npm install && npm run build
   ```
3. Run the Go backend:
   ```bash
   go run ./cmd/server
   ```
4. Run tests:
   ```bash
   go test ./...
   ```

## Pull Request Guidelines

- Follow standard Go formatting (`gofmt`) and TypeScript linting.
- Include unit tests for new backend logic.
- Update documentation (`README.md` or `docs/ARCHITECTURE.md`) when adding endpoints or configuration options.
