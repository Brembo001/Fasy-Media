package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

const repoCommitsURL = "https://api.github.com/repos/Brembo001/Fasy-Media/commits?per_page=15"

type CommitInfo struct {
	SHA     string    `json:"sha"`
	Short   string    `json:"short"`
	Message string    `json:"message"`
	Author  string    `json:"author"`
	Date    time.Time `json:"date"`
}

type UpdateStatus struct {
	CurrentCommit   string       `json:"current_commit"`
	LatestCommit    string       `json:"latest_commit"`
	UpdateAvailable bool         `json:"update_available"`
	AheadCount      int          `json:"ahead_count"`
	Changelog       []CommitInfo `json:"changelog"`
	ChangelogMD     string       `json:"changelog_md"`
}

func GetLocalCommit() string {
	out, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func CheckGitHub(ctx context.Context) (*UpdateStatus, error) {
	local := GetLocalCommit()
	status := &UpdateStatus{
		CurrentCommit: local,
		Changelog:     []CommitInfo{},
	}

	if b, err := os.ReadFile("CHANGELOG.md"); err == nil {
		status.ChangelogMD = string(b)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, repoCommitsURL, nil)
	if err != nil {
		return status, err
	}
	req.Header.Set("User-Agent", "FasyMedia/0.1")
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return status, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return status, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}

	var raw []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message string `json:"message"`
			Author  struct {
				Name string    `json:"name"`
				Date time.Time `json:"date"`
			} `json:"author"`
		} `json:"commit"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return status, err
	}

	if len(raw) > 0 {
		status.LatestCommit = raw[0].SHA
	}

	foundLocal := false
	for _, c := range raw {
		short := c.SHA
		if len(short) > 7 {
			short = short[:7]
		}
		msg := strings.Split(c.Commit.Message, "\n")[0]
		ci := CommitInfo{
			SHA:     c.SHA,
			Short:   short,
			Message: msg,
			Author:  c.Commit.Author.Name,
			Date:    c.Commit.Author.Date,
		}
		status.Changelog = append(status.Changelog, ci)

		if local != "" && c.SHA == local {
			foundLocal = true
		} else if !foundLocal && local != "" {
			status.AheadCount++
		}
	}

	if local != "" && status.LatestCommit != "" && local != status.LatestCommit {
		status.UpdateAvailable = true
		if !foundLocal && status.AheadCount == 0 {
			status.AheadCount = len(status.Changelog)
		}
	}

	return status, nil
}

// PerformAutoUpdate pulls the latest code from origin/main without touching
// user data (data/, .env, media/), rebuilds frontend & backend, and replaces bin/fasy-media.
func PerformAutoUpdate(ctx context.Context) (string, error) {
	// 1. Pull latest changes (fast-forward only to avoid overwriting local files)
	if out, err := exec.CommandContext(ctx, "git", "pull", "--ff-only", "origin", "main").CombinedOutput(); err != nil {
		return string(out), fmt.Errorf("git pull failed: %w (%s)", err, string(out))
	}

	// 2. Rebuild frontend if npm is available
	if _, err := exec.LookPath("npm"); err == nil {
		cmd := exec.CommandContext(ctx, "npm", "run", "build")
		cmd.Dir = "web"
		if out, err := cmd.CombinedOutput(); err != nil {
			return string(out), fmt.Errorf("frontend build failed: %w (%s)", err, string(out))
		}
	}

	// 3. Rebuild Go binary atomically
	if _, err := exec.LookPath("go"); err == nil {
		cmd := exec.CommandContext(ctx, "go", "build", "-ldflags=-s -w", "-o", "bin/fasy-media.new", "./cmd/server")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			return string(out), fmt.Errorf("go build failed: %w (%s)", err, string(out))
		}
		if err := os.Rename("bin/fasy-media.new", "bin/fasy-media"); err != nil {
			return "", fmt.Errorf("replace binary failed: %w", err)
		}
	}

	return GetLocalCommit(), nil
}
