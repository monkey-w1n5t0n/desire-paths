package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/store"
)

var (
	storePath string
	ttlStr    string
	rawOutput bool
)

// storeCmd represents the store command
var storeCmd = &cobra.Command{
	Use:   "store",
	Short: "Persistent key-value store for AI agent memory",
	Long: `Store provides persistent memory across sessions for AI agents.

Store data using namespaced keys (e.g., session.current_file) and retrieve
them later. Supports TTL for expiring values, wildcards for batch operations,
and session tracking for file operations.`,
}

// storeSetCmd sets a key-value pair
var storeSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Store a key-value pair",
	Long: `Set a key-value pair in the store.

Examples:
  desire-paths store set session.current_file main.go
  desire-paths store set config.theme '{"mode":"dark","color":"blue"}'
  desire-paths store set temp.token xyz123 --ttl 1h`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]

		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		var ttl *time.Duration
		if ttlStr != "" {
			d, err := time.ParseDuration(ttlStr)
			if err != nil {
				return fmt.Errorf("invalid TTL format: %w", err)
			}
			ttl = &d
		}

		if err := s.Set(key, value, ttl); err != nil {
			return err
		}

		fmt.Printf("Stored: %s\n", key)
		return nil
	},
}

// storeGetCmd retrieves a value
var storeGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Retrieve a value by key",
	Long: `Get a value from the store by key.

Supports wildcards for pattern matching:
  desire-paths store get session.*
  desire-paths store get config.theme`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]

		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		// Check if key contains wildcard
		if strings.Contains(key, "*") {
			entries, err := s.GetPattern(key)
			if err != nil {
				return err
			}

			if len(entries) == 0 {
				fmt.Println("No matching keys found")
				return nil
			}

			if rawOutput {
				for _, entry := range entries {
					fmt.Println(entry.Value)
				}
			} else {
				for _, entry := range entries {
					fmt.Printf("%s: %s\n", entry.Key, entry.Value)
				}
			}
		} else {
			entry, err := s.Get(key)
			if err != nil {
				return err
			}

			if rawOutput {
				fmt.Println(entry.Value)
			} else {
				fmt.Printf("Key: %s\n", entry.Key)
				fmt.Printf("Value: %s\n", entry.Value)
				fmt.Printf("Created: %s\n", entry.CreatedAt.Format(time.RFC3339))
				fmt.Printf("Modified: %s\n", entry.ModifiedAt.Format(time.RFC3339))
				if entry.ExpiresAt != nil {
					fmt.Printf("Expires: %s\n", entry.ExpiresAt.Format(time.RFC3339))
				}
			}
		}

		return nil
	},
}

// storeListCmd lists all keys
var storeListCmd = &cobra.Command{
	Use:   "list [prefix]",
	Short: "List all keys with optional prefix filter",
	Long: `List all stored keys.

Optionally filter by prefix:
  desire-paths store list
  desire-paths store list session`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		prefix := ""
		if len(args) > 0 {
			prefix = args[0]
		}

		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		entries, err := s.List(prefix)
		if err != nil {
			return err
		}

		if len(entries) == 0 {
			fmt.Println("No keys found")
			return nil
		}

		fmt.Printf("%-40s %-20s %-20s\n", "KEY", "CREATED", "MODIFIED")
		fmt.Println(strings.Repeat("-", 82))
		for _, entry := range entries {
			created := entry.CreatedAt.Format("2006-01-02 15:04:05")
			modified := entry.ModifiedAt.Format("2006-01-02 15:04:05")
			fmt.Printf("%-40s %-20s %-20s", entry.Key, created, modified)
			if entry.ExpiresAt != nil {
				fmt.Printf(" (expires: %s)", entry.ExpiresAt.Format("2006-01-02 15:04:05"))
			}
			fmt.Println()
		}

		return nil
	},
}

// storeDeleteCmd deletes a key
var storeDeleteCmd = &cobra.Command{
	Use:   "delete <key>",
	Short: "Delete a key from the store",
	Long: `Delete a key from the store.

Supports wildcards for batch deletion:
  desire-paths store delete session.temp.*
  desire-paths store delete old_key`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]

		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		// Check if key contains wildcard
		if strings.Contains(key, "*") {
			count, err := s.DeletePattern(key)
			if err != nil {
				return err
			}
			fmt.Printf("Deleted %d key(s)\n", count)
		} else {
			if err := s.Delete(key); err != nil {
				return err
			}
			fmt.Printf("Deleted: %s\n", key)
		}

		return nil
	},
}

// storeSessionCmd is the parent command for session operations
var storeSessionCmd = &cobra.Command{
	Use:   "session",
	Short: "Manage tracking sessions",
	Long:  `Create and manage tracking sessions for monitoring file operations.`,
}

// storeSessionStartCmd starts a new session
var storeSessionStartCmd = &cobra.Command{
	Use:   "start [session-id]",
	Short: "Start a new tracking session",
	Long: `Start a new tracking session with an optional custom ID.

If no ID is provided, a UUID will be generated.

Examples:
  desire-paths store session start
  desire-paths store session start my-feature-session`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		sessionID := uuid.New().String()
		if len(args) > 0 {
			sessionID = args[0]
		}

		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		metadata := map[string]interface{}{
			"created_by": "desire-paths",
		}

		if err := s.SessionStart(sessionID, metadata); err != nil {
			return err
		}

		fmt.Printf("Session started: %s\n", sessionID)
		return nil
	},
}

