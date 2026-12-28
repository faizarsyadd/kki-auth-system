package database

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    "time"

    "kki-auth-system/backend/internal/config"

    _ "github.com/lib/pq"
    "golang.org/x/crypto/bcrypt"
)

func Connect(cfg config.Config) (*sql.DB, error) {
    dsn := fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
    )

    var db *sql.DB
    var err error
    for i := 1; i <= 10; i++ {
        db, err = sql.Open("postgres", dsn)
        if err == nil {
            err = db.Ping()
            if err == nil {
                log.Println("Terhubung ke PostgreSQL")
                return db, nil
            }
        }
        log.Printf("Menunggu database siap (%d/10): %v", i, err)
        time.Sleep(2 * time.Second)
    }
    return nil, fmt.Errorf("gagal koneksi database: %w", err)
}

func Migrate(db *sql.DB, migrationPath string) error {
    content, err := os.ReadFile(migrationPath)
    if err != nil {
        return fmt.Errorf("gagal membaca file migrasi: %w", err)
    }
    if _, err := db.Exec(string(content)); err != nil {
        return fmt.Errorf("gagal menjalankan migrasi: %w", err)
    }
    log.Println("Migrasi database berhasil dijalankan")
    return nil
}

func SeedAdmin(db *sql.DB, cfg config.Config) error {
    var exists bool
    err := db.QueryRow(
        `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 OR username = $2)`,
        cfg.AdminEmail, cfg.AdminUsername,
    ).Scan(&exists)
    if err != nil {
        return fmt.Errorf("gagal cek admin: %w", err)
    }
    if exists {
        log.Println("Akun admin sudah tersedia, melewati proses seeding")
        return nil
    }

    hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
    if err != nil {
        return fmt.Errorf("gagal hash password admin: %w", err)
    }

    _, err = db.Exec(
        `INSERT INTO users (email, username, password_hash, role) VALUES ($1, $2, $3, 'admin')`,
        cfg.AdminEmail, cfg.AdminUsername, string(hash),
    )
    if err != nil {
        return fmt.Errorf("gagal membuat akun admin: %w", err)
    }

    log.Printf("Akun admin pertama berhasil dibuat: %s (%s)", cfg.AdminEmail, cfg.AdminUsername)
    return nil
}
