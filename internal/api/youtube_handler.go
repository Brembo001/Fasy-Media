package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/go-chi/chi/v5"
)

func (s *Server) HandleListYouTubeCategories(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT id, user_id, name, color, sort_order, created_at
		FROM youtube_categories WHERE user_id = ?
		ORDER BY sort_order ASC, name ASC
	`, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	cats := []models.YouTubeCategory{}
	for rows.Next() {
		var c models.YouTubeCategory
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.Color, &c.SortOrder, &c.CreatedAt); err == nil {
			cats = append(cats, c)
		}
	}
	writeJSON(w, http.StatusOK, cats)
}

func (s *Server) HandleCreateYouTubeCategory(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	var req struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "category name is required")
		return
	}
	if req.Color == "" {
		req.Color = "#6366f1"
	}

	res, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO youtube_categories (user_id, name, color) VALUES (?, ?, ?)
	`, claims.UserID, req.Name, req.Color)
	if err != nil {
		writeError(w, http.StatusConflict, "category already exists")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, models.YouTubeCategory{
		ID:     id,
		UserID: claims.UserID,
		Name:   req.Name,
		Color:  req.Color,
	})
}

func (s *Server) HandleDeleteYouTubeCategory(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid category id")
		return
	}
	_, _ = s.DB.ExecContext(r.Context(), `DELETE FROM youtube_categories WHERE id = ? AND user_id = ?`, id, claims.UserID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) HandleListYouTubeChannels(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	channels, err := s.queryYouTubeChannels(r.Context(), claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	writeJSON(w, http.StatusOK, channels)
}

func (s *Server) HandleAddYouTubeChannel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Input               string `json:"input"` // URL, @handle, or UC... channel ID
		CategoryID          *int64 `json:"category_id"`
		PollIntervalMinutes int    `json:"poll_interval_minutes"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.PollIntervalMinutes <= 0 {
		req.PollIntervalMinutes = s.Cfg.YouTubePollMinutes
	}

	resolved, err := s.YT.ResolveChannel(r.Context(), req.Input)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	res, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO youtube_channels (channel_id, handle, title, description, thumbnail_url, feed_url, channel_url, category_id, poll_interval_minutes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, resolved.ChannelID, resolved.Handle, resolved.Title, resolved.Description, resolved.ThumbnailURL, resolved.FeedURL, resolved.ChannelURL, req.CategoryID, req.PollIntervalMinutes)
	if err != nil {
		writeError(w, http.StatusConflict, "channel is already followed")
		return
	}
	dbID, _ := res.LastInsertId()

	// Immediately fetch initial videos
	_, _ = s.Scheduler.RefreshChannel(r.Context(), dbID, resolved.FeedURL)

	writeJSON(w, http.StatusCreated, models.YouTubeChannel{
		ID:                  dbID,
		ChannelID:           resolved.ChannelID,
		Handle:              resolved.Handle,
		Title:               resolved.Title,
		Description:         resolved.Description,
		ThumbnailURL:        resolved.ThumbnailURL,
		FeedURL:             resolved.FeedURL,
		ChannelURL:          resolved.ChannelURL,
		CategoryID:          req.CategoryID,
		PollIntervalMinutes: req.PollIntervalMinutes,
	})
}

func (s *Server) HandleUpdateYouTubeChannel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid channel id")
		return
	}
	var req struct {
		CategoryID          *int64 `json:"category_id"`
		PollIntervalMinutes int    `json:"poll_interval_minutes"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.PollIntervalMinutes > 0 {
		_, err = s.DB.ExecContext(r.Context(), `
			UPDATE youtube_channels SET category_id = ?, poll_interval_minutes = ? WHERE id = ?
		`, req.CategoryID, req.PollIntervalMinutes, id)
	} else {
		_, err = s.DB.ExecContext(r.Context(), `
			UPDATE youtube_channels SET category_id = ? WHERE id = ?
		`, req.CategoryID, id)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update channel")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Server) HandleDeleteYouTubeChannel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid channel id")
		return
	}
	_, _ = s.DB.ExecContext(r.Context(), `DELETE FROM youtube_channels WHERE id = ?`, id)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) HandleRefreshYouTubeChannel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid channel id")
		return
	}
	var feedURL string
	if err := s.DB.QueryRowContext(r.Context(), `SELECT feed_url FROM youtube_channels WHERE id = ?`, id).Scan(&feedURL); err != nil {
		writeError(w, http.StatusNotFound, "channel not found")
		return
	}
	inserted, err := s.Scheduler.RefreshChannel(r.Context(), id, feedURL)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"status": "refreshed", "new_videos": inserted})
}

