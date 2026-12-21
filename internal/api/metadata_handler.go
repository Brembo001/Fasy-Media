package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Brembo001/Fasy-Media/internal/metadata"
	"github.com/go-chi/chi/v5"
)

func (s *Server) loadProviderConfig(ctx context.Context) metadata.ProviderConfig {
	var raw string
	_ = s.DB.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = 'metadata_providers'`).Scan(&raw)
	var cfg metadata.ProviderConfig
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &cfg)
	}
	return cfg
}

func (s *Server) HandleGetMetadataProviders(w http.ResponseWriter, r *http.Request) {
	cfg := s.loadProviderConfig(r.Context())
	// Mask keys slightly for non-admins or return full for admin
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) HandleSaveMetadataProviders(w http.ResponseWriter, r *http.Request) {
	var cfg metadata.ProviderConfig
	if err := readJSON(r, &cfg); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	b, _ := json.Marshal(cfg)
	_, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO app_settings (key, value, updated_at) VALUES ('metadata_providers', ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP
	`, string(b))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save metadata providers")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
}

func (s *Server) HandleEnrichMedia(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media id")
		return
	}

	var mediaType, title, seriesName string
	var year int
	err = s.DB.QueryRowContext(r.Context(), `
		SELECT media_type, title, series_name, year FROM media_items WHERE id = ?
	`, id).Scan(&mediaType, &title, &seriesName, &year)
	if err != nil {
		writeError(w, http.StatusNotFound, "media item not found")
		return
	}

	cfg := s.loadProviderConfig(r.Context())
	res, err := s.Metadata.Enrich(r.Context(), cfg, id, mediaType, title, seriesName, year)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	_, err = s.DB.ExecContext(r.Context(), `
		UPDATE media_items
		SET overview = CASE WHEN ? != '' THEN ? ELSE overview END,
		    year = CASE WHEN ? > 0 THEN ? ELSE year END,
		    poster_path = CASE WHEN ? != '' THEN ? ELSE poster_path END,
		    backdrop_path = CASE WHEN ? != '' THEN ? ELSE backdrop_path END
		WHERE id = ?
	`, res.Overview, res.Overview, res.Year, res.Year, res.PosterPath, res.PosterPath, res.BackdropPath, res.BackdropPath, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update media item")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":   "enriched",
		"source":   res.Source,
		"overview": res.Overview,
		"year":     res.Year,
	})
}
