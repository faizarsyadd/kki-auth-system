package repository

import (
    "database/sql"
    "fmt"
    "time"

    "kki-auth-system/backend/internal/models"
)

type AuthRepository struct {
    db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
    return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateUser(email, username, passwordHash string) (*models.User, error) {
    u := &models.User{}
    err := r.db.QueryRow(
        `INSERT INTO users (email, username, password_hash, role)
         VALUES ($1, $2, $3, 'user')
         RETURNING id, email, username, role, created_at, updated_at`,
        email, username, passwordHash,
    ).Scan(&u.ID, &u.Email, &u.Username, &u.Role, &u.CreatedAt, &u.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return u, nil
}

func (r *AuthRepository) FindUserByIdentifier(identifier string) (*models.User, error) {
    u := &models.User{}
    err := r.db.QueryRow(
        `SELECT id, email, username, password_hash, role, created_at, updated_at
         FROM users
         WHERE email = $1 OR username = $1`,
        identifier,
    ).Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return u, nil
}

func (r *AuthRepository) FindUserByID(id string) (*models.User, error) {
    u := &models.User{}
    err := r.db.QueryRow(
        `SELECT id, email, username, role, created_at, updated_at
         FROM users WHERE id = $1`,
        id,
    ).Scan(&u.ID, &u.Email, &u.Username, &u.Role, &u.CreatedAt, &u.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return u, nil
}

// CreateSessionWithLimit menjaga agar 1 user maksimal punya 2 sesi aktif.
// Jika sudah ada >= 2 sesi aktif, sesi paling lama otomatis dihapus.
func (r *AuthRepository) CreateSessionWithLimit(userID, tokenHash, userAgent, ipAddress string, expiresAt time.Time, maxSessions int) error {
    tx, err := r.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    if _, err := tx.Exec(`DELETE FROM sessions WHERE user_id = $1 AND expires_at <= NOW()`, userID); err != nil {
        return err
    }

    rows, err := tx.Query(
        `SELECT id FROM sessions WHERE user_id = $1 AND expires_at > NOW() ORDER BY created_at ASC FOR UPDATE`,
        userID,
    )
    if err != nil {
        return err
    }

    var activeIDs []string
    for rows.Next() {
        var id string
        if err := rows.Scan(&id); err != nil {
            rows.Close()
            return err
        }
        activeIDs = append(activeIDs, id)
    }
    rows.Close()

    if len(activeIDs) >= maxSessions {
        toDelete := len(activeIDs) - (maxSessions - 1)
        for i := 0; i < toDelete; i++ {
            if _, err := tx.Exec(`DELETE FROM sessions WHERE id = $1`, activeIDs[i]); err != nil {
                return err
            }
        }
    }

    if _, err := tx.Exec(
        `INSERT INTO sessions (user_id, token_hash, user_agent, ip_address, expires_at)
         VALUES ($1, $2, $3, $4, $5)`,
        userID, tokenHash, userAgent, ipAddress, expiresAt,
    ); err != nil {
        return err
    }

    return tx.Commit()
}

func (r *AuthRepository) FindValidSessionByTokenHash(tokenHash string) (*models.Session, *models.User, error) {
    s := &models.Session{}
    u := &models.User{}
    err := r.db.QueryRow(
        `SELECT s.id, s.user_id, s.user_agent, s.ip_address, s.created_at, s.expires_at,
                u.id, u.email, u.username, u.role, u.created_at, u.updated_at
         FROM sessions s
         JOIN users u ON u.id = s.user_id
         WHERE s.token_hash = $1 AND s.expires_at > NOW()`,
        tokenHash,
    ).Scan(
        &s.ID, &s.UserID, &s.UserAgent, &s.IPAddress, &s.CreatedAt, &s.ExpiresAt,
        &u.ID, &u.Email, &u.Username, &u.Role, &u.CreatedAt, &u.UpdatedAt,
    )
    if err != nil {
        return nil, nil, err
    }
    return s, u, nil
}

func (r *AuthRepository) DeleteSessionByTokenHash(tokenHash string) error {
    _, err := r.db.Exec(`DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
    return err
}

func (r *AuthRepository) DeleteAllSessionsByUserID(userID string) (int64, error) {
    res, err := r.db.Exec(`DELETE FROM sessions WHERE user_id = $1`, userID)
    if err != nil {
        return 0, err
    }
    return res.RowsAffected()
}

func (r *AuthRepository) ListUsersWithSessionCount() ([]models.UserWithSessionCount, error) {
    rows, err := r.db.Query(
        `SELECT u.id, u.email, u.username, u.role, u.created_at,
                COUNT(s.id) FILTER (WHERE s.expires_at > NOW()) AS active_sessions
         FROM users u
         LEFT JOIN sessions s ON s.user_id = u.id
         GROUP BY u.id
         ORDER BY u.created_at DESC`,
    )
    if err != nil {
        return nil, fmt.Errorf("gagal mengambil daftar user: %w", err)
    }
    defer rows.Close()

    var users []models.UserWithSessionCount
    for rows.Next() {
        var u models.UserWithSessionCount
        if err := rows.Scan(&u.ID, &u.Email, &u.Username, &u.Role, &u.CreatedAt, &u.ActiveSessions); err != nil {
            return nil, err
        }
        users = append(users, u)
    }
    return users, nil
}
