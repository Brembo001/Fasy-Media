package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/go-chi/chi/v5"
)

func (s *Server) HandleSearchSubtitles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	lang := r.URL.Query().Get("lang")
	if q == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}
	cfg := s.loadProviderConfig(r.Context())
	res, err := s.Metadata.SearchOpenSubtitles(r.Context(), cfg.OpenSubtitlesKey, q, lang)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) HandleDownloadSubtitle(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media id")
		return
	}
	var req struct {
		FileID   int64  `json:"file_id"`
		Language string `json:"language"`
	}
	if err := readJSON(r, &req); err != nil || req.FileID <= 0 {
		writeError(w, http.StatusBadRequest, "file_id is required")
		return
	}

	var filePath, subsJSON string
	if err := s.DB.QueryRowContext(r.Context(), `SELECT file_path, subtitles_json FROM media_items WHERE id = ?`, id).Scan(&filePath, &subsJSON); err != nil {
		writeError(w, http.StatusNotFound, "media item not found")
		return
	}

	cfg := s.loadProviderConfig(r.Context())
	destPath, err := s.Metadata.DownloadOpenSubtitle(r.Context(), cfg.OpenSubtitlesKey, req.FileID, filePath, req.Language)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var tracks []models.SubtitleTrack
	_ = json.Unmarshal([]byte(subsJSON), &tracks)
	newTrack := models.SubtitleTrack{
		Index:    len(tracks),
		Language: req.Language,
		Title:    "OpenSubtitles (" + req.Language + ")",
		Format:   "srt",
		External: true,
		FilePath: destPath,
	}
	tracks = append(tracks, newTrack)
	updatedJSON, _ := json.Marshal(tracks)
	_, _ = s.DB.ExecContext(r.Context(), `UPDATE media_items SET subtitles_json = ? WHERE id = ?`, string(updatedJSON), id)

	writeJSON(w, http.StatusCreated, newTrack)
}

func (s *Server) HandleGetTranscodingSettings(w http.ResponseWriter, r *http.Request) {
	var hw string
	_ = s.DB.QueryRowContext(r.Context(), `SELECT value FROM app_settings WHERE key = 'hw_accel'`).Scan(&hw)
	if hw == "" {
		hw = "none"
	}
	writeJSON(w, http.StatusOK, map[string]string{"hw_accel": hw})
}

func (s *Server) HandleSaveTranscodingSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		HWAccel string `json:"hw_accel"` // none, vaapi, nvenc, qsv
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	switch req.HWAccel {
	case "none", "vaapi", "nvenc", "qsv":
	default:
		writeError(w, http.StatusBadRequest, "hw_accel must be none, vaapi, nvenc, or qsv")
		return
	}
	_, _ = s.DB.ExecContext(r.Context(), `
		INSERT INTO app_settings (key, value, updated_at) VALUES ('hw_accel', ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP
	`, req.HWAccel)
	writeJSON(w, http.StatusOK, map[string]string{"hw_accel": req.HWAccel})
}
