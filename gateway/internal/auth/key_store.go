package auth

import (
	"database/sql"
	"time"
)

// KeyInfo stores metadata about a signing key.
type KeyInfo struct {
	ID        string    `json:"id"`
	Key       []byte    `json:"key"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"` // "active", "previous", "revoked"
}

// KeyStore defines the interface for key persistence.
type KeyStore interface {
	// SaveKey saves or updates a key in the store.
	SaveKey(info *KeyInfo) error
	// LoadKeys loads all non-revoked keys from the store.
	LoadKeys() (map[string]*KeyInfo, error)
	// SetCurrentKeyID sets the current active key ID.
	SetCurrentKeyID(kid string) error
	// GetCurrentKeyID gets the current active key ID.
	GetCurrentKeyID() (string, error)
}

// SQLiteKeyStore implements KeyStore using SQLite.
type SQLiteKeyStore struct {
	db *sql.DB
}

// NewSQLiteKeyStore creates a new SQLite key store.
func NewSQLiteKeyStore(db *sql.DB) *SQLiteKeyStore {
	return &SQLiteKeyStore{db: db}
}

// SaveKey saves or updates a key in the database.
func (s *SQLiteKeyStore) SaveKey(info *KeyInfo) error {
	_, err := s.db.Exec(`
		INSERT INTO jwt_keys (id, key, status, created_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			key = excluded.key,
			status = excluded.status
	`, info.ID, info.Key, info.Status, info.CreatedAt)
	return err
}

// LoadKeys loads all non-revoked keys from the database.
func (s *SQLiteKeyStore) LoadKeys() (map[string]*KeyInfo, error) {
	rows, err := s.db.Query(`
		SELECT id, key, status, created_at
		FROM jwt_keys
		WHERE status != 'revoked'
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keys := make(map[string]*KeyInfo)
	for rows.Next() {
		var info KeyInfo
		var createdAt sql.NullTime
		if err := rows.Scan(&info.ID, &info.Key, &info.Status, &createdAt); err != nil {
			return nil, err
		}
		if createdAt.Valid {
			info.CreatedAt = createdAt.Time
		}
		keys[info.ID] = &info
	}
	return keys, rows.Err()
}

// SetCurrentKeyID sets the current active key ID in the config table.
func (s *SQLiteKeyStore) SetCurrentKeyID(kid string) error {
	_, err := s.db.Exec(`
		INSERT INTO jwt_config (key, value) VALUES ('current_key_id', ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, kid)
	return err
}

// GetCurrentKeyID gets the current active key ID from the config table.
func (s *SQLiteKeyStore) GetCurrentKeyID() (string, error) {
	var kid string
	err := s.db.QueryRow(`SELECT value FROM jwt_config WHERE key = 'current_key_id'`).Scan(&kid)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return kid, err
}
