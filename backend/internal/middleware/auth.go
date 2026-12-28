package middleware

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "net/http"
    "strings"

    "kki-auth-system/backend/internal/models"
    "kki-auth-system/backend/internal/repository"
)

type ctxKey string

const (
    UserContextKey      ctxKey = "user"
    TokenHashContextKey ctxKey = "token_hash"
)

func HashToken(raw string) string {
    sum := sha256.Sum256([]byte(raw))
    return hex.EncodeToString(sum[:])
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(data)
}

func CORS(allowedOrigin string, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        w.Header().Set("Access-Control-Allow-Credentials", "true")

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }
        next.ServeHTTP(w, r)
    })
}

func RequireAuth(repo *repository.AuthRepository, next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
            WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Token autentikasi tidak ditemukan"})
            return
        }

        rawToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
        if rawToken == "" {
            WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Token tidak valid"})
            return
        }

        tokenHash := HashToken(rawToken)
        _, user, err := repo.FindValidSessionByTokenHash(tokenHash)
        if err != nil {
            WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "Sesi tidak valid atau telah berakhir"})
            return
        }

        ctx := context.WithValue(r.Context(), UserContextKey, user)
        ctx = context.WithValue(ctx, TokenHashContextKey, tokenHash)
        next(w, r.WithContext(ctx))
    }
}

func RequireAdmin(repo *repository.AuthRepository, next http.HandlerFunc) http.HandlerFunc {
    return RequireAuth(repo, func(w http.ResponseWriter, r *http.Request) {
        user, ok := r.Context().Value(UserContextKey).(*models.User)
        if !ok || user.Role != "admin" {
            WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akses ditolak. Hanya admin yang diizinkan"})
            return
        }
        next(w, r)
    })
}
