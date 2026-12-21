package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/Brembo001/Fasy-Media/internal/streaming"
	"github.com/go-chi/chi/v5"
)

func (s *Server) HandleListLibraries(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT l.id, l.name, l.path, l.media_type, l.scan_interval_minutes, l.last_scanned_at, l.created_at,
		       COUNT(m.id) AS item_count
		FROM libraries l
		LEFT JOIN media_items m ON m.library_id = l.id
		GROUP BY l.id
		ORDER BY l.id ASC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	libs := []models.Library{}
	for rows.Next() {
		var l models.Library
		var last sql.NullTime
		if err := rows.Scan(&l.ID, &l.Name, &l.Path, &l.MediaType, &l.ScanIntervalMinutes, &last, &l.CreatedAt, &l.ItemCount); err == nil {
			if last.Valid {
				l.LastScannedAt = &last.Time
			}
			libs = append(libs, l)
		}
	}
	writeJSON(w, http.StatusOK, libs)
}

func (s *Server) HandleCreateLibrary(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name                string `json:"name"`
		Path                string `json:"path"`
		MediaType           string `json:"media_type"`
		ScanIntervalMinutes int    `json:"scan_interval_minutes"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Path = strings.TrimSpace(req.Path)
	if req.Name == "" || req.Path == "" {
		writeError(w, http.StatusBadRequest, "name and path are required")
		return
	}
	switch req.MediaType {
	case "movies", "shows", "videos", "music":
	default:
		writeError(w, http.StatusBadRequest, "media_type must be movies, shows, videos, or music")
		return
	}
	if strings.Contains(req.Path, "..") {
		writeError(w, http.StatusBadRequest, "invalid directory path")
		return
	}
	cleanPath, err := filepath.Abs(filepath.Clean(req.Path))
	if err != nil || !filepath.IsAbs(cleanPath) {
		writeError(w, http.StatusBadRequest, "invalid directory path")
		return
	}
	req.Path = cleanPath
	if info, err := os.Stat(cleanPath); err != nil || !info.IsDir() {
		writeError(w, http.StatusBadRequest, "directory path does not exist on server")
		return
	}
	if req.ScanIntervalMinutes <= 0 {
		req.ScanIntervalMinutes = s.Cfg.ScanIntervalMinutes
	}

	res, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO libraries (name, path, media_type, scan_interval_minutes)
		VALUES (?, ?, ?, ?)
	`, req.Name, req.Path, req.MediaType, req.ScanIntervalMinutes)
	if err != nil {
		writeError(w, http.StatusConflict, "library path already exists")
		return
	}
	id, _ := res.LastInsertId()
	lib := models.Library{
		ID:                  id,
		Name:                req.Name,
		Path:                req.Path,
		MediaType:           req.MediaType,
		ScanIntervalMinutes: req.ScanIntervalMinutes,
	}

	go func() {
		n, err := s.Scanner.ScanLibrary(context.Background(), lib)
		if err == nil {
			s.Hub.Broadcast("library:scanned", map[string]interface{}{
				"library_id": lib.ID,
				"name":       lib.Name,
				"count":      n,
			})
		}
	}()

	writeJSON(w, http.StatusCreated, lib)
}

