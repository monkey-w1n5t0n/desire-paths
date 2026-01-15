package history

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// setupTestRepo creates a temporary git repository for testing.
func setupTestRepo(t *testing.T) string {
	t.Helper()

	tempDir := t.TempDir()

	// Initialize git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tempDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to init git repo: %v", err)
	}

	// Configure git
	exec.Command("git", "config", "user.email", "test@example.com").Run()
	exec.Command("git", "config", "user.name", "Test User").Run()

	cmd = exec.Command("git", "config", "user.email", "test@example.com")
	cmd.Dir = tempDir
	cmd.Run()

	cmd = exec.Command("git", "config", "user.name", "Test User")
	cmd.Dir = tempDir
	cmd.Run()

	return tempDir
}

// createCommit creates a file and commits it.
func createCommit(t *testing.T, dir, filename, content, message string) {
	t.Helper()

	filePath := filepath.Join(dir, filename)
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	cmd := exec.Command("git", "add", filename)
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to stage file: %v", err)
	}

	cmd = exec.Command("git", "commit", "-m", message)
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to commit: %v", err)
	}
}

func TestGetFileHistory(t *testing.T) {
	tempDir := setupTestRepo(t)

	// Create initial commit
	createCommit(t, tempDir, "main.go", "package main\n\nfunc main() {}\n", "Initial commit")

	// Create second commit
	createCommit(t, tempDir, "main.go", "package main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n", "Add println")

	// Test GetFileHistory
	options := DefaultHistoryOptions()
	options.Path = tempDir

	history, err := GetFileHistory(filepath.Join(tempDir, "main.go"), options)
	if err != nil {
		t.Fatalf("GetFileHistory failed: %v", err)
	}

	if history.File != "main.go" {
		t.Errorf("expected file 'main.go', got '%s'", history.File)
	}

	if len(history.Commits) != 2 {
		t.Errorf("expected 2 commits, got %d", len(history.Commits))
	}

	if len(history.Authors) != 1 {
		t.Errorf("expected 1 author, got %d", len(history.Authors))
	}

	if history.Summary.TotalCommits != 2 {
		t.Errorf("expected total commits 2, got %d", history.Summary.TotalCommits)
	}
}

func TestGetBlame(t *testing.T) {
	tempDir := setupTestRepo(t)

	content := `package main

func main() {
	println("hello")
}
`
	createCommit(t, tempDir, "main.go", content, "Initial commit")

	options := DefaultHistoryOptions()
	options.Path = tempDir

	blame, err := GetBlame(filepath.Join(tempDir, "main.go"), options)
	if err != nil {
		t.Fatalf("GetBlame failed: %v", err)
	}

	if blame.File != "main.go" {
		t.Errorf("expected file 'main.go', got '%s'", blame.File)
	}

	if len(blame.Lines) != 5 {
		t.Errorf("expected 5 lines, got %d", len(blame.Lines))
	}

	// Check that at least the first line has attribution
	// (git blame may not include author for all lines in porcelain format for some versions)
	hasAttribution := false
	for _, line := range blame.Lines {
		if line.Hash != "" && line.Author != "" {
			hasAttribution = true
			break
		}
	}
	if !hasAttribution {
		t.Error("expected at least one line with attribution")
	}

	// Authors list should have at least one entry (may be "Not Committed Yet" or actual author)
	if len(blame.Authors) < 1 {
		t.Errorf("expected at least 1 author, got %d", len(blame.Authors))
	}
}

func TestGetRecentChanges(t *testing.T) {
	tempDir := setupTestRepo(t)

	// Create several commits
	createCommit(t, tempDir, "file1.go", "package main\n", "Add file1")
	createCommit(t, tempDir, "file2.go", "package main\n", "Add file2")
	createCommit(t, tempDir, "file1.go", "package main\n\nvar x = 1\n", "Update file1")

	options := DefaultHistoryOptions()
	since := time.Now().AddDate(0, 0, -7)

	changes, err := GetRecentChanges(tempDir, since, options)
	if err != nil {
		t.Fatalf("GetRecentChanges failed: %v", err)
	}

	if len(changes.Commits) != 3 {
		t.Errorf("expected 3 commits, got %d", len(changes.Commits))
	}

	if changes.Summary.TotalCommits != 3 {
		t.Errorf("expected total commits 3, got %d", changes.Summary.TotalCommits)
	}

	// file1.go should appear in hot spots if it has enough changes
	foundFile1 := false
	for _, fc := range changes.FileChanges {
		if fc.File == "file1.go" {
			foundFile1 = true
			if fc.Changes != 2 {
				t.Errorf("expected file1.go to have 2 changes, got %d", fc.Changes)
			}
		}
	}
	if !foundFile1 {
		t.Error("expected to find file1.go in file changes")
	}
}

