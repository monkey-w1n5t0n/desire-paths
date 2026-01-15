package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	store, err := New(dbPath)
	if err != nil {
		t.Fatalf("Failed to create test store: %v", err)
	}

	return store, tmpDir
}

func TestNew(t *testing.T) {
	t.Run("creates new store with directory creation", func(t *testing.T) {
		tmpDir := t.TempDir()
		dbPath := filepath.Join(tmpDir, "subdir", "test.db")

		store, err := New(dbPath)
		if err != nil {
			t.Fatalf("Failed to create store: %v", err)
		}
		defer store.Close()

		// Verify database file exists
		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			t.Errorf("Database file was not created")
		}
	})

	t.Run("initializes schema correctly", func(t *testing.T) {
		store, _ := setupTestStore(t)
		defer store.Close()

		// Try to insert a record to verify schema exists
		err := store.Set("test.key", "value", nil)
		if err != nil {
			t.Errorf("Schema not initialized correctly: %v", err)
		}
	})
}

func TestSetGet(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"simple key-value", "mykey", "myvalue"},
		{"namespaced key", "session.current", "file.go"},
		{"nested namespace", "config.server.port", "8080"},
		{"special characters", "test_key-123", "value@#$"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, _ := setupTestStore(t)
			defer store.Close()

			// Set value
			err := store.Set(tt.key, tt.value, nil)
			if err != nil {
				t.Fatalf("Set failed: %v", err)
			}

			// Get value
			entry, err := store.Get(tt.key)
			if err != nil {
				t.Fatalf("Get failed: %v", err)
			}

			if entry.Key != tt.key {
				t.Errorf("Expected key %s, got %s", tt.key, entry.Key)
			}
			if entry.Value != tt.value {
				t.Errorf("Expected value %s, got %s", tt.value, entry.Value)
			}
		})
	}
}

func TestSetWithTTL(t *testing.T) {
	t.Run("stores expiration time", func(t *testing.T) {
		store, _ := setupTestStore(t)
		defer store.Close()

		ttl := 5 * time.Second
		err := store.Set("expiring.key", "value", &ttl)
		if err != nil {
			t.Fatalf("Set with TTL failed: %v", err)
		}

		entry, err := store.Get("expiring.key")
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}

		if entry.ExpiresAt == nil {
			t.Error("ExpiresAt should not be nil")
		}

		expectedExpiry := time.Now().Add(ttl)
		if entry.ExpiresAt.Before(expectedExpiry.Add(-1*time.Second)) ||
			entry.ExpiresAt.After(expectedExpiry.Add(1*time.Second)) {
			t.Errorf("ExpiresAt %v not within expected range of %v", entry.ExpiresAt, expectedExpiry)
		}
	})

	t.Run("expired entries are not retrieved", func(t *testing.T) {
		store, _ := setupTestStore(t)
		defer store.Close()

		ttl := 1 * time.Millisecond
		err := store.Set("short.ttl", "value", &ttl)
		if err != nil {
			t.Fatalf("Set failed: %v", err)
		}

		// Wait for expiration
		time.Sleep(10 * time.Millisecond)

		_, err = store.Get("short.ttl")
		if err == nil {
			t.Error("Expected error when getting expired key")
		}
	})
}

func TestUpdate(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	// Set initial value
	err := store.Set("update.key", "initial", nil)
	if err != nil {
		t.Fatalf("Initial set failed: %v", err)
	}

	entry, _ := store.Get("update.key")
	createdAt := entry.CreatedAt

	// Small delay to ensure modified time is different
	time.Sleep(10 * time.Millisecond)

	// Update value
	err = store.Set("update.key", "updated", nil)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	entry, err = store.Get("update.key")
	if err != nil {
		t.Fatalf("Get after update failed: %v", err)
	}

	if entry.Value != "updated" {
		t.Errorf("Expected value 'updated', got %s", entry.Value)
	}

	if !entry.CreatedAt.Equal(createdAt) {
		t.Error("CreatedAt should not change on update")
	}

	if !entry.ModifiedAt.After(createdAt) {
		t.Error("ModifiedAt should be after CreatedAt on update")
	}
}

func TestGetNonExistent(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	_, err := store.Get("nonexistent.key")
	if err == nil {
		t.Error("Expected error when getting non-existent key")
	}
}

func TestGetPattern(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	// Set up test data
	testData := map[string]string{
		"user.name":     "Alice",
		"user.email":    "alice@example.com",
		"user.age":      "30",
		"session.id":    "123",
		"session.token": "abc",
		"config.debug":  "true",
	}

	for k, v := range testData {
		store.Set(k, v, nil)
	}

	tests := []struct {
		name     string
		pattern  string
		expected int
	}{
		{"match all user keys", "user.*", 3},
		{"match all session keys", "session.*", 2},
		{"match all keys", "*", 6},
		{"match specific key", "config.debug", 1},
		{"no matches", "nonexistent.*", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entries, err := store.GetPattern(tt.pattern)
			if err != nil {
				t.Fatalf("GetPattern failed: %v", err)
			}

			if len(entries) != tt.expected {
				t.Errorf("Expected %d entries, got %d", tt.expected, len(entries))
			}
		})
	}
}

