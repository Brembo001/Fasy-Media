package api

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Brembo001/Fasy-Media/internal/auth"
	"github.com/Brembo001/Fasy-Media/internal/models"
	"github.com/Brembo001/Fasy-Media/internal/streaming"
	"github.com/go-chi/chi/v5"
)

func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	var userCount int
	_ = s.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM users`).Scan(&userCount)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":           "ok",
		"version":          "0.1.0",
		"needs_setup":      userCount == 0,
		"bind_host":        s.Cfg.Host,
		"port":             s.Cfg.Port,
		"ffmpeg_available": streaming.IsFFmpegAvailable(s.Cfg.FFmpegBin),
	})
}

func (s *Server) HandleSetup(w http.ResponseWriter, r *http.Request) {
	var userCount int
	if err := s.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if userCount > 0 {
		writeError(w, http.StatusConflict, "setup already completed")
		return
	}

	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Username = strings.TrimSpace(strings.ToLower(req.Username))
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	if len(req.Username) < 3 || len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "username must be >= 3 chars and password >= 6 chars")
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = req.Username
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	res, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO users (username, display_name, password_hash, role)
		VALUES (?, ?, ?, 'admin')
	`, req.Username, req.DisplayName, hash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create admin user")
		return
	}
	uid, _ := res.LastInsertId()

	user := &models.User{
		ID:              uid,
		Username:        req.Username,
		DisplayName:     req.DisplayName,
		Role:            models.RoleAdmin,
		PreferencesJSON: "{}",
	}
	token, err := auth.GenerateToken(s.Cfg.JWTSecret, user, time.Duration(s.Cfg.SessionTTLHours)*time.Hour)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

func (s *Server) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Username = strings.TrimSpace(strings.ToLower(req.Username))

	var u models.User
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT id, username, display_name, password_hash, role, preferences_json, created_at, updated_at
		FROM users WHERE username = ?
	`, req.Username).Scan(&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &u.Role, &u.PreferencesJSON, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows || !auth.CheckPassword(u.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	token, err := auth.GenerateToken(s.Cfg.JWTSecret, &u, time.Duration(s.Cfg.SessionTTLHours)*time.Hour)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"user":  u,
	})
}

func (s *Server) HandleMe(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	var u models.User
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT id, username, display_name, role, preferences_json, created_at, updated_at
		FROM users WHERE id = ?
	`, claims.UserID).Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.PreferencesJSON, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) HandleUpdatePreferences(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	var req struct {
		DisplayName     string `json:"display_name"`
		PreferencesJSON string `json:"preferences_json"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.PreferencesJSON == "" {
		req.PreferencesJSON = "{}"
	}
	if strings.TrimSpace(req.DisplayName) != "" {
		_, err := s.DB.ExecContext(r.Context(), `
			UPDATE users SET display_name = ?, preferences_json = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?
		`, strings.TrimSpace(req.DisplayName), req.PreferencesJSON, claims.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to update profile")
			return
		}
	} else {
		_, err := s.DB.ExecContext(r.Context(), `
			UPDATE users SET preferences_json = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?
		`, req.PreferencesJSON, claims.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to update preferences")
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (s *Server) HandleListUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT id, username, display_name, role, preferences_json, created_at, updated_at
		FROM users ORDER BY id ASC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.PreferencesJSON, &u.CreatedAt, &u.UpdatedAt); err == nil {
			users = append(users, u)
		}
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username    string          `json:"username"`
		DisplayName string          `json:"display_name"`
		Password    string          `json:"password"`
		Role        models.UserRole `json:"role"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Username = strings.TrimSpace(strings.ToLower(req.Username))
	if len(req.Username) < 3 || len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "username >= 3 chars and password >= 6 chars required")
		return
	}
	if req.Role != models.RoleAdmin {
		req.Role = models.RoleUser
	}
	if strings.TrimSpace(req.DisplayName) == "" {
		req.DisplayName = req.Username
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "hash failed")
		return
	}
	res, err := s.DB.ExecContext(r.Context(), `
		INSERT INTO users (username, display_name, password_hash, role) VALUES (?, ?, ?, ?)
	`, req.Username, strings.TrimSpace(req.DisplayName), hash, req.Role)
	if err != nil {
		writeError(w, http.StatusConflict, "username already exists")
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"id":           id,
		"username":     req.Username,
		"display_name": req.DisplayName,
		"role":         req.Role,
	})
}

func (s *Server) HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	claims := GetClaims(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if id == claims.UserID {
		writeError(w, http.StatusBadRequest, "cannot delete your own account")
		return
	}
	_, err = s.DB.ExecContext(r.Context(), `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete user")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
