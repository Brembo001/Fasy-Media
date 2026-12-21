# Stage 1: Build Frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /app/web
COPY web/package.json web/package-lock.json* ./
RUN npm install
COPY web/ ./
RUN npm run build

# Stage 2: Build Go Backend
FROM golang:1.26-alpine AS backend-builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download || true
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /fasy-media ./cmd/server

# Stage 3: Final Runtime Image
FROM alpine:3.21
RUN apk add --no-cache ffmpeg ca-certificates tzdata
WORKDIR /app
COPY --from=backend-builder /fasy-media /app/fasy-media
COPY --from=frontend-builder /app/web/dist /app/web/dist

ENV FASY_HOST=0.0.0.0 \
    FASY_PORT=8096 \
    FASY_DATA_DIR=/data \
    FASY_DB_PATH=/data/fasy-media.db \
    FASY_TRANSCODE_DIR=/data/transcodes \
    FASY_WEB_DIR=/app/web/dist

VOLUME ["/data", "/media"]
EXPOSE 8096

ENTRYPOINT ["/app/fasy-media"]