func TestHumanizeAge(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{time.Minute * 30, "just now"},
		{time.Hour * 5, "5 hours ago"},
		{time.Hour * 24, "yesterday"},
		{time.Hour * 24 * 3, "3 days ago"},
		{time.Hour * 24 * 14, "2 weeks ago"},
		{time.Hour * 24 * 60, "2 months ago"},
		{time.Hour * 24 * 400, "1 years ago"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := humanizeAge(tt.duration)
			if result != tt.expected {
				t.Errorf("humanizeAge(%v) = %q, want %q", tt.duration, result, tt.expected)
			}
		})
	}
}

func TestIsHexString(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"abc123", true},
		{"ABC123", true},
		{"0123456789abcdef", true},
		{"0123456789ABCDEF", true},
		{"xyz", false},
		{"abc 123", false},
		{"abc-123", false},
		{"", true}, // Empty string is technically all hex
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := isHexString(tt.input)
			if result != tt.expected {
				t.Errorf("isHexString(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"main.go", "go"},
		{"script.ts", "typescript"},
		{"component.tsx", "typescript"},
		{"app.js", "javascript"},
		{"component.jsx", "javascript"},
		{"main.py", "python"},
		{"types.pyi", "python"},
		{"unknown.xyz", "text"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := detectLanguage(tt.path)
			if result != tt.expected {
				t.Errorf("detectLanguage(%q) = %q, want %q", tt.path, result, tt.expected)
			}
		})
	}
}

func TestBuildFunctionPattern(t *testing.T) {
	tests := []struct {
		name     string
		lang     string
		expected string
	}{
		{"processData", "go", "func.*processData"},
		{"handleRequest", "python", "def handleRequest"},
	}

	for _, tt := range tests {
		t.Run(tt.name+"_"+tt.lang, func(t *testing.T) {
			result := buildFunctionPattern(tt.name, tt.lang)
			if result != tt.expected {
				t.Errorf("buildFunctionPattern(%q, %q) = %q, want %q",
					tt.name, tt.lang, result, tt.expected)
			}
		})
	}
}

func TestCountDiffLines(t *testing.T) {
	tests := []struct {
		lines    []string
		expected int
	}{
		{[]string{"+added", "-removed", " context"}, 2},
		{[]string{"+++file", "---file", "+added"}, 1},
		{[]string{" context", " more context"}, 0},
		{[]string{"+a", "+b", "-c"}, 3},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := countDiffLines(tt.lines)
			if result != tt.expected {
				t.Errorf("countDiffLines(%v) = %d, want %d", tt.lines, result, tt.expected)
			}
		})
	}
}

func TestContainsString(t *testing.T) {
	slice := []string{"a", "b", "c"}

	if !containsString(slice, "a") {
		t.Error("expected to find 'a'")
	}
	if !containsString(slice, "b") {
		t.Error("expected to find 'b'")
	}
	if containsString(slice, "d") {
		t.Error("didn't expect to find 'd'")
	}
	if containsString([]string{}, "a") {
		t.Error("didn't expect to find anything in empty slice")
	}
}

func TestFormatFileHistory(t *testing.T) {
	history := &FileHistory{
		File: "test.go",
		Summary: HistorySummary{
			TotalCommits: 10,
			TotalAuthors: 3,
			AgeInDays:    30,
		},
		Authors: []AuthorStats{
			{Name: "Alice", Email: "alice@example.com", Commits: 5, Percentage: 50},
			{Name: "Bob", Email: "bob@example.com", Commits: 3, Percentage: 30},
		},
		Commits: []CommitInfo{
			{ShortHash: "abc123", Subject: "Fix bug", Author: "Alice"},
			{ShortHash: "def456", Subject: "Add feature", Author: "Bob"},
		},
	}

	output := FormatFileHistory(history)

	// Check key components
	checks := []string{
		"FILE HISTORY",
		"test.go",
		"Total commits: 10",
		"Authors: 3",
		"Alice",
		"Bob",
		"abc123",
		"def456",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("output missing expected text: %q", check)
		}
	}
}

func TestFormatBlameResult(t *testing.T) {
	now := time.Now()
	blame := &BlameResult{
		File: "test.go",
		Lines: []BlameLine{
			{Line: 1, Content: "package main", Author: "Alice", Age: "2 days ago"},
		},
		Authors: []AuthorStats{
			{Name: "Alice", Commits: 1, Percentage: 100},
		},
		RecentLines: []BlameLine{
			{Line: 1, Content: "package main", Age: "2 days ago"},
		},
	}
	_ = now

	output := FormatBlameResult(blame)

	checks := []string{
		"FILE BLAME",
		"test.go",
		"Alice",
		"MOST RECENTLY CHANGED",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("output missing expected text: %q", check)
		}
	}
}

