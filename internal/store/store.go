package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Store represents a persistent key-value store with session tracking
type Store struct {
	db *sql.DB
}

// Entry represents a stored key-value pair
type Entry struct {
	Key        string
	Value      string
	Namespace  string
	CreatedAt  time.Time
	ModifiedAt time.Time
	ExpiresAt  *time.Time
}

// Session represents a tracking session
type Session struct {
	ID        string
	StartedAt time.Time
	EndedAt   *time.Time
	Metadata  map[string]interface{}
}

// SessionFile represents a file tracked in a session
type SessionFile struct {
	SessionID string
	FilePath  string
	Operation string
	Timestamp time.Time
}

// New creates a new Store instance
func New(dbPath string) (*Store, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create store directory: %w", err)
	}

	// Open database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	store := &Store{db: db}

	// Initialize schema
	if err := store.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return store, nil
}

// initSchema creates the database tables
func (s *Store) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS store (
		key TEXT PRIMARY KEY,
		value TEXT,
		namespace TEXT,
		created_at DATETIME,
		modified_at DATETIME,
		expires_at DATETIME
	);

	CREATE INDEX IF NOT EXISTS idx_namespace ON store(namespace);
	CREATE INDEX IF NOT EXISTS idx_expires_at ON store(expires_at);

	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		started_at DATETIME,
		ended_at DATETIME,
		metadata TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_session_started ON sessions(started_at);

	CREATE TABLE IF NOT EXISTS session_files (
		session_id TEXT,
		file_path TEXT,
		operation TEXT,
		timestamp DATETIME,
		PRIMARY KEY (session_id, file_path, operation)
	);

	CREATE INDEX IF NOT EXISTS idx_session_files_session ON session_files(session_id);
	`

	_, err := s.db.Exec(schema)
	return err
}

// Close closes the database connection
func (s *Store) Close() error {
	return s.db.Close()
}

// Set stores a key-value pair
func (s *Store) Set(key, value string, ttl *time.Duration) error {
	// Parse namespace from key (e.g., "session.current_file" -> namespace: "session")
	namespace := ""
	if idx := strings.Index(key, "."); idx > 0 {
		namespace = key[:idx]
	}

	now := time.Now()
	var expiresAt *time.Time
	if ttl != nil {
		exp := now.Add(*ttl)
		expiresAt = &exp
	}

	// Check if key exists
	var exists bool
	err := s.db.QueryRow("SELECT 1 FROM store WHERE key = ?", key).Scan(&exists)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("failed to check key existence: %w", err)
	}

	if exists {
		// Update existing entry
		_, err = s.db.Exec(`
			UPDATE store
			SET value = ?, namespace = ?, modified_at = ?, expires_at = ?
			WHERE key = ?
		`, value, namespace, now, expiresAt, key)
	} else {
		// Insert new entry
		_, err = s.db.Exec(`
			INSERT INTO store (key, value, namespace, created_at, modified_at, expires_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, key, value, namespace, now, now, expiresAt)
	}

	if err != nil {
		return fmt.Errorf("failed to set key: %w", err)
	}

	return nil
}

// Get retrieves a value by key
func (s *Store) Get(key string) (*Entry, error) {
	// Clean up expired entries first
	s.cleanExpired()

	var entry Entry
	var expiresAt sql.NullTime

	err := s.db.QueryRow(`
		SELECT key, value, namespace, created_at, modified_at, expires_at
		FROM store
		WHERE key = ?
	`, key).Scan(&entry.Key, &entry.Value, &entry.Namespace, &entry.CreatedAt, &entry.ModifiedAt, &expiresAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("key not found: %s", key)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get key: %w", err)
	}

	if expiresAt.Valid {
		entry.ExpiresAt = &expiresAt.Time
	}

	return &entry, nil
}

