package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/go-chi/chi/v5"
)

var (
	reSRTTimestamp = regexp.MustCompile(`(\d{2}:\d{2}:\d{2}),(\d{3})`)
	reHLSSegment   = regexp.MustCompile(`^seg_[0-9]+\.ts$`)
)

func (s *Server) HandleDirectStream(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media id")
		return
	}

	var filePath string
	err = s.DB.QueryRowContext(r.Context(), `SELECT file_path FROM media_items WHERE id = ?`, id).Scan(&filePath)
	if err != nil {
		writeError(w, http.StatusNotFound, "media not found")
		return
	}

	f, err := os.Open(filePath)
	if err != nil {
		writeError(w, http.StatusNotFound, "media file missing on disk")
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "stat error")
		return
	}

	http.ServeContent(w, r, filepath.Base(filePath), stat.ModTime(), f)
}

func (s *Server) HandleHLSManifest(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media id")
		return
	}

	var filePath string
	err = s.DB.QueryRowContext(r.Context(), `SELECT file_path FROM media_items WHERE id = ?`, id).Scan(&filePath)
	if err != nil {
		writeError(w, http.StatusNotFound, "media not found")
		return
	}

	var hwAccel string
	_ = s.DB.QueryRowContext(r.Context(), `SELECT value FROM app_settings WHERE key = 'hw_accel'`).Scan(&hwAccel)
	if hwAccel == "" {
		hwAccel = "none"
	}

	dir, err := s.Transcoder.EnsureHLS(r.Context(), id, filePath, hwAccel)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	http.ServeFile(w, r, filepath.Join(dir, "master.m3u8"))
}

func (s *Server) HandleHLSSegment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid media id")
		return
	}
	seg := filepath.Base(chi.URLParam(r, "segment"))
	if !reHLSSegment.MatchString(seg) {
		writeError(w, http.StatusBadRequest, "invalid segment")
		return
	}
	baseDir := filepath.Clean(s.Cfg.TranscodeDir)
	p := filepath.Join(baseDir, strconv.FormatInt(id, 10), seg)
	if !strings.HasPrefix(p, baseDir+string(os.PathSeparator)) {
		writeError(w, http.StatusBadRequest, "invalid segment path")
		return
	}
	w.Header().Set("Content-Type", "video/mp2t")
	http.ServeFile(w, r, p)
}

func (s *Server) HandleSubtitle(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	idx, idxErr := strconv.Atoi(chi.URLParam(r, "index"))
	if err != nil || idxErr != nil {
		writeError(w, http.StatusBadRequest, "invalid parameters")
		return
	}

	var subsJSON string
	if err := s.DB.QueryRowContext(r.Context(), `SELECT subtitles_json FROM media_items WHERE id = ?`, id).Scan(&subsJSON); err != nil {
		writeError(w, http.StatusNotFound, "media not found")
		return
	}

	var tracks []models.SubtitleTrack
	_ = json.Unmarshal([]byte(subsJSON), &tracks)
	for _, t := range tracks {
		if t.Index == idx && t.External && t.FilePath != "" {
			data, err := os.ReadFile(t.FilePath)
			if err != nil {
				writeError(w, http.StatusNotFound, "subtitle file not found")
				return
			}
			w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
			if strings.EqualFold(t.Format, "srt") {
				vtt := "WEBVTT\n\n" + reSRTTimestamp.ReplaceAllString(strings.ReplaceAll(string(data), "\r\n", "\n"), "$1.$2")
				_, _ = w.Write([]byte(vtt))
				return
			}
			_, _ = w.Write(data)
			return
		}
	}

	writeError(w, http.StatusNotFound, "subtitle track not found")
}

func (s *Server) HandleArtwork(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	kind := chi.URLParam(r, "kind")
	if err != nil || (kind != "poster" && kind != "backdrop") {
		writeError(w, http.StatusBadRequest, "invalid artwork request")
		return
	}

	var poster, backdrop string
	if err := s.DB.QueryRowContext(r.Context(), `SELECT poster_path, backdrop_path FROM media_items WHERE id = ?`, id).Scan(&poster, &backdrop); err != nil {
		writeError(w, http.StatusNotFound, "media not found")
		return
	}

	target := poster
	if kind == "backdrop" && backdrop != "" {
		target = backdrop
	}
	if target == "" {
		writeError(w, http.StatusNotFound, "artwork not available")
		return
	}
	http.ServeFile(w, r, target)
}
