package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
	"github.com/allanpk716/control-claude-code/gateway/internal/protocol"
	"github.com/allanpk716/control-claude-code/gateway/internal/session"
)

// Store manages persistent storage for session configs and user preferences.
type Store struct {
	db *sql.DB
}

// NewStore creates a new Store and initializes the database.
// It creates the database file and directories if they don't exist.
func NewStore(dbPath string) (*Store, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Open database connection
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	store := &Store{db: db}

	// Run migrations
	if err := store.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migration failed: %w", err)
	}

	return store, nil
}

// migrate runs database migrations.
func (s *Store) migrate() error {
	_, err := s.db.Exec(MigrationCreateTables)
	return err
}

// SaveSession saves or updates a session configuration.
func (s *Store) SaveSession(id string, cfg protocol.SessionConfig) error {
	allowedToolsJSON := "[]"
	if cfg.AllowedTools != nil && len(cfg.AllowedTools) > 0 {
		data, err := json.Marshal(cfg.AllowedTools)
		if err != nil {
			return fmt.Errorf("failed to marshal allowed_tools: %w", err)
		}
		allowedToolsJSON = string(data)
	}

	query := `
INSERT INTO sessions (id, working_directory, permission_mode, allowed_tools, system_prompt, max_turns, model, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT(id) DO UPDATE SET
  working_directory = excluded.working_directory,
  permission_mode = excluded.permission_mode,
  allowed_tools = excluded.allowed_tools,
  system_prompt = excluded.system_prompt,
  max_turns = excluded.max_turns,
  model = excluded.model,
  updated_at = CURRENT_TIMESTAMP
`
	_, err := s.db.Exec(query,
		id,
		cfg.WorkingDirectory,
		string(cfg.PermissionMode),
		allowedToolsJSON,
		cfg.SystemPrompt,
		cfg.MaxTurns,
		cfg.Model,
	)
	if err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}

	return nil
}

// UpdateSDKSessionID updates the SDK session ID for a session.
func (s *Store) UpdateSDKSessionID(id string, sdkSessionID string) error {
	query := `UPDATE sessions SET sdk_session_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := s.db.Exec(query, sdkSessionID, id)
	if err != nil {
		return fmt.Errorf("failed to update sdk_session_id: %w", err)
	}
	return nil
}

// GetSession loads a session configuration by ID.
func (s *Store) GetSession(id string) (*protocol.SessionConfig, error) {
	query := `
SELECT working_directory, permission_mode, allowed_tools, system_prompt, max_turns, model
FROM sessions WHERE id = ?
`
	var workingDir string
	var permissionMode string
	var allowedToolsJSON sql.NullString
	var systemPrompt sql.NullString
	var maxTurns sql.NullInt64
	var model sql.NullString

	err := s.db.QueryRow(query, id).Scan(
		&workingDir,
		&permissionMode,
		&allowedToolsJSON,
		&systemPrompt,
		&maxTurns,
		&model,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("session not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	cfg := &protocol.SessionConfig{
		WorkingDirectory: workingDir,
		PermissionMode:   protocol.PermissionMode(permissionMode),
	}

	if allowedToolsJSON.Valid {
		if err := json.Unmarshal([]byte(allowedToolsJSON.String), &cfg.AllowedTools); err != nil {
			return nil, fmt.Errorf("failed to unmarshal allowed_tools: %w", err)
		}
	}

	if systemPrompt.Valid {
		cfg.SystemPrompt = systemPrompt.String
	}

	if maxTurns.Valid {
		cfg.MaxTurns = int(maxTurns.Int64)
	}

	if model.Valid {
		cfg.Model = model.String
	}

	return cfg, nil
}

// StoredSession represents a session with metadata from the database.
// This is an alias for session.StoredSession to implement the interface.
type StoredSession = session.StoredSession

// ListSessions returns all stored sessions.
func (s *Store) ListSessions() ([]session.StoredSession, error) {
	query := `
SELECT id, working_directory, permission_mode, allowed_tools, system_prompt, max_turns, model, sdk_session_id, created_at, updated_at
FROM sessions
ORDER BY created_at DESC
`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []session.StoredSession
	for rows.Next() {
		var id string
		var workingDir string
		var permissionMode string
		var allowedToolsJSON sql.NullString
		var systemPrompt sql.NullString
		var maxTurns sql.NullInt64
		var model sql.NullString
		var sdkSessionID sql.NullString
		var createdAt time.Time
		var updatedAt time.Time

		err := rows.Scan(
			&id,
			&workingDir,
			&permissionMode,
			&allowedToolsJSON,
			&systemPrompt,
			&maxTurns,
			&model,
			&sdkSessionID,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan session row: %w", err)
		}

		cfg := protocol.SessionConfig{
			WorkingDirectory: workingDir,
			PermissionMode:   protocol.PermissionMode(permissionMode),
		}

		if allowedToolsJSON.Valid {
			if err := json.Unmarshal([]byte(allowedToolsJSON.String), &cfg.AllowedTools); err != nil {
				return nil, fmt.Errorf("failed to unmarshal allowed_tools: %w", err)
			}
		}

		if systemPrompt.Valid {
			cfg.SystemPrompt = systemPrompt.String
		}

		if maxTurns.Valid {
			cfg.MaxTurns = int(maxTurns.Int64)
		}

		if model.Valid {
			cfg.Model = model.String
		}

		sess := StoredSession{
			ID:          id,
			Config:      cfg,
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
		}

		if sdkSessionID.Valid {
			sess.SDKSessionID = sdkSessionID.String
		}

		sessions = append(sessions, sess)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating sessions: %w", err)
	}

	return sessions, nil
}

// DeleteSession removes a session from the database.
func (s *Store) DeleteSession(id string) error {
	query := `DELETE FROM sessions WHERE id = ?`
	result, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("session not found: %s", id)
	}

	return nil
}

// SavePreference saves a user preference.
func (s *Store) SavePreference(key, value string) error {
	query := `
INSERT INTO preferences (key, value, updated_at)
VALUES (?, ?, CURRENT_TIMESTAMP)
ON CONFLICT(key) DO UPDATE SET
  value = excluded.value,
  updated_at = CURRENT_TIMESTAMP
`
	_, err := s.db.Exec(query, key, value)
	if err != nil {
		return fmt.Errorf("failed to save preference: %w", err)
	}
	return nil
}

// GetPreference loads a user preference.
func (s *Store) GetPreference(key string) (string, error) {
	query := `SELECT value FROM preferences WHERE key = ?`
	var value string
	err := s.db.QueryRow(query, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("preference not found: %s", key)
	}
	if err != nil {
		return "", fmt.Errorf("failed to get preference: %w", err)
	}
	return value, nil
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}

// DB returns the underlying database connection.
// This is needed for JWT key storage which shares the same database.
func (s *Store) DB() *sql.DB {
	return s.db
}