// GetPattern retrieves all entries matching a pattern (supports * wildcard)
func (s *Store) GetPattern(pattern string) ([]Entry, error) {
	// Clean up expired entries first
	s.cleanExpired()

	// Convert * wildcard to SQL %
	sqlPattern := strings.ReplaceAll(pattern, "*", "%")

	rows, err := s.db.Query(`
		SELECT key, value, namespace, created_at, modified_at, expires_at
		FROM store
		WHERE key LIKE ?
		ORDER BY key
	`, sqlPattern)
	if err != nil {
		return nil, fmt.Errorf("failed to query pattern: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var entry Entry
		var expiresAt sql.NullTime

		if err := rows.Scan(&entry.Key, &entry.Value, &entry.Namespace, &entry.CreatedAt, &entry.ModifiedAt, &expiresAt); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if expiresAt.Valid {
			entry.ExpiresAt = &expiresAt.Time
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

// List lists all keys with an optional prefix
func (s *Store) List(prefix string) ([]Entry, error) {
	// Clean up expired entries first
	s.cleanExpired()

	query := `
		SELECT key, value, namespace, created_at, modified_at, expires_at
		FROM store
	`
	args := []interface{}{}

	if prefix != "" {
		query += " WHERE key LIKE ?"
		args = append(args, prefix+"%")
	}

	query += " ORDER BY key"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list keys: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var entry Entry
		var expiresAt sql.NullTime

		if err := rows.Scan(&entry.Key, &entry.Value, &entry.Namespace, &entry.CreatedAt, &entry.ModifiedAt, &expiresAt); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if expiresAt.Valid {
			entry.ExpiresAt = &expiresAt.Time
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

// Delete deletes a key
func (s *Store) Delete(key string) error {
	result, err := s.db.Exec("DELETE FROM store WHERE key = ?", key)
	if err != nil {
		return fmt.Errorf("failed to delete key: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("key not found: %s", key)
	}

	return nil
}

// DeletePattern deletes all keys matching a pattern
func (s *Store) DeletePattern(pattern string) (int64, error) {
	// Convert * wildcard to SQL %
	sqlPattern := strings.ReplaceAll(pattern, "*", "%")

	result, err := s.db.Exec("DELETE FROM store WHERE key LIKE ?", sqlPattern)
	if err != nil {
		return 0, fmt.Errorf("failed to delete pattern: %w", err)
	}

	return result.RowsAffected()
}

// cleanExpired removes expired entries
func (s *Store) cleanExpired() {
	s.db.Exec("DELETE FROM store WHERE expires_at IS NOT NULL AND expires_at < ?", time.Now())
}

// SessionStart creates a new session
func (s *Store) SessionStart(sessionID string, metadata map[string]interface{}) error {
	metadataJSON := "{}"
	if metadata != nil {
		b, err := json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
		metadataJSON = string(b)
	}

	_, err := s.db.Exec(`
		INSERT INTO sessions (id, started_at, metadata)
		VALUES (?, ?, ?)
	`, sessionID, time.Now(), metadataJSON)

	if err != nil {
		return fmt.Errorf("failed to start session: %w", err)
	}

	return nil
}

// SessionEnd ends a session
func (s *Store) SessionEnd(sessionID string) error {
	result, err := s.db.Exec(`
		UPDATE sessions
		SET ended_at = ?
		WHERE id = ? AND ended_at IS NULL
	`, time.Now(), sessionID)

	if err != nil {
		return fmt.Errorf("failed to end session: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("session not found or already ended: %s", sessionID)
	}

	return nil
}

// SessionGet retrieves a session
func (s *Store) SessionGet(sessionID string) (*Session, error) {
	var session Session
	var endedAt sql.NullTime
	var metadataJSON string

	err := s.db.QueryRow(`
		SELECT id, started_at, ended_at, metadata
		FROM sessions
		WHERE id = ?
	`, sessionID).Scan(&session.ID, &session.StartedAt, &endedAt, &metadataJSON)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	if endedAt.Valid {
		session.EndedAt = &endedAt.Time
	}

	if metadataJSON != "" {
		if err := json.Unmarshal([]byte(metadataJSON), &session.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return &session, nil
}

// SessionTrackFile tracks a file operation in a session
func (s *Store) SessionTrackFile(sessionID, filePath, operation string) error {
	// Verify session exists and is not ended
	var ended sql.NullTime
	err := s.db.QueryRow("SELECT ended_at FROM sessions WHERE id = ?", sessionID).Scan(&ended)
	if err == sql.ErrNoRows {
		return fmt.Errorf("session not found: %s", sessionID)
	}
	if err != nil {
		return fmt.Errorf("failed to check session: %w", err)
	}
	if ended.Valid {
		return fmt.Errorf("session already ended: %s", sessionID)
	}

	// Insert or replace file tracking entry
	_, err = s.db.Exec(`
		INSERT OR REPLACE INTO session_files (session_id, file_path, operation, timestamp)
		VALUES (?, ?, ?, ?)
	`, sessionID, filePath, operation, time.Now())

	if err != nil {
		return fmt.Errorf("failed to track file: %w", err)
	}

	return nil
}

// SessionListFiles lists all tracked files in a session
func (s *Store) SessionListFiles(sessionID string) ([]SessionFile, error) {
	rows, err := s.db.Query(`
		SELECT session_id, file_path, operation, timestamp
		FROM session_files
		WHERE session_id = ?
		ORDER BY timestamp
	`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list session files: %w", err)
	}
	defer rows.Close()

	var files []SessionFile
	for rows.Next() {
		var file SessionFile
		if err := rows.Scan(&file.SessionID, &file.FilePath, &file.Operation, &file.Timestamp); err != nil {
			return nil, fmt.Errorf("failed to scan file: %w", err)
		}
		files = append(files, file)
	}

	return files, nil
}

// SessionExport exports a session as JSON
func (s *Store) SessionExport(sessionID string) (string, error) {
	session, err := s.SessionGet(sessionID)
	if err != nil {
		return "", err
	}

	files, err := s.SessionListFiles(sessionID)
	if err != nil {
		return "", err
	}

	export := map[string]interface{}{
		"session": session,
		"files":   files,
	}

	b, err := json.MarshalIndent(export, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal export: %w", err)
	}

	return string(b), nil
}

// GetCurrentSession gets the most recent active session
func (s *Store) GetCurrentSession() (*Session, error) {
	var session Session
	var endedAt sql.NullTime
	var metadataJSON string

	err := s.db.QueryRow(`
		SELECT id, started_at, ended_at, metadata
		FROM sessions
		WHERE ended_at IS NULL
		ORDER BY started_at DESC
		LIMIT 1
	`).Scan(&session.ID, &session.StartedAt, &endedAt, &metadataJSON)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no active session found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get current session: %w", err)
	}

	if endedAt.Valid {
		session.EndedAt = &endedAt.Time
	}

	if metadataJSON != "" {
		if err := json.Unmarshal([]byte(metadataJSON), &session.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return &session, nil
}

// GetDefaultStorePath returns the default path for the store database
func GetDefaultStorePath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	return filepath.Join(homeDir, ".local", "share", "desire-paths", "store.db")
}
