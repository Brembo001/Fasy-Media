package worker

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/Brembo001/Fasy-Media/internal/library"
	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/Brembo001/Fasy-Media/internal/updater"
	"github.com/Brembo001/Fasy-Media/internal/ws"
	"github.com/Brembo001/Fasy-Media/internal/youtube"
)

type Scheduler struct {
	db      *sql.DB
	yt      *youtube.Client
	scanner *library.Scanner
	hub     *ws.Hub
}

func NewScheduler(db *sql.DB, yt *youtube.Client, scanner *library.Scanner, hub *ws.Hub) *Scheduler {
	return &Scheduler{
		db:      db,
		yt:      yt,
		scanner: scanner,
		hub:     hub,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	// Initial check shortly after startup
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
			s.PollDueYouTubeChannels(ctx)
			s.CheckForGitHubUpdate(ctx)
		}
	}()

	ticks := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ticks++
			s.PollDueYouTubeChannels(ctx)
			s.ScanDueLibraries(ctx)
			if ticks%30 == 0 {
				s.CheckForGitHubUpdate(ctx)
			}
		}
	}
}

// CheckForGitHubUpdate checks GitHub for new commits and creates an in-app notification once per commit.
func (s *Scheduler) CheckForGitHubUpdate(ctx context.Context) {
	status, err := updater.CheckGitHub(ctx)
	if err != nil || !status.UpdateAvailable || status.LatestCommit == "" {
		return
	}

	var lastNotified string
	_ = s.db.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = 'last_notified_commit'`).Scan(&lastNotified)
	if lastNotified == status.LatestCommit {
		return
	}

	_, _ = s.db.ExecContext(ctx, `
		INSERT INTO app_settings (key, value, updated_at) VALUES ('last_notified_commit', ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP
	`, status.LatestCommit)

	msg := fmt.Sprintf("%d new commit(s) available on GitHub (%s)", status.AheadCount, status.LatestCommit[:7])
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM users WHERE role = 'admin'`)
	if err != nil {
		return
	}
	var adminIDs []int64
	for rows.Next() {
		var uid int64
		if err := rows.Scan(&uid); err == nil {
			adminIDs = append(adminIDs, uid)
		}
	}
	rows.Close()

	for _, uid := range adminIDs {
		_, _ = s.db.ExecContext(ctx, `
			INSERT INTO notifications (user_id, type, title, message, link)
			VALUES (?, 'update', 'Update Available', ?, '/changelog')
		`, uid, msg)
	}
	s.hub.Broadcast("system:update", map[string]interface{}{
		"commit":  status.LatestCommit,
		"message": msg,
	})
}

