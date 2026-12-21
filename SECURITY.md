# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

If you discover a security vulnerability in Fasy Media, please **do not** open a public GitHub issue.

Instead, report it privately via GitHub Security Advisories or contact the maintainers directly with:

- A clear description of the vulnerability.
- Steps to reproduce.
- Potential impact and any suggested remediation.

We will acknowledge receipt within 48 hours and work on a fix as quickly as possible.

## Security Best Practices for Self-Hosting

- Always set a strong, unique `FASY_JWT_SECRET` in `.env`.
- Run Fasy Media behind a reverse proxy (Caddy, Nginx, or Traefik) with HTTPS enabled when exposing it outside your local network.
- Keep `FASY_DATA_DIR` permissions restricted to the service user (`fasy-media`).
