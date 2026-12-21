package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const repoCommitsURL = "https://api.github.com/repos/Brembo001/Fasy-Media/commits?per_page=15"

type CommitInfo struct {
	SHA     string    `json:"sha"`
	Short   string    `json:"short"`
	Message string    `json:"message"`
	Body    string    `json:"body,omitempty"`
	Files   []string  `json:"files,omitempty"`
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

	// Primary: use git fetch + git log (works for both private & public repos via gh credential helper)
	fetchCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	if err := exec.CommandContext(fetchCtx, "git", "fetch", "origin", "main", "--quiet").Run(); err == nil {
		if out, err := exec.CommandContext(fetchCtx, "git", "rev-parse", "origin/main").Output(); err == nil {
			status.LatestCommit = strings.TrimSpace(string(out))
		}
		if out, err := exec.CommandContext(fetchCtx, "git", "rev-list", "--count", "HEAD..origin/main").Output(); err == nil {
			status.AheadCount, _ = strconv.Atoi(strings.TrimSpace(string(out)))
		}
		if local != "" && status.LatestCommit != "" && local != status.LatestCommit && status.AheadCount > 0 {
			status.UpdateAvailable = true
		}
		if commits := readGitLog(fetchCtx, "origin/main"); len(commits) > 0 {
			status.Changelog = commits
			return status, nil
		}
	}

	// Fallback: public GitHub API (for non-git deployments)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, repoCommitsURL, nil)
	if err == nil {
		req.Header.Set("User-Agent", "FasyMedia/0.1")
		req.Header.Set("Accept", "application/vnd.github+json")
		client := &http.Client{Timeout: 10 * time.Second}
		if resp, err := client.Do(req); err == nil {
			defer resp.Body.Close()
			if resp.StatusCode < 400 {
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
				if err := json.NewDecoder(resp.Body).Decode(&raw); err == nil && len(raw) > 0 {
					status.LatestCommit = raw[0].SHA
					foundLocal := false
					for _, c := range raw {
						short := c.SHA
						if len(short) > 7 {
							short = short[:7]
						}
						msg := strings.Split(c.Commit.Message, "\n")[0]
						status.Changelog = append(status.Changelog, CommitInfo{
							SHA:     c.SHA,
							Short:   short,
							Message: msg,
							Author:  c.Commit.Author.Name,
							Date:    c.Commit.Author.Date,
						})
						if local != "" && c.SHA == local {
							foundLocal = true
						} else if !foundLocal && local != "" {
							status.AheadCount++
						}
					}
					if local != "" && status.LatestCommit != "" && local != status.LatestCommit {
						status.UpdateAvailable = true
					}
					return status, nil
				}
			}
		}
	}

	// Final fallback: local git log HEAD
	if commits := readGitLog(ctx, "HEAD"); len(commits) > 0 {
		status.Changelog = commits
		if status.LatestCommit == "" {
			status.LatestCommit = local
		}
	}
	return status, nil
}

func readGitLog(ctx context.Context, ref string) []CommitInfo {
	out, err := exec.CommandContext(ctx, "git", "log", ref, "-n", "15", "--format=%H%x1f%s%x1f%b%x1f%an%x1f%cI%x1e").Output()
	if err != nil {
		return nil
	}
	var commits []CommitInfo
	for _, rec := range strings.Split(strings.TrimSpace(string(out)), "\x1e") {
		rec = strings.TrimSpace(rec)
		if rec == "" {
			continue
		}
		parts := strings.Split(rec, "\x1f")
		if len(parts) != 5 {
			continue
		}
		sha := strings.TrimSpace(parts[0])
		short := sha
		if len(short) > 7 {
			short = short[:7]
		}
		dt, _ := time.Parse(time.RFC3339, strings.TrimSpace(parts[4]))

		var files []string
		if fOut, fErr := exec.CommandContext(ctx, "git", "diff-tree", "--no-commit-id", "--name-only", "-r", sha).Output(); fErr == nil {
			for _, fl := range strings.Split(strings.TrimSpace(string(fOut)), "\n") {
				fl = strings.TrimSpace(fl)
				if fl != "" {
					files = append(files, fl)
				}
			}
		}

		commits = append(commits, CommitInfo{
			SHA:     sha,
			Short:   short,
			Message: strings.TrimSpace(parts[1]),
			Body:    strings.TrimSpace(parts[2]),
			Files:   files,
			Author:  strings.TrimSpace(parts[3]),
			Date:    dt,
		})
	}
	return commits
}

// PerformAutoUpdate pulls the latest code from origin/main without touching
// user data (data/, .env, media/), rebuilds frontend & backend, and replaces bin/fasy-media.
func PerformAutoUpdate(ctx context.Context) (string, error) {
	if out, err := exec.CommandContext(ctx, "git", "pull", "--ff-only", "origin", "main").CombinedOutput(); err != nil {
		return string(out), fmt.Errorf("git pull failed: %w (%s)", err, string(out))
	}

	if _, err := exec.LookPath("npm"); err == nil {
		cmd := exec.CommandContext(ctx, "npm", "run", "build")
		cmd.Dir = "web"
		if out, err := cmd.CombinedOutput(); err != nil {
			return string(out), fmt.Errorf("frontend build failed: %w (%s)", err, string(out))
		}
	}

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
