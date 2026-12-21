package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Brembo001/Fasy-Media/internal/api"
	"github.com/Brembo001/Fasy-Media/internal/config"
	"github.com/Brembo001/Fasy-Media/internal/db"
	"github.com/Brembo001/Fasy-Media/internal/library"
	"github.com/Brembo001/Fasy-Media/internal/metadata"
	"github.com/Brembo001/Fasy-Media/internal/streaming"
	"github.com/Brembo001/Fasy-Media/internal/worker"
	"github.com/Brembo001/Fasy-Media/internal/ws"
	"github.com/Brembo001/Fasy-Media/internal/youtube"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	// Ask user whether to bind to localhost (127.0.0.1) or all interfaces (0.0.0.0)
	// if running interactively and FASY_HOST was not explicitly set.
	cfg.PromptBindHostIfInteractive()

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	defer database.Close()

	ytClient := youtube.NewClient()
	scanner := library.NewScanner(database, cfg.FFprobeBin)
	transcoder := streaming.NewTranscoder(cfg.FFmpegBin, cfg.TranscodeDir)
	metaClient := metadata.NewClient(cfg.DataDir)
	hub := ws.NewHub()
	roomHub := ws.NewRoomHub()
	scheduler := worker.NewScheduler(database, ytClient, scanner, hub)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go scheduler.Start(ctx)

	srv := &api.Server{
		DB:         database,
		Cfg:        cfg,
		YT:         ytClient,
		Scanner:    scanner,
		Transcoder: transcoder,
		Metadata:   metaClient,
		Scheduler:  scheduler,
		Hub:        hub,
		RoomHub:    roomHub,
	}

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	srv.RestartFn = func() {
		_ = httpServer.Close()
		_ = database.Close()
	}

	go func() {
		log.Printf("Fasy Media listening on http://%s (bind=%s)", addr, cfg.Host)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down Fasy Media...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = httpServer.Shutdown(shutdownCtx)
}
