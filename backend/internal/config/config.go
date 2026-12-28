package config

import (
    "os"
    "strconv"
)

type Config struct {
    DBHost               string
    DBPort               string
    DBUser               string
    DBPassword           string
    DBName               string
    DBSSLMode            string
    AppPort              string
    CORSOrigin           string
    AdminEmail           string
    AdminUsername        string
    AdminPassword        string
    SessionDurationHours int
}

func Load() Config {
    hours, err := strconv.Atoi(getEnv("SESSION_DURATION_HOURS", "24"))
    if err != nil || hours <= 0 {
        hours = 24
    }

    return Config{
        DBHost:               getEnv("DB_HOST", "db"),
        DBPort:               getEnv("DB_PORT", "5432"),
        DBUser:               getEnv("DB_USER", "postgres"),
        DBPassword:           getEnv("DB_PASSWORD", "postgres"),
        DBName:               getEnv("DB_NAME", "kki_auth"),
        DBSSLMode:            getEnv("DB_SSLMODE", "disable"),
        AppPort:              getEnv("APP_PORT", "8080"),
        CORSOrigin:           getEnv("CORS_ORIGIN", "http://localhost:3000"),
        AdminEmail:           getEnv("ADMIN_EMAIL", "admin@kki.local"),
        AdminUsername:        getEnv("ADMIN_USERNAME", "admin"),
        AdminPassword:        getEnv("ADMIN_PASSWORD", "Admin123!"),
        SessionDurationHours: hours,
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}