func TestList(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	// Set up test data
	store.Set("alpha", "1", nil)
	store.Set("beta", "2", nil)
	store.Set("gamma", "3", nil)

	t.Run("list all keys", func(t *testing.T) {
		entries, err := store.List("")
		if err != nil {
			t.Fatalf("List failed: %v", err)
		}

		if len(entries) != 3 {
			t.Errorf("Expected 3 entries, got %d", len(entries))
		}

		// Verify sorted order
		if len(entries) == 3 {
			if entries[0].Key != "alpha" || entries[1].Key != "beta" || entries[2].Key != "gamma" {
				t.Error("Entries not in sorted order")
			}
		}
	})

	t.Run("list with prefix", func(t *testing.T) {
		entries, err := store.List("b")
		if err != nil {
			t.Fatalf("List with prefix failed: %v", err)
		}

		if len(entries) != 1 {
			t.Errorf("Expected 1 entry, got %d", len(entries))
		}

		if len(entries) > 0 && entries[0].Key != "beta" {
			t.Errorf("Expected key 'beta', got %s", entries[0].Key)
		}
	})
}

func TestDelete(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	store.Set("delete.test", "value", nil)

	t.Run("delete existing key", func(t *testing.T) {
		err := store.Delete("delete.test")
		if err != nil {
			t.Fatalf("Delete failed: %v", err)
		}

		_, err = store.Get("delete.test")
		if err == nil {
			t.Error("Key should not exist after deletion")
		}
	})

	t.Run("delete non-existent key", func(t *testing.T) {
		err := store.Delete("nonexistent")
		if err == nil {
			t.Error("Expected error when deleting non-existent key")
		}
	})
}

func TestDeletePattern(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	// Set up test data
	store.Set("temp.1", "value", nil)
	store.Set("temp.2", "value", nil)
	store.Set("temp.3", "value", nil)
	store.Set("keep.this", "value", nil)

	count, err := store.DeletePattern("temp.*")
	if err != nil {
		t.Fatalf("DeletePattern failed: %v", err)
	}

	if count != 3 {
		t.Errorf("Expected 3 deletions, got %d", count)
	}

	// Verify temp keys are gone
	entries, _ := store.GetPattern("temp.*")
	if len(entries) != 0 {
		t.Error("temp.* keys should be deleted")
	}

	// Verify keep key still exists
	_, err = store.Get("keep.this")
	if err != nil {
		t.Error("keep.this should still exist")
	}
}

func TestNamespace(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	tests := []struct {
		key       string
		namespace string
	}{
		{"simple", ""},
		{"session.id", "session"},
		{"config.server.port", "config"},
		{"a.b.c.d", "a"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			store.Set(tt.key, "value", nil)
			entry, _ := store.Get(tt.key)

			if entry.Namespace != tt.namespace {
				t.Errorf("Expected namespace %s, got %s", tt.namespace, entry.Namespace)
			}
		})
	}
}

func TestSessionStart(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	t.Run("start session without metadata", func(t *testing.T) {
		err := store.SessionStart("session-1", nil)
		if err != nil {
			t.Fatalf("SessionStart failed: %v", err)
		}

		session, err := store.SessionGet("session-1")
		if err != nil {
			t.Fatalf("SessionGet failed: %v", err)
		}

		if session.ID != "session-1" {
			t.Errorf("Expected session ID 'session-1', got %s", session.ID)
		}

		if session.EndedAt != nil {
			t.Error("Session should not be ended")
		}
	})

	t.Run("start session with metadata", func(t *testing.T) {
		metadata := map[string]interface{}{
			"user": "alice",
			"type": "analysis",
		}

		err := store.SessionStart("session-2", metadata)
		if err != nil {
			t.Fatalf("SessionStart failed: %v", err)
		}

		session, err := store.SessionGet("session-2")
		if err != nil {
			t.Fatalf("SessionGet failed: %v", err)
		}

		if session.Metadata["user"] != "alice" {
			t.Errorf("Expected metadata user 'alice', got %v", session.Metadata["user"])
		}

		if session.Metadata["type"] != "analysis" {
			t.Errorf("Expected metadata type 'analysis', got %v", session.Metadata["type"])
		}
	})
}