func (s *Server) HandleDeleteLibrary(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid library id")
		return
	}
	_, err = s.DB.ExecContext(r.Context(), `DELETE FROM libraries WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete library")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) HandleScanLibrary(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid library id")
		return
	}
	var lib models.Library
	err = s.DB.QueryRowContext(r.Context(), `
		SELECT id, name, path, media_type, scan_interval_minutes FROM libraries WHERE id = ?
	`, id).Scan(&lib.ID, &lib.Name, &lib.Path, &lib.MediaType, &lib.ScanIntervalMinutes)
	if err != nil {
		writeError(w, http.StatusNotFound, "library not found")
		return
	}

	count, err := s.Scanner.ScanLibrary(r.Context(), lib)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.Hub.Broadcast("library:scanned", map[string]interface{}{
		"library_id": lib.ID,
		"name":       lib.Name,
		"count":      count,
	})
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "scanned",
		"count":  count,
	})
}

func (s *Server) HandleListMedia(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	q := r.URL.Query()
	mediaType := strings.TrimSpace(q.Get("type"))
	series := strings.TrimSpace(q.Get("series"))
	search := strings.TrimSpace(q.Get("q"))
	libIDStr := strings.TrimSpace(q.Get("library_id"))
	favOnly := q.Get("favorite") == "1" || q.Get("favorite") == "true"

	limit := 60
	if l, err := strconv.Atoi(q.Get("limit")); err == nil && l > 0 && l <= 200 {
		limit = l
	}
	offset := 0
	if o, err := strconv.Atoi(q.Get("offset")); err == nil && o >= 0 {
		offset = o
	}

	var conds []string
	var args []interface{}

	if mediaType != "" {
		conds = append(conds, "m.media_type = ?")
		args = append(args, mediaType)
	}
	if series != "" {
		conds = append(conds, "m.series_name = ?")
		args = append(args, series)
	}
	if libIDStr != "" {
		if lid, err := strconv.ParseInt(libIDStr, 10, 64); err == nil {
			conds = append(conds, "m.library_id = ?")
			args = append(args, lid)
		}
	}
	if search != "" {
		conds = append(conds, "(m.title LIKE ? OR m.series_name LIKE ? OR m.artist LIKE ? OR m.album LIKE ?)")
		pat := "%" + search + "%"
		args = append(args, pat, pat, pat, pat)
	}
	if favOnly {
		conds = append(conds, "fav.item_id IS NOT NULL")
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	order := "ORDER BY m.added_at DESC"
	if series != "" {
		order = "ORDER BY m.season_number ASC, m.episode_number ASC"
	}
	clause := fmt.Sprintf("%s %s LIMIT %d OFFSET %d", where, order, limit, offset)

	items, err := s.queryMedia(r.Context(), claims.UserID, clause, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to query media")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) HandleListShows(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT series_name, COUNT(*) AS ep_count, COUNT(DISTINCT season_number) AS season_count,
		       MIN(id) AS sample_id, MAX(CASE WHEN poster_path != '' THEN 1 ELSE 0 END) AS has_poster, MAX(year) AS year
		FROM media_items
		WHERE media_type = 'episode' AND series_name != ''
		GROUP BY series_name
		ORDER BY series_name ASC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	shows := []models.ShowSummary{}
	for rows.Next() {
		var sh models.ShowSummary
		var hasPosterInt int
		if err := rows.Scan(&sh.SeriesName, &sh.EpisodeCount, &sh.SeasonCount, &sh.SampleID, &hasPosterInt, &sh.Year); err == nil {
			sh.HasPoster = hasPosterInt == 1
			shows = append(shows, sh)
		}
	}
	writeJSON(w, http.StatusOK, shows)
}

func (s *Server) HandleGetMedia(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media id")
		return
	}
	items, err := s.queryMedia(r.Context(), claims.UserID, "WHERE m.id = ?", id)
	if err != nil || len(items) == 0 {
		writeError(w, http.StatusNotFound, "media item not found")
		return
	}
	writeJSON(w, http.StatusOK, items[0])
}

func (s *Server) HandleSaveProgress(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media id")
		return
	}
	var req struct {
		PositionSeconds float64 `json:"position_seconds"`
		DurationSeconds float64 `json:"duration_seconds"`
		Completed       bool    `json:"completed"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.DurationSeconds > 0 && req.PositionSeconds/req.DurationSeconds >= 0.92 {
		req.Completed = true
	}
	compInt := 0
	if req.Completed {
		compInt = 1
	}

	_, err = s.DB.ExecContext(r.Context(), `
		INSERT INTO watch_history (user_id, media_id, position_seconds, duration_seconds, completed, updated_at)
		VALUES (?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(user_id, media_id) DO UPDATE SET
			position_seconds = excluded.position_seconds,
			duration_seconds = CASE WHEN excluded.duration_seconds > 0 THEN excluded.duration_seconds ELSE watch_history.duration_seconds END,
			completed = excluded.completed,
			updated_at = CURRENT_TIMESTAMP
	`, claims.UserID, id, req.PositionSeconds, req.DurationSeconds, compInt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save progress")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"status": "saved", "completed": req.Completed})
}

func (s *Server) HandleToggleFavorite(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media id")
		return
	}

	var exists int
	_ = s.DB.QueryRowContext(r.Context(), `
		SELECT COUNT(*) FROM favorites WHERE user_id = ? AND item_type = 'media' AND item_id = ?
	`, claims.UserID, id).Scan(&exists)

	if exists > 0 {
		_, _ = s.DB.ExecContext(r.Context(), `
			DELETE FROM favorites WHERE user_id = ? AND item_type = 'media' AND item_id = ?
		`, claims.UserID, id)
		writeJSON(w, http.StatusOK, map[string]bool{"is_favorite": false})
	} else {
		_, _ = s.DB.ExecContext(r.Context(), `
			INSERT INTO favorites (user_id, item_type, item_id) VALUES (?, 'media', ?)
		`, claims.UserID, id)
		writeJSON(w, http.StatusOK, map[string]bool{"is_favorite": true})
	}
}