func (s *Server) HandleRefreshAllYouTube(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.QueryContext(r.Context(), `SELECT id, feed_url FROM youtube_channels`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	type pair struct {
		id      int64
		feedURL string
	}
	var list []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.id, &p.feedURL); err == nil {
			list = append(list, p)
		}
	}
	rows.Close()

	totalNew := 0
	for _, p := range list {
		if n, err := s.Scheduler.RefreshChannel(r.Context(), p.id, p.feedURL); err == nil {
			totalNew += n
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"channels_checked": len(list),
		"new_videos":       totalNew,
	})
}

func (s *Server) HandleYouTubeFeed(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	q := r.URL.Query()

	var channelID, categoryID int64
	if c, err := strconv.ParseInt(q.Get("channel_id"), 10, 64); err == nil {
		channelID = c
	}
	if c, err := strconv.ParseInt(q.Get("category_id"), 10, 64); err == nil {
		categoryID = c
	}

	limit := 50
	if l, err := strconv.Atoi(q.Get("limit")); err == nil && l > 0 && l <= 200 {
		limit = l
	}
	offset := 0
	if o, err := strconv.Atoi(q.Get("offset")); err == nil && o >= 0 {
		offset = o
	}

	videos, err := s.queryYouTubeFeed(r.Context(), claims.UserID, channelID, categoryID, q.Get("watched"), q.Get("watch_later"), q.Get("q"), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load feed")
		return
	}
	writeJSON(w, http.StatusOK, videos)
}

