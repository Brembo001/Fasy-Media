package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(corsMiddleware)

	r.Route("/api", func(r chi.Router) {
		// Public endpoints
		r.Get("/health", s.HandleHealth)
		r.Post("/auth/setup", s.HandleSetup)
		r.Post("/auth/login", s.HandleLogin)

		// Protected endpoints
		r.Group(func(r chi.Router) {
			r.Use(s.AuthMiddleware)

			r.Get("/auth/me", s.HandleMe)
			r.Put("/auth/preferences", s.HandleUpdatePreferences)

			r.Get("/dashboard", s.HandleDashboard)
			r.Get("/stats/watch-time", s.HandleGetWatchTime)
			r.Post("/stats/watch-time", s.HandleAddWatchTime)
			r.Get("/notifications", s.HandleListNotifications)
			r.Post("/notifications/read-all", s.HandleReadAllNotifications)
			r.Get("/system/network", s.HandleGetNetwork)

			// Media library
			r.Get("/libraries", s.HandleListLibraries)
			r.Get("/media", s.HandleListMedia)
			r.Get("/media/shows", s.HandleListShows)
			r.Get("/media/{id}", s.HandleGetMedia)
			r.Post("/media/{id}/progress", s.HandleSaveProgress)
			r.Post("/media/{id}/favorite", s.HandleToggleFavorite)

			// Streaming & artwork
			r.Get("/stream/{id}/direct", s.HandleDirectStream)
			r.Get("/stream/{id}/hls/master.m3u8", s.HandleHLSManifest)
			r.Get("/stream/{id}/hls/{segment}", s.HandleHLSSegment)
			r.Get("/stream/{id}/subtitle/{index}", s.HandleSubtitle)
			r.Get("/artwork/{id}/{kind}", s.HandleArtwork)

			// YouTube monitoring (no API key required)
			r.Get("/youtube/categories", s.HandleListYouTubeCategories)
			r.Post("/youtube/categories", s.HandleCreateYouTubeCategory)
			r.Delete("/youtube/categories/{id}", s.HandleDeleteYouTubeCategory)
			r.Get("/youtube/channels", s.HandleListYouTubeChannels)
			r.Post("/youtube/channels", s.HandleAddYouTubeChannel)
			r.Patch("/youtube/channels/{id}", s.HandleUpdateYouTubeChannel)
			r.Delete("/youtube/channels/{id}", s.HandleDeleteYouTubeChannel)
			r.Post("/youtube/channels/{id}/refresh", s.HandleRefreshYouTubeChannel)
			r.Post("/youtube/refresh-all", s.HandleRefreshAllYouTube)
			r.Get("/youtube/feed", s.HandleYouTubeFeed)
			r.Post("/youtube/videos/{id}/state", s.HandleYouTubeVideoState)
			r.Post("/youtube/import", s.HandleImportYouTube)
			r.Get("/youtube/sponsorblock/{videoID}", s.HandleSponsorBlock)
			r.Get("/youtube/rules", s.HandleListYouTubeRules)
			r.Post("/youtube/rules", s.HandleCreateYouTubeRule)
			r.Delete("/youtube/rules/{id}", s.HandleDeleteYouTubeRule)
			r.Post("/youtube/channels/{id}/history", s.HandleLoadChannelHistory)

			// Subtitles search & download
			r.Get("/subtitles/search", s.HandleSearchSubtitles)
			r.Post("/media/{id}/subtitles/download", s.HandleDownloadSubtitle)

			// Transcoding & Updates view
			r.Get("/system/transcoding", s.HandleGetTranscodingSettings)
			r.Get("/system/updates", s.HandleCheckUpdates)

			// WebSocket
			r.Get("/ws", func(w http.ResponseWriter, r *http.Request) {
				claims := GetClaims(r.Context())
				s.Hub.ServeWS(w, r, claims.UserID)
			})
			r.Get("/ws/room/{code}", func(w http.ResponseWriter, r *http.Request) {
				claims := GetClaims(r.Context())
				code := chi.URLParam(r, "code")
				s.RoomHub.ServeRoomWS(w, r, code, claims.Username)
			})

			// Admin-only endpoints
			r.Group(func(r chi.Router) {
				r.Use(s.AdminOnly)
				r.Get("/users", s.HandleListUsers)
				r.Post("/users", s.HandleCreateUser)
				r.Delete("/users/{id}", s.HandleDeleteUser)
				r.Post("/libraries", s.HandleCreateLibrary)
				r.Delete("/libraries/{id}", s.HandleDeleteLibrary)
				r.Post("/libraries/{id}/scan", s.HandleScanLibrary)
				r.Post("/libraries/{id}/upload", s.HandleUploadMedia)
				r.Post("/media/{id}/enrich", s.HandleEnrichMedia)
				r.Get("/system/metadata-providers", s.HandleGetMetadataProviders)
				r.Post("/system/metadata-providers", s.HandleSaveMetadataProviders)
				r.Post("/system/transcoding", s.HandleSaveTranscodingSettings)
				r.Post("/system/update", s.HandleAutoUpdate)
				r.Post("/system/network", s.HandleSetNetwork)
			})
		})
	})

	// Serve built SPA static files if available
	if info, err := os.Stat(s.Cfg.WebDir); err == nil && info.IsDir() {
		webRoot := http.Dir(s.Cfg.WebDir)
		fs := http.FileServer(webRoot)
		r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			f, err := webRoot.Open(r.URL.Path)
			if err == nil {
				st, statErr := f.Stat()
				_ = f.Close()
				if statErr == nil && !st.IsDir() {
					fs.ServeHTTP(w, r)
					return
				}
			}
			http.ServeFile(w, r, filepath.Join(s.Cfg.WebDir, "index.html"))
		})
	}

	return r
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