func (s *Server) queryMedia(ctx context.Context, userID int64, extraSQL string, extraArgs ...interface{}) ([]models.MediaItem, error) {
	baseQuery := `
		SELECT m.id, m.library_id, m.media_type, m.title, m.sort_title, m.overview, m.year,
		       m.series_name, m.season_number, m.episode_number, m.artist, m.album,
		       m.file_path, m.file_size, m.duration_seconds, m.video_codec, m.audio_codec,
		       m.width, m.height, m.poster_path, m.backdrop_path, m.subtitles_json, m.audio_tracks_json, m.added_at,
		       COALESCE(wh.position_seconds, 0), COALESCE(wh.completed, 0),
		       CASE WHEN fav.item_id IS NOT NULL THEN 1 ELSE 0 END
		FROM media_items m
		LEFT JOIN watch_history wh ON wh.media_id = m.id AND wh.user_id = ?
		LEFT JOIN favorites fav ON fav.item_id = m.id AND fav.item_type = 'media' AND fav.user_id = ?
	`
	args := append([]interface{}{userID, userID}, extraArgs...)
	rows, err := s.DB.QueryContext(ctx, baseQuery+" "+extraSQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.MediaItem{}
	for rows.Next() {
		var m models.MediaItem
		var subsJSON, audioJSON string
		var compInt, favInt int
		err := rows.Scan(
			&m.ID, &m.LibraryID, &m.MediaType, &m.Title, &m.SortTitle, &m.Overview, &m.Year,
			&m.SeriesName, &m.SeasonNumber, &m.EpisodeNumber, &m.Artist, &m.Album,
			&m.FilePath, &m.FileSize, &m.DurationSeconds, &m.VideoCodec, &m.AudioCodec,
			&m.Width, &m.Height, &m.PosterPath, &m.BackdropPath, &subsJSON, &audioJSON, &m.AddedAt,
			&m.PositionSeconds, &compInt, &favInt,
		)
		if err != nil {
			continue
		}
		m.HasPoster = m.PosterPath != ""
		m.HasBackdrop = m.BackdropPath != ""
		m.Completed = compInt == 1
		m.IsFavorite = favInt == 1
		m.DirectPlay = streaming.CanDirectPlay(m.FilePath, m.VideoCodec, m.AudioCodec)
		_ = json.Unmarshal([]byte(subsJSON), &m.Subtitles)
		_ = json.Unmarshal([]byte(audioJSON), &m.AudioTracks)
		if m.Subtitles == nil {
			m.Subtitles = []models.SubtitleTrack{}
		}
		if m.AudioTracks == nil {
			m.AudioTracks = []models.AudioTrack{}
		}
		items = append(items, m)
	}
	return items, nil
}