func (s *Server) HandleYouTubeVideoState(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid video id")
		return
	}
	var req struct {
		Watched    *bool `json:"watched"`
		WatchLater *bool `json:"watch_later"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var curWatched, curWatchLater int
	_ = s.DB.QueryRowContext(r.Context(), `
		SELECT watched, watch_later FROM youtube_user_state WHERE user_id = ? AND video_db_id = ?
	`, claims.UserID, id).Scan(&curWatched, &curWatchLater)

	if req.Watched != nil {
		if *req.Watched {
			curWatched = 1
		} else {
			curWatched = 0
		}
	}
	if req.WatchLater != nil {
		if *req.WatchLater {
			curWatchLater = 1
		} else {
			curWatchLater = 0
		}
	}

	_, err = s.DB.ExecContext(r.Context(), `
		INSERT INTO youtube_user_state (user_id, video_db_id, watched, watch_later, updated_at)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(user_id, video_db_id) DO UPDATE SET
			watched = excluded.watched,
			watch_later = excluded.watch_later,
			updated_at = CURRENT_TIMESTAMP
	`, claims.UserID, id, curWatched, curWatchLater)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update video state")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{
		"watched":     curWatched == 1,
		"watch_later": curWatchLater == 1,
	})
}

func (s *Server) queryYouTubeChannels(ctx context.Context, userID int64) ([]models.YouTubeChannel, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT c.id, c.channel_id, c.handle, c.title, c.description, c.thumbnail_url, c.feed_url,
		       c.channel_url, c.category_id, COALESCE(cat.name, ''), c.poll_interval_minutes,
		       c.last_checked_at, c.last_error, c.created_at,
		       COUNT(CASE WHEN COALESCE(us.watched, 0) = 0 AND v.id IS NOT NULL THEN 1 END) AS unwatched_count
		FROM youtube_channels c
		LEFT JOIN youtube_categories cat ON cat.id = c.category_id
		LEFT JOIN youtube_videos v ON v.channel_db_id = c.id
		LEFT JOIN youtube_user_state us ON us.video_db_id = v.id AND us.user_id = ?
		GROUP BY c.id
		ORDER BY c.title ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	channels := []models.YouTubeChannel{}
	for rows.Next() {
		var ch models.YouTubeChannel
		var catID sql.NullInt64
		var lastChecked sql.NullTime
		if err := rows.Scan(
			&ch.ID, &ch.ChannelID, &ch.Handle, &ch.Title, &ch.Description, &ch.ThumbnailURL, &ch.FeedURL,
			&ch.ChannelURL, &catID, &ch.CategoryName, &ch.PollIntervalMinutes,
			&lastChecked, &ch.LastError, &ch.CreatedAt, &ch.UnwatchedCount,
		); err == nil {
			if catID.Valid {
				v := catID.Int64
				ch.CategoryID = &v
			}
			if lastChecked.Valid {
				ch.LastCheckedAt = &lastChecked.Time
			}
			channels = append(channels, ch)
		}
	}
	return channels, nil
}

func (s *Server) queryYouTubeFeed(ctx context.Context, userID, channelID, categoryID int64, watchedFilter, watchLaterFilter, search string, limit, offset int) ([]models.YouTubeVideo, error) {
	var conds []string
	args := []interface{}{userID}

	if channelID > 0 {
		conds = append(conds, "c.id = ?")
		args = append(args, channelID)
	}
	if categoryID > 0 {
		conds = append(conds, "c.category_id = ?")
		args = append(args, categoryID)
	}
	if watchedFilter == "0" || watchedFilter == "false" {
		conds = append(conds, "COALESCE(us.watched, 0) = 0")
	} else if watchedFilter == "1" || watchedFilter == "true" {
		conds = append(conds, "COALESCE(us.watched, 0) = 1")
	}
	if watchLaterFilter == "1" || watchLaterFilter == "true" {
		conds = append(conds, "COALESCE(us.watch_later, 0) = 1")
	}
	if strings.TrimSpace(search) != "" {
		conds = append(conds, "(v.title LIKE ? OR c.title LIKE ? OR v.description LIKE ?)")
		pat := "%" + strings.TrimSpace(search) + "%"
		args = append(args, pat, pat, pat)
	}

	// Apply user's 'hide' keyword rules
	conds = append(conds, `NOT EXISTS (
		SELECT 1 FROM youtube_rules r
		WHERE r.user_id = ? AND r.action = 'hide' AND LOWER(v.title) LIKE '%' || LOWER(r.keyword) || '%'
	)`)
	args = append(args, userID)

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT v.id, v.video_id, v.channel_db_id, c.channel_id, c.title, c.thumbnail_url,
		       v.title, v.description, v.thumbnail_url, v.video_url, v.published_at, v.discovered_at,
		       COALESCE(us.watched, 0), COALESCE(us.watch_later, 0)
		FROM youtube_videos v
		JOIN youtube_channels c ON c.id = v.channel_db_id
		LEFT JOIN youtube_user_state us ON us.video_db_id = v.id AND us.user_id = ?
		%s
		ORDER BY v.published_at DESC
		LIMIT %d OFFSET %d
	`, where, limit, offset)

	rows, err := s.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	videos := []models.YouTubeVideo{}
	for rows.Next() {
		var v models.YouTubeVideo
		var wInt, wlInt int
		if err := rows.Scan(
			&v.ID, &v.VideoID, &v.ChannelDBID, &v.ChannelID, &v.ChannelTitle, &v.ChannelThumbnail,
			&v.Title, &v.Description, &v.ThumbnailURL, &v.VideoURL, &v.PublishedAt, &v.DiscoveredAt,
			&wInt, &wlInt,
		); err == nil {
			v.Watched = wInt == 1
			v.WatchLater = wlInt == 1
			videos = append(videos, v)
		}
	}
	return videos, nil
}
