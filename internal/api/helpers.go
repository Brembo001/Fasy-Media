package api

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/Brembo001/Fasy-Media/internal/config"
	"github.com/Brembo001/Fasy-Media/internal/library"
	"github.com/Brembo001/Fasy-Media/internal/metadata"
	"github.com/Brembo001/Fasy-Media/internal/streaming"
	"github.com/Brembo001/Fasy-Media/internal/worker"
	"github.com/Brembo001/Fasy-Media/internal/ws"
	"github.com/Brembo001/Fasy-Media/internal/youtube"
)

type Server struct {
	DB         *sql.DB
	Cfg        *config.Config
	YT         *youtube.Client
	Scanner    *library.Scanner
	Transcoder *streaming.Transcoder
	Metadata   *metadata.Client
	Scheduler  *worker.Scheduler
	Hub        *ws.Hub
	RoomHub    *ws.RoomHub
	RestartFn  func()
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(r *http.Request, dst interface{}) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	return dec.Decode(dst)
}
