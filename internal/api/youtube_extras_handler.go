package api

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/Brembo001/Fasy-Media/internal/youtube"
	"github.com/go-chi/chi/v5"
)

func (s *Server) HandleSponsorBlock(w http.ResponseWriter, r *http.Request) {
	videoID := strings.TrimSpace(chi.URLParam(r, "videoID"))
	if videoID == "" {
		writeError(w, http.StatusBadRequest, "missing videoID")
		return
	}
	segs, err := s.YT.FetchSponsorSegments(r.Context(), videoID)
	if err != nil {
		writeJSON(w, http.StatusOK, []youtube.SponsorSegment{})
		return
	}
	writeJSON(w, http.StatusOK, segs)
}

func (s *Server) HandleImportYouTube(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse import file")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, 10<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read file")
		return
	}

	items, err := youtube.ParseSubscriptionsImport(header.Filename, data)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid subscription file: "+err.Error())
		return
	}

	imported := 0
	skipped := 0
	for _, item := range items {
		cid := item.ChannelID
		title := item.Title
		feedURL := ""
		chURL := item.URL

		if cid == "" && chURL != "" {
			if resolved, err := s.YT.ResolveChannel(r.Context(), chURL); err == nil {
				cid = resolved.ChannelID
				if title == "" {
					title = resolved.Title
				}
				feedURL = resolved.FeedURL
				chURL = resolved.ChannelURL
			}
		}
		if cid == "" {
			skipped++
			continue
		}
		if feedURL == "" {
			feedURL = youtube.FeedURLForChannel(cid)
		}
		if chURL == "" {
			chURL = "https://www.youtube.com/channel/" + cid
		}
		if title == "" {
			title = cid
		}

		res, err := s.DB.ExecContext(r.Context(), `
			INSERT OR IGNORE INTO youtube_channels (channel_id, title, feed_url, channel_url, poll_interval_minutes)
			VALUES (?, ?, ?, ?, ?)
		`, cid, title, feedURL, chURL, s.Cfg.YouTubePollMinutes)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				imported++
			} else {
				skipped++
			}
		} else {
			skipped++
		}
	}

	// Trigger background poll for newly imported channels
	go s.Scheduler.PollDueYouTubeChannels(context.Background())

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"total_parsed": len(items),
		"imported":     imported,
		"skipped":      skipped,
	})
}

func (s *Server) HandleLoadChannelHistory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid channel id")
		return
	}

	var channelID, feedURL string
	err = s.DB.QueryRowContext(r.Context(), `SELECT channel_id, feed_url FROM youtube_channels WHERE id = ?`, id).Scan(&channelID, &feedURL)
	if err != nil {
		writeError(w, http.StatusNotFound, "channel not found")
		return
	}

	videos, err := s.YT.FetchChannelVideos(r.Context(), channelID, 200)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	inserted := 0
	for _, v := range videos {
		res, err := s.DB.ExecContext(r.Context(), `
			INSERT OR IGNORE INTO youtube_videos (video_id, channel_db_id, title, description, thumbnail_url, video_url, published_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, v.VideoID, id, v.Title, v.Description, v.ThumbnailURL, v.VideoURL, v.PublishedAt)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				inserted++
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"total_fetched": len(videos),
		"new_videos":    inserted,
	})
}

func (s *Server) HandleListYouTubeRules(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT id, user_id, keyword, action, created_at FROM youtube_rules WHERE user_id = ? ORDER BY id DESC
	`, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	rules := []models.YouTubeRule{}
	for rows.Next() {
		var rl models.YouTubeRule
		if err := rows.Scan(&rl.ID, &rl.UserID, &rl.Keyword, &rl.Action, &rl.CreatedAt); err == nil {
			rules = append(rules, rl)
		}
	}
	writeJSON(w, http.StatusOK, rules)
}

func (s *Server) HandleCreateYouTubeRule(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	var req struct {
		Keyword string `json:"keyword"`
		Action  string `json:"action"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Keyword = strings.TrimSpace(req.Keyword)
	if req.Keyword == "" {
		writeError(w, http.StatusBadRequest, "keyword is required")
		return
	}
	if req.Action != "tag" {
		req.Action = "hide"
	}

	res, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO youtube_rules (user_id, keyword, action) VALUES (?, ?, ?)
	`, claims.UserID, req.Keyword, req.Action)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create rule")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, models.YouTubeRule{
		ID:      id,
		UserID:  claims.UserID,
		Keyword: req.Keyword,
		Action:  req.Action,
	})
}

func (s *Server) HandleDeleteYouTubeRule(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid rule id")
		return
	}
	_, _ = s.DB.ExecContext(r.Context(), `DELETE FROM youtube_rules WHERE id = ? AND user_id = ?`, id, claims.UserID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