// PollDueYouTubeChannels checks any followed YouTube channel whose interval has elapsed.
func (s *Scheduler) PollDueYouTubeChannels(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, channel_id, title, feed_url, poll_interval_minutes, last_checked_at
		FROM youtube_channels
	`)
	if err != nil {
		return
	}
	type chRow struct {
		id       int64
		cid      string
		title    string
		feedURL  string
		interval int
		last     sql.NullTime
	}
	var due []chRow
	now := time.Now().UTC()
	for rows.Next() {
		var r chRow
		if err := rows.Scan(&r.id, &r.cid, &r.title, &r.feedURL, &r.interval, &r.last); err == nil {
			if !r.last.Valid || now.Sub(r.last.Time) >= time.Duration(r.interval)*time.Minute {
				due = append(due, r)
			}
		}
	}
	rows.Close()

	for _, ch := range due {
		if ctx.Err() != nil {
			return
		}
		inserted, err := s.RefreshChannel(ctx, ch.id, ch.feedURL)
		if err != nil {
			log.Printf("youtube poll error (%s): %v", ch.title, err)
			continue
		}
		if inserted > 0 {
			s.notifyUsersNewVideos(ctx, ch.title, inserted)
		}
	}
}

// RefreshChannel fetches regular videos (excluding Shorts) from the channel's /videos tab
// and enriches recent timestamps from the RSS feed.
func (s *Scheduler) RefreshChannel(ctx context.Context, channelDBID int64, feedURL string) (int, error) {
	now := time.Now().UTC()

	var channelID string
	var existingCount int
	_ = s.db.QueryRowContext(ctx, `SELECT channel_id FROM youtube_channels WHERE id = ?`, channelDBID).Scan(&channelID)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM youtube_videos WHERE channel_db_id = ?`, channelDBID).Scan(&existingCount)

	maxPages := 1
	if existingCount < 20 {
		// Initial backfill: fetch up to 25 pages (~750 regular videos, zero Shorts)
		maxPages = 25
	}

	var allVideos []youtube.ParsedVideo
	var fetchErr error

	if channelID != "" {
		if scraped, err := s.yt.FetchChannelVideos(ctx, channelID, maxPages); err == nil && len(scraped) > 0 {
			allVideos = append(allVideos, scraped...)
		} else if err != nil {
			fetchErr = err
		}
	}

	// Also fetch RSS feed (Shorts already filtered out) for exact RFC3339 timestamps on latest videos
	rssByID := make(map[string]youtube.ParsedVideo)
	if feed, err := s.yt.FetchFeed(ctx, feedURL); err == nil {
		for _, v := range feed.Videos {
			rssByID[v.VideoID] = v
		}
		if len(allVideos) == 0 {
			allVideos = append(allVideos, feed.Videos...)
		}
	} else if len(allVideos) == 0 {
		if fetchErr == nil {
			fetchErr = err
		}
		_, _ = s.db.ExecContext(ctx, `UPDATE youtube_channels SET last_checked_at = ?, last_error = ? WHERE id = ?`, now, fetchErr.Error(), channelDBID)
		return 0, fetchErr
	}

	inserted := 0
	for _, v := range allVideos {
		if rssV, ok := rssByID[v.VideoID]; ok {
			v.PublishedAt = rssV.PublishedAt
			if rssV.Description != "" {
				v.Description = rssV.Description
			}
		}
		res, err := s.db.ExecContext(ctx, `
			INSERT INTO youtube_videos (video_id, channel_db_id, title, description, thumbnail_url, video_url, published_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(video_id) DO UPDATE SET
				published_at = CASE WHEN ? THEN excluded.published_at ELSE youtube_videos.published_at END
		`, v.VideoID, channelDBID, v.Title, v.Description, v.ThumbnailURL, v.VideoURL, v.PublishedAt, rssByID[v.VideoID].VideoID != "")
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				inserted++
			}
		}
	}

	_, _ = s.db.ExecContext(ctx, `UPDATE youtube_channels SET last_checked_at = ?, last_error = '' WHERE id = ?`, now, channelDBID)
	return inserted, nil
}

func (s *Scheduler) notifyUsersNewVideos(ctx context.Context, channelTitle string, count int) {
	msg := fmt.Sprintf("%s published %d new video(s)", channelTitle, count)
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM users`)
	if err != nil {
		return
	}
	var userIDs []int64
	for rows.Next() {
		var uid int64
		if err := rows.Scan(&uid); err == nil {
			userIDs = append(userIDs, uid)
		}
	}
	rows.Close()

	for _, uid := range userIDs {
		_, _ = s.db.ExecContext(ctx, `
			INSERT INTO notifications (user_id, type, title, message, link)
			VALUES (?, 'youtube', ?, ?, '/youtube')
		`, uid, "New YouTube Upload", msg)
	}
	s.hub.Broadcast("youtube:new_videos", map[string]interface{}{
		"channel": channelTitle,
		"count":   count,
		"message": msg,
	})
}

func (s *Scheduler) ScanDueLibraries(ctx context.Context) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, path, media_type, scan_interval_minutes, last_scanned_at
		FROM libraries
	`)
	if err != nil {
		return
	}
	var due []models.Library
	now := time.Now().UTC()
	for rows.Next() {
		var l models.Library
		var last sql.NullTime
		if err := rows.Scan(&l.ID, &l.Name, &l.Path, &l.MediaType, &l.ScanIntervalMinutes, &last); err == nil {
			if !last.Valid || now.Sub(last.Time) >= time.Duration(l.ScanIntervalMinutes)*time.Minute {
				due = append(due, l)
			}
		}
	}
	rows.Close()

	for _, lib := range due {
		if ctx.Err() != nil {
			return
		}
		n, err := s.scanner.ScanLibrary(ctx, lib)
		if err != nil {
			log.Printf("scheduled scan error (%s): %v", lib.Name, err)
			continue
		}
		s.hub.Broadcast("library:scanned", map[string]interface{}{
			"library_id": lib.ID,
			"name":       lib.Name,
			"count":      n,
		})
	}
}
