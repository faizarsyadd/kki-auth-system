package handlers

import (
    "crypto/rand"
    "encoding/hex"
    "encoding/json"
    "net/http"
    "strings"
    "time"

    "kki-auth-system/backend/internal/config"
    "kki-auth-system/backend/internal/middleware"
    "kki-auth-system/backend/internal/models"
    "kki-auth-system/backend/internal/repository"

    "golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
    repo *repository.AuthRepository
    cfg  config.Config
}

func NewAuthHandler(repo *repository.AuthRepository, cfg config.Config) *AuthHandler {
    return &AuthHandler{repo: repo, cfg: cfg}
}

type registerRequest struct {
    Email    string `json:"email"`
    Username string `json:"username"`
    Password string `json:"password"`
}

type loginRequest struct {
    Identifier string `json:"identifier"`
    Password   string `json:"password"`
}

func generateSecureToken() (string, error) {
    b := make([]byte, 32)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    var req registerRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        middleware.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
        return
    }

    req.Email = strings.TrimSpace(strings.ToLower(req.Email))
    req.Username = strings.TrimSpace(req.Username)

    if req.Email == "" || req.Username == "" || len(req.Password) < 6 {
        middleware.WriteJSON(w, http.StatusBadRequest, map[string]string{
            "error": "Email, username, dan password (minimal 6 karakter) wajib diisi",
        })
        return
    }

    hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        middleware.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memproses password"})
        return
    }

    user, err := h.repo.CreateUser(req.Email, req.Username, string(hash))
    if err != nil {
        if strings.Contains(err.Error(), "duplicate key") {
            middleware.WriteJSON(w, http.StatusConflict, map[string]string{"error": "Email atau username sudah terdaftar"})
            return
        }
        middleware.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mendaftarkan pengguna"})
        return
    }

    middleware.WriteJSON(w, http.StatusCreated, map[string]any{
        "message": "Pendaftaran berhasil",
        "user":    user,
    })
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    var req loginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        middleware.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Format request tidak valid"})
        return
    }

    req.Identifier = strings.TrimSpace(req.Identifier)
    if req.Identifier == "" || req.Password == "" {
        middleware.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Email/username dan password wajib diisi"})
        return
    }

    user, err := h.repo.FindUserByIdentifier(req.Identifier)
    if err != nil {
        middleware.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Kredensial tidak valid"})
        return
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
        middleware.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Kredensial tidak valid"})
        return
    }

    rawToken, err := generateSecureToken()
    if err != nil {
        middleware.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membuat sesi"})
        return
    }

    tokenHash := middleware.HashToken(rawToken)
    expiresAt := time.Now().Add(time.Duration(h.cfg.SessionDurationHours) * time.Hour)

    if err := h.repo.CreateSessionWithLimit(
        user.ID, tokenHash, r.UserAgent(), r.RemoteAddr, expiresAt, 2,
    ); err != nil {
        middleware.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan sesi"})
        return
    }

    middleware.WriteJSON(w, http.StatusOK, map[string]any{
        "message":    "Login berhasil",
        "token":      rawToken,
        "expires_at": expiresAt,
        "user":       user,
    })
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
    tokenHash, _ := r.Context().Value(middleware.TokenHashContextKey).(string)
    if tokenHash != "" {
        _ = h.repo.DeleteSessionByTokenHash(tokenHash)
    }
    middleware.WriteJSON(w, http.StatusOK, map[string]string{"message": "Logout berhasil"})
}

func (h *AuthHandler) Profile(w http.ResponseWriter, r *http.Request) {
    user, _ := r.Context().Value(middleware.UserContextKey).(*models.User)
    middleware.WriteJSON(w, http.StatusOK, map[string]any{"user": user})
}

func (h *AuthHandler) AdminListUsers(w http.ResponseWriter, r *http.Request) {
    users, err := h.repo.ListUsersWithSessionCount()
    if err != nil {
        middleware.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil daftar pengguna"})
        return
    }
    middleware.WriteJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (h *AuthHandler) AdminForceLogout(w http.ResponseWriter, r *http.Request) {
    targetUserID := r.PathValue("id")
    if targetUserID == "" {
        middleware.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "ID pengguna tidak valid"})
        return
    }

    if _, err := h.repo.FindUserByID(targetUserID); err != nil {
        middleware.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Pengguna tidak ditemukan"})
        return
    }

    deleted, err := h.repo.DeleteAllSessionsByUserID(targetUserID)
    if err != nil {
        middleware.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memaksa logout pengguna"})
        return
    }

    middleware.WriteJSON(w, http.StatusOK, map[string]any{
        "message":          "Seluruh sesi pengguna berhasil diakhiri",
        "sessions_revoked": deleted,
    })
}
