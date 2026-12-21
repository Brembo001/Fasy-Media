package api

import (
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Brembo001/Fasy-Media/internal/updater"
)

func (s *Server) HandleCheckUpdates(w http.ResponseWriter, r *http.Request) {
	status, err := updater.CheckGitHub(r.Context())
	if err != nil {
		// Return partial status (with local changelog) instead of hard 500
		writeJSON(w, http.StatusOK, status)
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (s *Server) HandleAutoUpdate(w http.ResponseWriter, r *http.Request) {
	newCommit, err := updater.PerformAutoUpdate(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":     "updated",
		"commit":     newCommit,
		"restarting": true,
	})

	// Flush response and seamlessly re-exec the updated binary in place
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	go func() {
		time.Sleep(500 * time.Millisecond)
		if s.RestartFn != nil {
			s.RestartFn()
		}
		exe, err := filepath.Abs("bin/fasy-media")
		if err == nil {
			if _, statErr := os.Stat(exe); statErr == nil {
				_ = syscall.Exec(exe, os.Args, os.Environ())
			}
		}
	}()
}