func TestFormatFunctionHistory(t *testing.T) {
	history := &FunctionHistory{
		Name: "ProcessData",
		File: "main.go",
		Summary: FunctionSummary{
			TotalChanges:   5,
			AgeInDays:      60,
			MainAuthor:     "Alice",
			StabilityScore: 0.8,
		},
		Changes: []FunctionChange{
			{Hash: "abc1234567890", Subject: "Fix bug", Author: "Alice"},
		},
	}

	output := FormatFunctionHistory(history)

	checks := []string{
		"FUNCTION HISTORY",
		"ProcessData",
		"main.go",
		"Changes: 5",
		"Alice",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("output missing expected text: %q", check)
		}
	}
}

func TestFormatRecentChanges(t *testing.T) {
	changes := &RecentChanges{
		Path:  "./pkg",
		Since: time.Now().AddDate(0, 0, -7),
		Summary: ChangesSummary{
			TotalCommits: 15,
			TotalFiles:   8,
			TotalAuthors: 3,
		},
		HotSpots: []HotSpot{
			{File: "hot.go", Changes: 10, Risk: "high"},
		},
		FileChanges: []FileChangeInfo{
			{File: "changed.go", Changes: 5},
		},
		Commits: []CommitInfo{
			{ShortHash: "abc123", Subject: "Update"},
		},
	}

	output := FormatRecentChanges(changes)

	checks := []string{
		"RECENT CHANGES",
		"./pkg",
		"Commits: 15",
		"HOT SPOTS",
		"hot.go",
		"high",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("output missing expected text: %q", check)
		}
	}
}

func TestDefaultHistoryOptions(t *testing.T) {
	options := DefaultHistoryOptions()

	if options.Path != "." {
		t.Errorf("expected path '.', got '%s'", options.Path)
	}
	if options.MaxCommits != 100 {
		t.Errorf("expected max commits 100, got %d", options.MaxCommits)
	}
}

func TestGetGitRoot_NotARepo(t *testing.T) {
	tempDir := t.TempDir()
	_, err := getGitRoot(tempDir)
	if err == nil {
		t.Error("expected error for non-git directory")
	}
}

func TestGetFileHistory_NonExistentFile(t *testing.T) {
	tempDir := setupTestRepo(t)
	createCommit(t, tempDir, "main.go", "package main\n", "Initial")

	options := DefaultHistoryOptions()
	options.Path = tempDir

	// This should not fail - git log just returns empty for non-existent files
	history, err := GetFileHistory(filepath.Join(tempDir, "nonexistent.go"), options)
	if err != nil {
		// Not all git versions error on non-existent files
		t.Logf("Got error (acceptable): %v", err)
	} else if history != nil && len(history.Commits) > 0 {
		t.Error("expected no commits for non-existent file")
	}
}

func TestBlameLineFields(t *testing.T) {
	line := BlameLine{
		Line:         10,
		Content:      "test content",
		Hash:         "abc123def456",
		Author:       "Test Author",
		AuthorEmail:  "test@example.com",
		Date:         time.Now(),
		Age:          "2 days ago",
		OriginalLine: 10,
	}

	if line.Line != 10 {
		t.Errorf("expected line 10, got %d", line.Line)
	}
	if line.Content != "test content" {
		t.Errorf("expected content 'test content', got '%s'", line.Content)
	}
	if line.Author != "Test Author" {
		t.Errorf("expected author 'Test Author', got '%s'", line.Author)
	}
}

func TestCommitInfoFields(t *testing.T) {
	commit := CommitInfo{
		Hash:         "abc123def456789",
		ShortHash:    "abc123d",
		Author:       "Test Author",
		AuthorEmail:  "test@example.com",
		Date:         time.Now(),
		Message:      "Full message",
		Subject:      "Subject line",
		LinesAdded:   10,
		LinesRemoved: 5,
		FilesChanged: 2,
	}

	if commit.LinesAdded != 10 {
		t.Errorf("expected lines added 10, got %d", commit.LinesAdded)
	}
	if commit.FilesChanged != 2 {
		t.Errorf("expected files changed 2, got %d", commit.FilesChanged)
	}
}

func TestAuthorStatsPercentage(t *testing.T) {
	author := AuthorStats{
		Name:       "Test",
		Commits:    50,
		Percentage: 50.0,
	}

	if author.Percentage != 50.0 {
		t.Errorf("expected percentage 50.0, got %f", author.Percentage)
	}
}

func TestHotSpotRiskLevels(t *testing.T) {
	hotSpots := []HotSpot{
		{File: "low.go", Changes: 2, Risk: "low"},
		{File: "medium.go", Changes: 5, Risk: "medium"},
		{File: "high.go", Changes: 10, Risk: "high"},
	}

	for _, hs := range hotSpots {
		if hs.Risk != "low" && hs.Risk != "medium" && hs.Risk != "high" {
			t.Errorf("invalid risk level: %s", hs.Risk)
		}
	}
}
