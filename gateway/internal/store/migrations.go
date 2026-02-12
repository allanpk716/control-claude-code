package store

const (
	// MigrationCreateTables creates the initial database schema.
	MigrationCreateTables = `
CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY,
  working_directory TEXT NOT NULL,
  permission_mode TEXT NOT NULL DEFAULT 'default',
  allowed_tools TEXT,
  system_prompt TEXT,
  max_turns INTEGER,
  model TEXT,
  sdk_session_id TEXT,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS preferences (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_sdk ON sessions(sdk_session_id);
CREATE INDEX IF NOT EXISTS idx_sessions_created ON sessions(created_at);

-- JWT key storage tables
CREATE TABLE IF NOT EXISTS jwt_keys (
  id TEXT PRIMARY KEY,
  key BLOB NOT NULL,
  status TEXT NOT NULL DEFAULT 'active',
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS jwt_config (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

INSERT OR IGNORE INTO jwt_config (key, value) VALUES ('current_key_id', '');
`
)
