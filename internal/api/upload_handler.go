package api

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/go-chi/chi/v5"
)

// HandleUploadMedia streams an uploaded movie, episode, video, or audio file
// directly into the selected library's folder and scans it immediately.
func (s *Server) HandleUploadMedia(w http.ResponseWriter, r *http.Request) {
	libID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || libID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid library id")
		return
	}

	var lib models.Library
	err = s.DB.QueryRowContext(r.Context(), `
		SELECT id, name, path, media_type, scan_interval_minutes FROM libraries WHERE id = ?
	`, libID).Scan(&lib.ID, &lib.Name, &lib.Path, &lib.MediaType, &lib.ScanIntervalMinutes)
	if err != nil {
		writeError(w, http.StatusNotFound, "library not found")
		return
	}

	// Stream multipart form (32MB in memory, rest spilled to temp files)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse upload form: "+err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	cleanName := filepath.Base(header.Filename)
	if cleanName == "" || cleanName == "." || cleanName == ".." {
		writeError(w, http.StatusBadRequest, "invalid filename")
		return
	}

	destDir := lib.Path
	seriesName := strings.TrimSpace(r.FormValue("series_name"))
	seasonStr := strings.TrimSpace(r.FormValue("season"))

	if lib.MediaType == "shows" && seriesName != "" {
		safeSeries := strings.NewReplacer("/", "_", "\\", "_", "..", "").Replace(seriesName)
		seasonNum, _ := strconv.Atoi(seasonStr)
		if seasonNum <= 0 {
			seasonNum = 1
		}
		destDir = filepath.Join(lib.Path, safeSeries, fmt.Sprintf("Season %02d", seasonNum))
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create destination folder")
		return
	}

	destPath := filepath.Join(destDir, cleanName)
	out, err := os.Create(destPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to write uploaded file")
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		writeError(w, http.StatusInternalServerError, "failed while saving file")
		return
	}
	out.Close()

	count, err := s.Scanner.ScanLibrary(r.Context(), lib)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "uploaded, but scan failed: "+err.Error())
		return
	}

	s.Hub.Broadcast("library:scanned", map[string]interface{}{
		"library_id": lib.ID,
		"name":       lib.Name,
		"count":      count,
	})

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"status":    "uploaded",
		"file_path": destPath,
		"count":     count,
	})
}
