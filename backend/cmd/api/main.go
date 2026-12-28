package main

import (
    "log"
    "net/http"

    "kki-auth-system/backend/internal/config"
    "kki-auth-system/backend/internal/database"
    "kki-auth-system/backend/internal/handlers"
    "kki-auth-system/backend/internal/middleware"
    "kki-auth-system/backend/internal/repository"
)

func main() {
    cfg := config.Load()

    db, err := database.Connect(cfg)
    if err != nil {
        log.Fatalf("Database error: %v", err)
    }
    defer db.Close()

    if err := database.Migrate(db, "migrations/001_init.sql"); err != nil {
        log.Fatalf("Migration error: %v", err)
    }

    if err := database.SeedAdmin(db, cfg); err != nil {
        log.Fatalf("Seed error: %v", err)
    }

    authRepo := repository.NewAuthRepository(db)
    authHandler := handlers.NewAuthHandler(authRepo, cfg)

    mux := http.NewServeMux()
    mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
        middleware.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
    })
    mux.HandleFunc("POST /api/auth/register", authHandler.Register)
    mux.HandleFunc("POST /api/auth/login", authHandler.Login)
    mux.HandleFunc("POST /api/auth/logout", middleware.RequireAuth(authRepo, authHandler.Logout))
    mux.HandleFunc("GET /api/profile", middleware.RequireAuth(authRepo, authHandler.Profile))
    mux.HandleFunc("GET /api/admin/users", middleware.RequireAdmin(authRepo, authHandler.AdminListUsers))
    mux.HandleFunc("POST /api/admin/users/{id}/force-logout", middleware.RequireAdmin(authRepo, authHandler.AdminForceLogout))

    handler := middleware.CORS(cfg.CORSOrigin, mux)

    addr := ":" + cfg.AppPort
    log.Printf("Backend berjalan di http://localhost%s", addr)
    if err := http.ListenAndServe(addr, handler); err != nil {
        log.Fatalf("Server error: %v", err)
    }
}
