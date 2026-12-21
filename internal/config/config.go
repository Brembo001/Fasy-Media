package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds all runtime configuration for Fasy Media.
type Config struct {
	Host                string
	HostExplicitlySet   bool
	Port                int
	BaseURL             string
	LogLevel            string
	JWTSecret           string
	SessionTTLHours     int
	DataDir             string
	DBPath              string
	TranscodeDir        string
	WebDir              string
	FFmpegBin           string
	FFprobeBin          string
	YouTubeAPIKey       string
	YouTubePollMinutes  int
	ScanIntervalMinutes int
	EnvFilePath         string
}

// Load reads .env (if present) and environment variables, applying safe defaults.
func Load() (*Config, error) {
	envPath := ".env"
	loadDotEnv(envPath)

	_, hostSet := os.LookupEnv("FASY_HOST")
	host := getEnv("FASY_HOST", "0.0.0.0")
	port := getEnvInt("FASY_PORT", 8096)
	dataDir := getEnv("FASY_DATA_DIR", "./data")
	dbPath := getEnv("FASY_DB_PATH", filepath.Join(dataDir, "fasy-media.db"))
	transcodeDir := getEnv("FASY_TRANSCODE_DIR", filepath.Join(dataDir, "transcodes"))
	webDir := getEnv("FASY_WEB_DIR", "./web/dist")

	jwtSecret := os.Getenv("FASY_JWT_SECRET")
	if jwtSecret == "" || jwtSecret == "change-me-to-a-long-random-secret-string-in-production" {
		jwtSecret = loadOrCreateSecret(filepath.Join(dataDir, ".jwt_secret"))
	}

	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	if err := os.MkdirAll(transcodeDir, 0o750); err != nil {
		return nil, fmt.Errorf("create transcode dir: %w", err)
	}

	return &Config{
		Host:                host,
		HostExplicitlySet:   hostSet,
		Port:                port,
		BaseURL:             getEnv("FASY_BASE_URL", fmt.Sprintf("http://localhost:%d", port)),
		LogLevel:            getEnv("FASY_LOG_LEVEL", "info"),
		JWTSecret:           jwtSecret,
		SessionTTLHours:     getEnvInt("FASY_SESSION_TTL_HOURS", 168),
		DataDir:             dataDir,
		DBPath:              dbPath,
		TranscodeDir:        transcodeDir,
		WebDir:              webDir,
		FFmpegBin:           getEnv("FASY_FFMPEG_BIN", "ffmpeg"),
		FFprobeBin:          getEnv("FASY_FFPROBE_BIN", "ffprobe"),
		YouTubeAPIKey:       os.Getenv("FASY_YOUTUBE_API_KEY"),
		YouTubePollMinutes:  getEnvInt("FASY_YOUTUBE_POLL_MINUTES", 30),
		ScanIntervalMinutes: getEnvInt("FASY_SCAN_INTERVAL_MINUTES", 60),
		EnvFilePath:         envPath,
	}, nil
}

// PromptBindHostIfInteractive asks the user whether to bind to localhost (127.0.0.1)
// or all network interfaces (0.0.0.0) when FASY_HOST is not explicitly configured
// and stdin is an interactive terminal.
func (c *Config) PromptBindHostIfInteractive() {
	if c.HostExplicitlySet {
		return
	}
	fi, err := os.Stdin.Stat()
	if err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		// Non-interactive (Docker, systemd, piped input) -> keep default 0.0.0.0
		return
	}

	fmt.Println()
	fmt.Println("Fasy Media — Network Access Mode")
	fmt.Println("  [1] Localhost only (127.0.0.1) — only this computer can access")
	fmt.Println("  [2] Everyone / LAN (0.0.0.0)   — accessible from other devices on your network")
	fmt.Print("Choose access mode [1/2] (default 2): ")

	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	choice := strings.TrimSpace(line)

	switch choice {
	case "1", "localhost", "local":
		c.Host = "127.0.0.1"
		fmt.Println("-> Binding to 127.0.0.1 (Localhost only)")
	default:
		c.Host = "0.0.0.0"
		fmt.Println("-> Binding to 0.0.0.0 (LAN / Anyone)")
	}
	_ = c.SaveBindHost(c.Host)
}

// SaveBindHost persists FASY_HOST into the .env file so future restarts remember the choice.
func (c *Config) SaveBindHost(host string) error {
	if host != "127.0.0.1" && host != "0.0.0.0" {
		return fmt.Errorf("invalid bind host: %s", host)
	}
	c.Host = host
	c.HostExplicitlySet = true

	var lines []string
	found := false
	if data, err := os.ReadFile(c.EnvFilePath); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "FASY_HOST=") {
				lines = append(lines, "FASY_HOST="+host)
				found = true
			} else {
				lines = append(lines, line)
			}
		}
	}
	if !found {
		lines = append(lines, "FASY_HOST="+host)
	}
	content := strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n"
	return os.WriteFile(c.EnvFilePath, []byte(content), 0o600)
}

func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}

func loadOrCreateSecret(path string) string {
	if data, err := os.ReadFile(path); err == nil {
		s := strings.TrimSpace(string(data))
		if len(s) >= 32 {
			return s
		}
	}
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	secret := hex.EncodeToString(buf)
	_ = os.MkdirAll(filepath.Dir(path), 0o750)
	_ = os.WriteFile(path, []byte(secret), 0o600)
	return secret
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