// storeSessionEndCmd ends the current session
var storeSessionEndCmd = &cobra.Command{
	Use:   "end [session-id]",
	Short: "End a tracking session",
	Long: `End a tracking session.

If no session ID is provided, ends the current active session.

Examples:
  desire-paths store session end
  desire-paths store session end my-feature-session`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		var sessionID string
		if len(args) > 0 {
			sessionID = args[0]
		} else {
			// Get current session
			session, err := s.GetCurrentSession()
			if err != nil {
				return err
			}
			sessionID = session.ID
		}

		if err := s.SessionEnd(sessionID); err != nil {
			return err
		}

		fmt.Printf("Session ended: %s\n", sessionID)
		return nil
	},
}

// storeSessionTrackCmd tracks a file operation
var storeSessionTrackCmd = &cobra.Command{
	Use:   "track <file> [operation]",
	Short: "Track a file operation in the current session",
	Long: `Track a file operation (read or modified) in the current session.

The operation defaults to "read" if not specified.

Examples:
  desire-paths store session track main.go
  desire-paths store session track config.yaml modified`,
	Args: cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]
		operation := "read"
		if len(args) > 1 {
			operation = args[1]
			if operation != "read" && operation != "modified" {
				return fmt.Errorf("operation must be 'read' or 'modified'")
			}
		}

		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		// Get current session
		session, err := s.GetCurrentSession()
		if err != nil {
			return fmt.Errorf("no active session found. Start a session first with 'desire-paths store session start'")
		}

		if err := s.SessionTrackFile(session.ID, filePath, operation); err != nil {
			return err
		}

		fmt.Printf("Tracked %s: %s (session: %s)\n", operation, filePath, session.ID)
		return nil
	},
}

// storeSessionFilesCmd lists tracked files
var storeSessionFilesCmd = &cobra.Command{
	Use:   "files [session-id]",
	Short: "List files tracked in a session",
	Long: `List all files tracked in a session.

If no session ID is provided, lists files from the current active session.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		var sessionID string
		if len(args) > 0 {
			sessionID = args[0]
		} else {
			// Get current session
			session, err := s.GetCurrentSession()
			if err != nil {
				return err
			}
			sessionID = session.ID
		}

		files, err := s.SessionListFiles(sessionID)
		if err != nil {
			return err
		}

		if len(files) == 0 {
			fmt.Println("No files tracked in this session")
			return nil
		}

		fmt.Printf("Files tracked in session %s:\n\n", sessionID)
		fmt.Printf("%-60s %-10s %-20s\n", "FILE", "OPERATION", "TIMESTAMP")
		fmt.Println(strings.Repeat("-", 92))
		for _, file := range files {
			timestamp := file.Timestamp.Format("2006-01-02 15:04:05")
			fmt.Printf("%-60s %-10s %-20s\n", file.FilePath, file.Operation, timestamp)
		}

		return nil
	},
}

// storeSessionExportCmd exports a session
var storeSessionExportCmd = &cobra.Command{
	Use:   "export [session-id]",
	Short: "Export session state as JSON",
	Long: `Export a session's state including metadata and tracked files as JSON.

If no session ID is provided, exports the current active session.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New(getStorePath())
		if err != nil {
			return err
		}
		defer s.Close()

		var sessionID string
		if len(args) > 0 {
			sessionID = args[0]
		} else {
			// Get current session
			session, err := s.GetCurrentSession()
			if err != nil {
				return err
			}
			sessionID = session.ID
		}

		export, err := s.SessionExport(sessionID)
		if err != nil {
			return err
		}

		// Pretty print if not raw output
		if !rawOutput {
			var data interface{}
			if err := json.Unmarshal([]byte(export), &data); err != nil {
				return err
			}
			b, err := json.MarshalIndent(data, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(b))
		} else {
			fmt.Println(export)
		}

		return nil
	},
}

func init() {
	// Add store command to root
	rootCmd.AddCommand(storeCmd)

	// Store flags
	storeCmd.PersistentFlags().StringVar(&storePath, "store-path", "", fmt.Sprintf("path to store database (default: %s)", store.GetDefaultStorePath()))

	// Set subcommand
	storeSetCmd.Flags().StringVar(&ttlStr, "ttl", "", "time to live (e.g., 1h, 30m, 24h)")
	storeCmd.AddCommand(storeSetCmd)

	// Get subcommand
	storeGetCmd.Flags().BoolVar(&rawOutput, "raw", false, "output raw value only")
	storeCmd.AddCommand(storeGetCmd)

	// List subcommand
	storeCmd.AddCommand(storeListCmd)

	// Delete subcommand
	storeCmd.AddCommand(storeDeleteCmd)

	// Session subcommands
	storeCmd.AddCommand(storeSessionCmd)
	storeSessionCmd.AddCommand(storeSessionStartCmd)
	storeSessionCmd.AddCommand(storeSessionEndCmd)
	storeSessionCmd.AddCommand(storeSessionTrackCmd)
	storeSessionCmd.AddCommand(storeSessionFilesCmd)

	storeSessionExportCmd.Flags().BoolVar(&rawOutput, "raw", false, "output raw JSON without pretty printing")
	storeSessionCmd.AddCommand(storeSessionExportCmd)
}

func getStorePath() string {
	if storePath != "" {
		return storePath
	}
	return store.GetDefaultStorePath()
}