func TestSessionEnd(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	store.SessionStart("session-1", nil)

	t.Run("end active session", func(t *testing.T) {
		err := store.SessionEnd("session-1")
		if err != nil {
			t.Fatalf("SessionEnd failed: %v", err)
		}

		session, _ := store.SessionGet("session-1")
		if session.EndedAt == nil {
			t.Error("Session should be ended")
		}
	})

	t.Run("cannot end already ended session", func(t *testing.T) {
		err := store.SessionEnd("session-1")
		if err == nil {
			t.Error("Expected error when ending already ended session")
		}
	})

	t.Run("cannot end non-existent session", func(t *testing.T) {
		err := store.SessionEnd("nonexistent")
		if err == nil {
			t.Error("Expected error when ending non-existent session")
		}
	})
}

func TestSessionTrackFile(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	store.SessionStart("session-1", nil)

	t.Run("track file operations", func(t *testing.T) {
		err := store.SessionTrackFile("session-1", "/path/to/file.go", "read")
		if err != nil {
			t.Fatalf("SessionTrackFile failed: %v", err)
		}

		err = store.SessionTrackFile("session-1", "/path/to/file.go", "write")
		if err != nil {
			t.Fatalf("SessionTrackFile failed: %v", err)
		}

		files, err := store.SessionListFiles("session-1")
		if err != nil {
			t.Fatalf("SessionListFiles failed: %v", err)
		}

		if len(files) != 2 {
			t.Errorf("Expected 2 file operations, got %d", len(files))
		}
	})

	t.Run("cannot track file in non-existent session", func(t *testing.T) {
		err := store.SessionTrackFile("nonexistent", "/path/to/file.go", "read")
		if err == nil {
			t.Error("Expected error when tracking file in non-existent session")
		}
	})

	t.Run("cannot track file in ended session", func(t *testing.T) {
		store.SessionStart("session-2", nil)
		store.SessionEnd("session-2")

		err := store.SessionTrackFile("session-2", "/path/to/file.go", "read")
		if err == nil {
			t.Error("Expected error when tracking file in ended session")
		}
	})
}

func TestSessionListFiles(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	store.SessionStart("session-1", nil)
	store.SessionTrackFile("session-1", "/file1.go", "read")
	store.SessionTrackFile("session-1", "/file2.go", "write")
	store.SessionTrackFile("session-1", "/file3.go", "read")

	files, err := store.SessionListFiles("session-1")
	if err != nil {
		t.Fatalf("SessionListFiles failed: %v", err)
	}

	if len(files) != 3 {
		t.Errorf("Expected 3 files, got %d", len(files))
	}

	// Verify files are in timestamp order
	for i := 1; i < len(files); i++ {
		if files[i].Timestamp.Before(files[i-1].Timestamp) {
			t.Error("Files not in timestamp order")
		}
	}
}

func TestSessionExport(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	metadata := map[string]interface{}{"test": "data"}
	store.SessionStart("session-1", metadata)
	store.SessionTrackFile("session-1", "/file.go", "read")

	export, err := store.SessionExport("session-1")
	if err != nil {
		t.Fatalf("SessionExport failed: %v", err)
	}

	if export == "" {
		t.Error("Export should not be empty")
	}

	// Verify it's valid JSON
	if export[0] != '{' {
		t.Error("Export should be JSON")
	}
}

func TestGetCurrentSession(t *testing.T) {
	store, _ := setupTestStore(t)
	defer store.Close()

	t.Run("no active sessions", func(t *testing.T) {
		_, err := store.GetCurrentSession()
		if err == nil {
			t.Error("Expected error when no active sessions")
		}
	})

	t.Run("returns most recent active session", func(t *testing.T) {
		store.SessionStart("session-1", nil)
		time.Sleep(10 * time.Millisecond)
		store.SessionStart("session-2", nil)

		session, err := store.GetCurrentSession()
		if err != nil {
			t.Fatalf("GetCurrentSession failed: %v", err)
		}

		if session.ID != "session-2" {
			t.Errorf("Expected current session 'session-2', got %s", session.ID)
		}
	})

	t.Run("ignores ended sessions", func(t *testing.T) {
		store.SessionEnd("session-2")

		session, err := store.GetCurrentSession()
		if err != nil {
			t.Fatalf("GetCurrentSession failed: %v", err)
		}

		if session.ID != "session-1" {
			t.Errorf("Expected current session 'session-1', got %s", session.ID)
		}
	})
}

func TestGetDefaultStorePath(t *testing.T) {
	path := GetDefaultStorePath()

	if path == "" {
		t.Error("Default store path should not be empty")
	}

	if !filepath.IsAbs(path) && path != filepath.Join(".", ".local", "share", "desire-paths", "store.db") {
		t.Error("Default store path should be absolute or relative to current directory")
	}
}

func TestClose(t *testing.T) {
	store, _ := setupTestStore(t)

	err := store.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Verify operations fail after close
	err = store.Set("key", "value", nil)
	if err == nil {
		t.Error("Expected error when using closed store")
	}
}
