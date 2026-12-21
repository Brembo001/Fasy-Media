package api

import (
	"fmt"
	"net"
	"net/http"

	"github.com/Brembo001/Fasy-Media/internal/models"
)

func (s *Server) HandleDashboard(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	ctx := r.Context()

	resp := models.DashboardResponse{
		ContinueWatching: []models.MediaItem{},
		RecentMovies:     []models.MediaItem{},
		RecentEpisodes:   []models.MediaItem{},
		Recommended:      []models.MediaItem{},
		LatestYouTube:    []models.YouTubeVideo{},
		FavoriteChannels: []models.YouTubeChannel{},
	}

	// Continue watching
	if items, err := s.queryMedia(ctx, claims.UserID, `
		WHERE wh.user_id = ? AND wh.completed = 0 AND wh.position_seconds > 5
		ORDER BY wh.updated_at DESC LIMIT 12
	`, claims.UserID); err == nil {
		resp.ContinueWatching = items
	}

	// Recent movies
	if items, err := s.queryMedia(ctx, claims.UserID, `
		WHERE m.media_type = 'movie'
		ORDER BY m.added_at DESC LIMIT 12
	`); err == nil {
		resp.RecentMovies = items
	}

	// Recent episodes
	if items, err := s.queryMedia(ctx, claims.UserID, `
		WHERE m.media_type = 'episode'
		ORDER BY m.added_at DESC LIMIT 12
	`); err == nil {
		resp.RecentEpisodes = items
	}

	// Recommended from user's library (unwatched or favorites)
	if items, err := s.queryMedia(ctx, claims.UserID, `
		WHERE (wh.completed IS NULL OR wh.completed = 0)
		ORDER BY RANDOM() LIMIT 10
	`); err == nil {
		resp.Recommended = items
	}

	// Latest YouTube uploads
	if videos, err := s.queryYouTubeFeed(ctx, claims.UserID, 0, 0, "", "", "", 12, 0); err == nil {
		resp.LatestYouTube = videos
	}

	// Channels list (first 8)
	if channels, err := s.queryYouTubeChannels(ctx, claims.UserID); err == nil {
		if len(channels) > 8 {
			channels = channels[:8]
		}
		resp.FavoriteChannels = channels
	}

	// Stats
	_ = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM media_items WHERE media_type = 'movie'`).Scan(&resp.Stats.TotalMovies)
	_ = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM media_items WHERE media_type = 'episode'`).Scan(&resp.Stats.TotalEpisodes)
	_ = s.DB.QueryRowContext(ctx, `SELECT COUNT(DISTINCT series_name) FROM media_items WHERE media_type = 'episode' AND series_name != ''`).Scan(&resp.Stats.TotalShows)
	_ = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM media_items WHERE media_type = 'video'`).Scan(&resp.Stats.TotalVideos)
	_ = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM media_items WHERE media_type = 'track'`).Scan(&resp.Stats.TotalTracks)
	_ = s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM youtube_channels`).Scan(&resp.Stats.TotalYouTubeChannels)
	_ = s.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM youtube_videos v
		LEFT JOIN youtube_user_state s ON s.video_db_id = v.id AND s.user_id = ?
		WHERE COALESCE(s.watched, 0) = 0
	`, claims.UserID).Scan(&resp.Stats.UnwatchedYouTube)
	_ = s.DB.QueryRowContext(ctx, `
		SELECT COALESCE(total_seconds, 0) FROM user_watch_stats WHERE user_id = ?
	`, claims.UserID).Scan(&resp.Stats.TotalWatchSeconds)

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) HandleGetWatchTime(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	var total int64
	_ = s.DB.QueryRowContext(r.Context(), `SELECT COALESCE(total_seconds, 0) FROM user_watch_stats WHERE user_id = ?`, claims.UserID).Scan(&total)
	writeJSON(w, http.StatusOK, map[string]int64{"total_seconds": total})
}

func (s *Server) HandleAddWatchTime(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	var req struct {
		Seconds int64 `json:"seconds"`
	}
	if err := readJSON(r, &req); err != nil || req.Seconds <= 0 || req.Seconds > 300 {
		writeError(w, http.StatusBadRequest, "seconds must be between 1 and 300")
		return
	}

	_, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO user_watch_stats (user_id, total_seconds, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(user_id) DO UPDATE SET
			total_seconds = user_watch_stats.total_seconds + excluded.total_seconds,
			updated_at = CURRENT_TIMESTAMP
	`, claims.UserID, req.Seconds)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to record watch time")
		return
	}

	var total int64
	_ = s.DB.QueryRowContext(r.Context(), `SELECT total_seconds FROM user_watch_stats WHERE user_id = ?`, claims.UserID).Scan(&total)
	writeJSON(w, http.StatusOK, map[string]int64{"total_seconds": total})
}

func (s *Server) HandleListNotifications(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT id, user_id, type, title, message, link, read, created_at
		FROM notifications WHERE user_id = ?
		ORDER BY created_at DESC LIMIT 30
	`, claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	list := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		var readInt int
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Message, &n.Link, &readInt, &n.CreatedAt); err == nil {
			n.Read = readInt == 1
			list = append(list, n)
		}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) HandleReadAllNotifications(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	_, _ = s.DB.ExecContext(r.Context(), `UPDATE notifications SET read = 1 WHERE user_id = ?`, claims.UserID)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) HandleGetNetwork(w http.ResponseWriter, r *http.Request) {
	mode := "public"
	if s.Cfg.Host == "127.0.0.1" || s.Cfg.Host == "localhost" {
		mode = "localhost"
	}

	urls := []string{fmt.Sprintf("http://localhost:%d", s.Cfg.Port)}
	if mode == "public" {
		if addrs, err := net.InterfaceAddrs(); err == nil {
			for _, a := range addrs {
				if ipNet, ok := a.(*net.IPNet); ok && !ipNet.IP.IsLoopback() && ipNet.IP.To4() != nil {
					urls = append(urls, fmt.Sprintf("http://%s:%d", ipNet.IP.String(), s.Cfg.Port))
				}
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"bind_host":   s.Cfg.Host,
		"mode":        mode,
		"port":        s.Cfg.Port,
		"access_urls": urls,
	})
}

func (s *Server) HandleSetNetwork(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"` // "localhost" or "public"
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	host := "0.0.0.0"
	if req.Mode == "localhost" || req.Mode == "127.0.0.1" {
		host = "127.0.0.1"
	}
	if err := s.Cfg.SaveBindHost(host); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save network mode")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"bind_host":        host,
		"mode":             req.Mode,
		"restart_required": true,
	})
}
