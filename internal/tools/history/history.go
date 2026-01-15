// Package history provides git history analysis tools.
// It helps AI agents understand code evolution, attribution,
// and change patterns over time.
package history

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// FileHistory represents the history of a file.
type FileHistory struct {
	File      string          `json:"file"`
	Commits   []CommitInfo    `json:"commits"`
	Authors   []AuthorStats   `json:"authors"`
	Timeline  []TimelineEntry `json:"timeline"`
	Summary   HistorySummary  `json:"summary"`
}

// CommitInfo represents a single commit.
type CommitInfo struct {
	Hash        string    `json:"hash"`
	ShortHash   string    `json:"short_hash"`
	Author      string    `json:"author"`
	AuthorEmail string    `json:"author_email"`
	Date        time.Time `json:"date"`
	Message     string    `json:"message"`
	Subject     string    `json:"subject"`
	LinesAdded  int       `json:"lines_added"`
	LinesRemoved int      `json:"lines_removed"`
	FilesChanged int      `json:"files_changed"`
}

// AuthorStats represents contribution statistics for an author.
type AuthorStats struct {
	Name         string  `json:"name"`
	Email        string  `json:"email"`
	Commits      int     `json:"commits"`
	LinesAdded   int     `json:"lines_added"`
	LinesRemoved int     `json:"lines_removed"`
	FirstCommit  time.Time `json:"first_commit"`
	LastCommit   time.Time `json:"last_commit"`
	Percentage   float64 `json:"percentage"`
}

// TimelineEntry represents activity in a time period.
type TimelineEntry struct {
	Period       string `json:"period"` // e.g., "2024-01", "Week 3"
	Commits      int    `json:"commits"`
	LinesAdded   int    `json:"lines_added"`
	LinesRemoved int    `json:"lines_removed"`
}

// HistorySummary provides aggregate statistics.
type HistorySummary struct {
	TotalCommits     int       `json:"total_commits"`
	TotalAuthors     int       `json:"total_authors"`
	FirstCommit      time.Time `json:"first_commit"`
	LastCommit       time.Time `json:"last_commit"`
	AgeInDays        int       `json:"age_in_days"`
	TotalLinesAdded  int       `json:"total_lines_added"`
	TotalLinesRemoved int      `json:"total_lines_removed"`
	MostActiveAuthor string    `json:"most_active_author"`
}

// BlameLine represents a single line with its attribution.
type BlameLine struct {
	Line         int       `json:"line"`
	Content      string    `json:"content"`
	Hash         string    `json:"hash"`
	Author       string    `json:"author"`
	AuthorEmail  string    `json:"author_email"`
	Date         time.Time `json:"date"`
	Age          string    `json:"age"` // human-readable age
	OriginalLine int       `json:"original_line"`
	OriginalFile string    `json:"original_file,omitempty"`
}

// BlameResult represents the complete blame output.
type BlameResult struct {
	File        string      `json:"file"`
	Lines       []BlameLine `json:"lines"`
	Authors     []AuthorStats `json:"authors"`
	RecentLines []BlameLine `json:"recent_lines"` // Most recently changed lines
	OldestLines []BlameLine `json:"oldest_lines"` // Oldest unchanged lines
}

// FunctionHistory tracks the evolution of a specific function.
type FunctionHistory struct {
	Name        string        `json:"name"`
	File        string        `json:"file"`
	CurrentLine int           `json:"current_line"`
	Changes     []FunctionChange `json:"changes"`
	Authors     []AuthorStats `json:"authors"`
	Summary     FunctionSummary `json:"summary"`
}

// FunctionChange represents a change to the function.
type FunctionChange struct {
	Hash         string    `json:"hash"`
	Author       string    `json:"author"`
	Date         time.Time `json:"date"`
	Subject      string    `json:"subject"`
	LinesChanged int       `json:"lines_changed"`
	ChangeType   string    `json:"change_type"` // added, modified, renamed, deleted
	Diff         string    `json:"diff,omitempty"`
}

// FunctionSummary provides aggregate stats for function history.
type FunctionSummary struct {
	TotalChanges   int       `json:"total_changes"`
	AgeInDays      int       `json:"age_in_days"`
	FirstCommit    time.Time `json:"first_commit"`
	LastCommit     time.Time `json:"last_commit"`
	MainAuthor     string    `json:"main_author"`
	StabilityScore float64   `json:"stability_score"` // Higher = more stable
}

// RecentChanges represents recent changes to the codebase.
type RecentChanges struct {
	Path          string           `json:"path"`
	Since         time.Time        `json:"since"`
	Commits       []CommitInfo     `json:"commits"`
	FileChanges   []FileChangeInfo `json:"file_changes"`
	HotSpots      []HotSpot        `json:"hot_spots"`
	Summary       ChangesSummary   `json:"summary"`
}

// FileChangeInfo tracks changes to a specific file.
type FileChangeInfo struct {
	File         string `json:"file"`
	Changes      int    `json:"changes"`
	LinesAdded   int    `json:"lines_added"`
	LinesRemoved int    `json:"lines_removed"`
	Authors      []string `json:"authors"`
}

// HotSpot identifies frequently changed code areas.
type HotSpot struct {
	File       string   `json:"file"`
	Changes    int      `json:"changes"`
	Authors    int      `json:"authors"`
	RecentDays int      `json:"recent_days"` // Days since last change
	Risk       string   `json:"risk"` // low, medium, high
}

// ChangesSummary provides aggregate stats for recent changes.
type ChangesSummary struct {
	TotalCommits    int `json:"total_commits"`
	TotalFiles      int `json:"total_files"`
	TotalAuthors    int `json:"total_authors"`
	TotalLinesAdded int `json:"total_lines_added"`
	TotalLinesRemoved int `json:"total_lines_removed"`
}

// HistoryOptions configures history retrieval.
type HistoryOptions struct {
	Path       string
	MaxCommits int
	Since      time.Time
	Until      time.Time
	Author     string
}

// DefaultHistoryOptions returns sensible defaults.
func DefaultHistoryOptions() HistoryOptions {
	return HistoryOptions{
		Path:       ".",
		MaxCommits: 100,
	}
}

// GetFileHistory retrieves the history of a file.
func GetFileHistory(file string, options HistoryOptions) (*FileHistory, error) {
	// Get the git root
	gitRoot, err := getGitRoot(options.Path)
	if err != nil {
		return nil, err
	}

	// Make file path relative to git root
	absFile, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	relFile, err := filepath.Rel(gitRoot, absFile)
	if err != nil {
		relFile = file
	}

	// Build git log command
	args := []string{"log", "--follow", "--format=%H|%h|%an|%ae|%aI|%s"}
	if options.MaxCommits > 0 {
		args = append(args, fmt.Sprintf("-n%d", options.MaxCommits))
	}
	if !options.Since.IsZero() {
		args = append(args, fmt.Sprintf("--since=%s", options.Since.Format("2006-01-02")))
	}
	if !options.Until.IsZero() {
		args = append(args, fmt.Sprintf("--until=%s", options.Until.Format("2006-01-02")))
	}
	if options.Author != "" {
		args = append(args, fmt.Sprintf("--author=%s", options.Author))
	}
	args = append(args, "--", relFile)

	cmd := exec.Command("git", args...)
	cmd.Dir = gitRoot
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	history := &FileHistory{
		File: relFile,
	}

	// Parse commits
	scanner := bufio.NewScanner(bytes.NewReader(output))
	authorMap := make(map[string]*AuthorStats)
	monthlyActivity := make(map[string]*TimelineEntry)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "|", 6)
		if len(parts) < 6 {
			continue
		}

		date, _ := time.Parse(time.RFC3339, parts[4])
		commit := CommitInfo{
			Hash:        parts[0],
			ShortHash:   parts[1],
			Author:      parts[2],
			AuthorEmail: parts[3],
			Date:        date,
			Subject:     parts[5],
		}

		// Get stats for this commit
		stats := getCommitStats(gitRoot, commit.Hash, relFile)
		commit.LinesAdded = stats.added
		commit.LinesRemoved = stats.removed
		commit.FilesChanged = stats.files

		history.Commits = append(history.Commits, commit)

		// Update author stats
		author := authorMap[commit.AuthorEmail]
		if author == nil {
			author = &AuthorStats{
				Name:        commit.Author,
				Email:       commit.AuthorEmail,
				FirstCommit: commit.Date,
			}
			authorMap[commit.AuthorEmail] = author
		}
		author.Commits++
		author.LinesAdded += commit.LinesAdded
		author.LinesRemoved += commit.LinesRemoved
		if commit.Date.Before(author.FirstCommit) {
			author.FirstCommit = commit.Date
		}
		if commit.Date.After(author.LastCommit) {
			author.LastCommit = commit.Date
		}

		// Update monthly activity
		month := commit.Date.Format("2006-01")
		entry := monthlyActivity[month]
		if entry == nil {
			entry = &TimelineEntry{Period: month}
			monthlyActivity[month] = entry
		}
		entry.Commits++
		entry.LinesAdded += commit.LinesAdded
		entry.LinesRemoved += commit.LinesRemoved
	}

	// Build author list sorted by commits
	for _, author := range authorMap {
		if len(history.Commits) > 0 {
			author.Percentage = float64(author.Commits) / float64(len(history.Commits)) * 100
		}
		history.Authors = append(history.Authors, *author)
	}
	sort.Slice(history.Authors, func(i, j int) bool {
		return history.Authors[i].Commits > history.Authors[j].Commits
	})

	// Build timeline sorted by period
	for _, entry := range monthlyActivity {
		history.Timeline = append(history.Timeline, *entry)
	}
	sort.Slice(history.Timeline, func(i, j int) bool {
		return history.Timeline[i].Period < history.Timeline[j].Period
	})

	// Build summary
	if len(history.Commits) > 0 {
		history.Summary = HistorySummary{
			TotalCommits: len(history.Commits),
			TotalAuthors: len(history.Authors),
			LastCommit:   history.Commits[0].Date,
			FirstCommit:  history.Commits[len(history.Commits)-1].Date,
		}
		history.Summary.AgeInDays = int(time.Since(history.Summary.FirstCommit).Hours() / 24)
		if len(history.Authors) > 0 {
			history.Summary.MostActiveAuthor = history.Authors[0].Name
		}

		for _, c := range history.Commits {
			history.Summary.TotalLinesAdded += c.LinesAdded
			history.Summary.TotalLinesRemoved += c.LinesRemoved
		}
	}

	return history, nil
}

// commitStats holds stats for a single commit.
type commitStats struct {
	added   int
	removed int
	files   int
}

// getCommitStats gets line stats for a commit.
func getCommitStats(gitRoot, hash, file string) commitStats {
	args := []string{"show", "--numstat", "--format=", hash, "--", file}
	cmd := exec.Command("git", args...)
	cmd.Dir = gitRoot
	output, err := cmd.Output()
	if err != nil {
		return commitStats{}
	}

	var stats commitStats
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			added, _ := strconv.Atoi(parts[0])
			removed, _ := strconv.Atoi(parts[1])
			stats.added += added
			stats.removed += removed
			stats.files++
		}
	}

	return stats
}

// GetBlame retrieves blame information for a file.
func GetBlame(file string, options HistoryOptions) (*BlameResult, error) {
	gitRoot, err := getGitRoot(options.Path)
	if err != nil {
		return nil, err
	}

	absFile, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	relFile, err := filepath.Rel(gitRoot, absFile)
	if err != nil {
		relFile = file
	}

	// Run git blame with porcelain output
	cmd := exec.Command("git", "blame", "--porcelain", relFile)
	cmd.Dir = gitRoot
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git blame failed: %w", err)
	}

	result := &BlameResult{
		File: relFile,
	}

	// Parse porcelain output
	lines := strings.Split(string(output), "\n")
	authorMap := make(map[string]*AuthorStats)
	var currentLine BlameLine
	lineNum := 0

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line == "" {
			continue
		}

		// Check for commit hash line
		if len(line) >= 40 && isHexString(line[:40]) {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				currentLine = BlameLine{
					Hash: parts[0],
				}
				origLine, _ := strconv.Atoi(parts[1])
				currentLine.OriginalLine = origLine
			}
			continue
		}

		// Parse header fields
		switch {
		case strings.HasPrefix(line, "author "):
			currentLine.Author = strings.TrimPrefix(line, "author ")
		case strings.HasPrefix(line, "author-mail "):
			email := strings.TrimPrefix(line, "author-mail ")
			currentLine.AuthorEmail = strings.Trim(email, "<>")
		case strings.HasPrefix(line, "author-time "):
			timestamp := strings.TrimPrefix(line, "author-time ")
			ts, _ := strconv.ParseInt(timestamp, 10, 64)
			currentLine.Date = time.Unix(ts, 0)
			currentLine.Age = humanizeAge(time.Since(currentLine.Date))
		case strings.HasPrefix(line, "filename "):
			currentLine.OriginalFile = strings.TrimPrefix(line, "filename ")
		case strings.HasPrefix(line, "\t"):
			// This is the actual content line
			lineNum++
			currentLine.Line = lineNum
			currentLine.Content = strings.TrimPrefix(line, "\t")
			result.Lines = append(result.Lines, currentLine)

			// Update author stats
			author := authorMap[currentLine.AuthorEmail]
			if author == nil {
				author = &AuthorStats{
					Name:        currentLine.Author,
					Email:       currentLine.AuthorEmail,
					FirstCommit: currentLine.Date,
				}
				authorMap[currentLine.AuthorEmail] = author
			}
			author.Commits++
			if currentLine.Date.Before(author.FirstCommit) {
				author.FirstCommit = currentLine.Date
			}
			if currentLine.Date.After(author.LastCommit) {
				author.LastCommit = currentLine.Date
			}
		}
	}

	// Build author list
	for _, author := range authorMap {
		author.Percentage = float64(author.Commits) / float64(len(result.Lines)) * 100
		result.Authors = append(result.Authors, *author)
	}
	sort.Slice(result.Authors, func(i, j int) bool {
		return result.Authors[i].Commits > result.Authors[j].Commits
	})

	// Find recent and oldest lines
	if len(result.Lines) > 0 {
		sortedByDate := make([]BlameLine, len(result.Lines))
		copy(sortedByDate, result.Lines)
		sort.Slice(sortedByDate, func(i, j int) bool {
			return sortedByDate[i].Date.After(sortedByDate[j].Date)
		})

		// Most recently changed (up to 10)
		recentCount := 10
		if len(sortedByDate) < recentCount {
			recentCount = len(sortedByDate)
		}
		result.RecentLines = sortedByDate[:recentCount]

		// Oldest unchanged (up to 10)
		oldestCount := 10
		if len(sortedByDate) < oldestCount {
			oldestCount = len(sortedByDate)
		}
		result.OldestLines = sortedByDate[len(sortedByDate)-oldestCount:]
	}

	return result, nil
}

// GetFunctionHistory tracks the history of a specific function.
func GetFunctionHistory(file, funcName string, options HistoryOptions) (*FunctionHistory, error) {
	gitRoot, err := getGitRoot(options.Path)
	if err != nil {
		return nil, err
	}

	absFile, err := filepath.Abs(file)
	if err != nil {
		return nil, err
	}
	relFile, err := filepath.Rel(gitRoot, absFile)
	if err != nil {
		relFile = file
	}

	// Use git log with -L to track function history
	// Pattern depends on language
	lang := detectLanguage(file)
	pattern := buildFunctionPattern(funcName, lang)

	args := []string{"log", "-L", fmt.Sprintf(":%s:%s", pattern, relFile), "--format=%H|%an|%aI|%s"}
	if options.MaxCommits > 0 {
		args = append(args, fmt.Sprintf("-n%d", options.MaxCommits))
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = gitRoot
	output, err := cmd.Output()
	if err != nil {
		// Fall back to grep-based approach if -L doesn't work
		return getFunctionHistoryFallback(gitRoot, relFile, funcName, options)
	}

	history := &FunctionHistory{
		Name: funcName,
		File: relFile,
	}

	authorMap := make(map[string]*AuthorStats)

	// Parse output
	scanner := bufio.NewScanner(bytes.NewReader(output))
	var currentChange *FunctionChange
	var diffLines []string

	for scanner.Scan() {
		line := scanner.Text()

		if strings.Contains(line, "|") && len(line) >= 40 {
			// Save previous change
			if currentChange != nil {
				if len(diffLines) > 0 {
					currentChange.Diff = strings.Join(diffLines, "\n")
					currentChange.LinesChanged = countDiffLines(diffLines)
				}
				history.Changes = append(history.Changes, *currentChange)
			}

			parts := strings.SplitN(line, "|", 4)
			if len(parts) >= 4 {
				date, _ := time.Parse(time.RFC3339, parts[2])
				currentChange = &FunctionChange{
					Hash:    parts[0],
					Author:  parts[1],
					Date:    date,
					Subject: parts[3],
				}
				diffLines = nil

				// Update author stats
				author := authorMap[parts[1]]
				if author == nil {
					author = &AuthorStats{
						Name:        parts[1],
						FirstCommit: date,
					}
					authorMap[parts[1]] = author
				}
				author.Commits++
				if date.Before(author.FirstCommit) {
					author.FirstCommit = date
				}
				if date.After(author.LastCommit) {
					author.LastCommit = date
				}
			}
		} else if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") || strings.HasPrefix(line, " ") {
			diffLines = append(diffLines, line)
		}
	}

	// Save last change
	if currentChange != nil {
		if len(diffLines) > 0 {
			currentChange.Diff = strings.Join(diffLines, "\n")
			currentChange.LinesChanged = countDiffLines(diffLines)
		}
		history.Changes = append(history.Changes, *currentChange)
	}

	// Build author list
	for _, author := range authorMap {
		history.Authors = append(history.Authors, *author)
	}
	sort.Slice(history.Authors, func(i, j int) bool {
		return history.Authors[i].Commits > history.Authors[j].Commits
	})

	// Build summary
	if len(history.Changes) > 0 {
		history.Summary = FunctionSummary{
			TotalChanges: len(history.Changes),
			FirstCommit:  history.Changes[len(history.Changes)-1].Date,
			LastCommit:   history.Changes[0].Date,
		}
		history.Summary.AgeInDays = int(time.Since(history.Summary.FirstCommit).Hours() / 24)
		if len(history.Authors) > 0 {
			history.Summary.MainAuthor = history.Authors[0].Name
		}

		// Calculate stability score (fewer recent changes = more stable)
		recentChanges := 0
		thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
		for _, c := range history.Changes {
			if c.Date.After(thirtyDaysAgo) {
				recentChanges++
			}
		}
		if len(history.Changes) > 0 {
			history.Summary.StabilityScore = 1.0 - float64(recentChanges)/float64(len(history.Changes))
		}
	}

	return history, nil
}

// getFunctionHistoryFallback uses grep to find commits that changed a function.
func getFunctionHistoryFallback(gitRoot, file, funcName string, options HistoryOptions) (*FunctionHistory, error) {
	// Search for commits that changed lines matching the function name
	args := []string{"log", "-p", "--follow", fmt.Sprintf("-S%s", funcName), "--format=%H|%an|%aI|%s", "--", file}
	if options.MaxCommits > 0 {
		args = append(args, fmt.Sprintf("-n%d", options.MaxCommits))
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = gitRoot
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	history := &FunctionHistory{
		Name: funcName,
		File: file,
	}

	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "|") && len(line) >= 40 {
			parts := strings.SplitN(line, "|", 4)
			if len(parts) >= 4 {
				date, _ := time.Parse(time.RFC3339, parts[2])
				change := FunctionChange{
					Hash:    parts[0],
					Author:  parts[1],
					Date:    date,
					Subject: parts[3],
				}
				history.Changes = append(history.Changes, change)
			}
		}
	}

	return history, nil
}

// GetRecentChanges retrieves recent changes to the codebase.
func GetRecentChanges(path string, since time.Time, options HistoryOptions) (*RecentChanges, error) {
	gitRoot, err := getGitRoot(path)
	if err != nil {
		return nil, err
	}

	relPath := "."
	if path != "" && path != "." {
		absPath, _ := filepath.Abs(path)
		relPath, _ = filepath.Rel(gitRoot, absPath)
		if relPath == "" {
			relPath = "."
		}
	}

	if since.IsZero() {
		since = time.Now().AddDate(0, 0, -7) // Default: last 7 days
	}

	changes := &RecentChanges{
		Path:  relPath,
		Since: since,
	}

	// Get recent commits
	args := []string{
		"log",
		fmt.Sprintf("--since=%s", since.Format("2006-01-02")),
		"--format=%H|%h|%an|%ae|%aI|%s",
	}
	if relPath != "." {
		args = append(args, "--", relPath)
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = gitRoot
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}

	authorSet := make(map[string]bool)
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "|", 6)
		if len(parts) < 6 {
			continue
		}

		date, _ := time.Parse(time.RFC3339, parts[4])
		commit := CommitInfo{
			Hash:        parts[0],
			ShortHash:   parts[1],
			Author:      parts[2],
			AuthorEmail: parts[3],
			Date:        date,
			Subject:     parts[5],
		}

		// Get stats
		stats := getCommitStats(gitRoot, commit.Hash, "")
		commit.LinesAdded = stats.added
		commit.LinesRemoved = stats.removed
		commit.FilesChanged = stats.files

		changes.Commits = append(changes.Commits, commit)
		authorSet[commit.Author] = true
		changes.Summary.TotalLinesAdded += commit.LinesAdded
		changes.Summary.TotalLinesRemoved += commit.LinesRemoved
	}

	changes.Summary.TotalCommits = len(changes.Commits)
	changes.Summary.TotalAuthors = len(authorSet)

	// Get file-level statistics
	fileChanges := make(map[string]*FileChangeInfo)
	for _, commit := range changes.Commits {
		files := getCommitFiles(gitRoot, commit.Hash)
		for _, f := range files {
			fc := fileChanges[f]
			if fc == nil {
				fc = &FileChangeInfo{File: f}
				fileChanges[f] = fc
			}
			fc.Changes++
			if !containsString(fc.Authors, commit.Author) {
				fc.Authors = append(fc.Authors, commit.Author)
			}
		}
	}

	for _, fc := range fileChanges {
		changes.FileChanges = append(changes.FileChanges, *fc)
	}
	sort.Slice(changes.FileChanges, func(i, j int) bool {
		return changes.FileChanges[i].Changes > changes.FileChanges[j].Changes
	})

	changes.Summary.TotalFiles = len(changes.FileChanges)

	// Identify hot spots (frequently changed files)
	for _, fc := range changes.FileChanges {
		if fc.Changes >= 3 { // Threshold for "hot"
			risk := "low"
			if fc.Changes >= 10 {
				risk = "high"
			} else if fc.Changes >= 5 {
				risk = "medium"
			}

			changes.HotSpots = append(changes.HotSpots, HotSpot{
				File:    fc.File,
				Changes: fc.Changes,
				Authors: len(fc.Authors),
				Risk:    risk,
			})
		}
	}

	return changes, nil
}

// getCommitFiles gets the list of files changed in a commit.
func getCommitFiles(gitRoot, hash string) []string {
	cmd := exec.Command("git", "show", "--name-only", "--format=", hash)
	cmd.Dir = gitRoot
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	var files []string
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		file := scanner.Text()
		if file != "" {
			files = append(files, file)
		}
	}

	return files
}

// Helper functions

func getGitRoot(path string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	if path != "" {
		cmd.Dir = path
	}
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("not a git repository: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func isHexString(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func humanizeAge(d time.Duration) string {
	hours := d.Hours()
	if hours < 1 {
		return "just now"
	}
	if hours < 24 {
		return fmt.Sprintf("%d hours ago", int(hours))
	}
	days := int(hours / 24)
	if days == 1 {
		return "yesterday"
	}
	if days < 7 {
		return fmt.Sprintf("%d days ago", days)
	}
	weeks := days / 7
	if weeks < 4 {
		return fmt.Sprintf("%d weeks ago", weeks)
	}
	months := days / 30
	if months < 12 {
		return fmt.Sprintf("%d months ago", months)
	}
	years := days / 365
	return fmt.Sprintf("%d years ago", years)
}

func detectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go":
		return "go"
	case ".ts", ".tsx":
		return "typescript"
	case ".js", ".jsx":
		return "javascript"
	case ".py", ".pyi":
		return "python"
	default:
		return "text"
	}
}

func buildFunctionPattern(name, lang string) string {
	switch lang {
	case "go":
		return fmt.Sprintf("func.*%s", regexp.QuoteMeta(name))
	case "typescript", "javascript":
		return fmt.Sprintf("function %s\\|%s.*=>\\|%s(",
			regexp.QuoteMeta(name), regexp.QuoteMeta(name), regexp.QuoteMeta(name))
	case "python":
		return fmt.Sprintf("def %s", regexp.QuoteMeta(name))
	default:
		return name
	}
}

func countDiffLines(lines []string) int {
	count := 0
	for _, line := range lines {
		if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
			if !strings.HasPrefix(line, "+++") && !strings.HasPrefix(line, "---") {
				count++
			}
		}
	}
	return count
}

func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}

// FormatFileHistory formats file history for display.
func FormatFileHistory(history *FileHistory) string {
	var sb strings.Builder

	sb.WriteString("FILE HISTORY\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n")
	sb.WriteString(fmt.Sprintf("File: %s\n", history.File))
	sb.WriteString(fmt.Sprintf("Total commits: %d\n", history.Summary.TotalCommits))
	sb.WriteString(fmt.Sprintf("Authors: %d\n", history.Summary.TotalAuthors))
	sb.WriteString(fmt.Sprintf("Age: %d days\n", history.Summary.AgeInDays))
	sb.WriteString(fmt.Sprintf("Lines added: +%d\n", history.Summary.TotalLinesAdded))
	sb.WriteString(fmt.Sprintf("Lines removed: -%d\n\n", history.Summary.TotalLinesRemoved))

	// Top authors
	sb.WriteString("TOP AUTHORS:\n")
	sb.WriteString(strings.Repeat("-", 40) + "\n")
	for i, author := range history.Authors {
		if i >= 5 {
			break
		}
		sb.WriteString(fmt.Sprintf("  • %s <%s>\n", author.Name, author.Email))
		sb.WriteString(fmt.Sprintf("    %d commits (%.1f%%)\n", author.Commits, author.Percentage))
	}
	sb.WriteString("\n")

	// Recent commits
	sb.WriteString("RECENT COMMITS:\n")
	sb.WriteString(strings.Repeat("-", 40) + "\n")
	for i, commit := range history.Commits {
		if i >= 10 {
			sb.WriteString(fmt.Sprintf("  ... and %d more commits\n", len(history.Commits)-10))
			break
		}
		sb.WriteString(fmt.Sprintf("  %s %s\n", commit.ShortHash, commit.Subject))
		sb.WriteString(fmt.Sprintf("    by %s, %s\n", commit.Author, humanizeAge(time.Since(commit.Date))))
	}

	return sb.String()
}

// FormatBlameResult formats blame result for display.
func FormatBlameResult(blame *BlameResult) string {
	var sb strings.Builder

	sb.WriteString("FILE BLAME\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n")
	sb.WriteString(fmt.Sprintf("File: %s\n", blame.File))
	sb.WriteString(fmt.Sprintf("Lines: %d\n\n", len(blame.Lines)))

	// Authors
	sb.WriteString("AUTHORS:\n")
	sb.WriteString(strings.Repeat("-", 40) + "\n")
	for _, author := range blame.Authors {
		sb.WriteString(fmt.Sprintf("  • %s: %d lines (%.1f%%)\n",
			author.Name, author.Commits, author.Percentage))
	}
	sb.WriteString("\n")

	// Recent lines
	if len(blame.RecentLines) > 0 {
		sb.WriteString("MOST RECENTLY CHANGED:\n")
		sb.WriteString(strings.Repeat("-", 40) + "\n")
		for _, line := range blame.RecentLines {
			content := line.Content
			if len(content) > 50 {
				content = content[:50] + "..."
			}
			sb.WriteString(fmt.Sprintf("  L%d: %s (%s)\n", line.Line, content, line.Age))
		}
		sb.WriteString("\n")
	}

	// Oldest lines
	if len(blame.OldestLines) > 0 {
		sb.WriteString("OLDEST UNCHANGED:\n")
		sb.WriteString(strings.Repeat("-", 40) + "\n")
		for _, line := range blame.OldestLines {
			content := line.Content
			if len(content) > 50 {
				content = content[:50] + "..."
			}
			sb.WriteString(fmt.Sprintf("  L%d: %s (%s)\n", line.Line, content, line.Age))
		}
	}

	return sb.String()
}

// FormatFunctionHistory formats function history for display.
func FormatFunctionHistory(history *FunctionHistory) string {
	var sb strings.Builder

	sb.WriteString("FUNCTION HISTORY\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n")
	sb.WriteString(fmt.Sprintf("Function: %s\n", history.Name))
	sb.WriteString(fmt.Sprintf("File: %s\n", history.File))
	sb.WriteString(fmt.Sprintf("Changes: %d\n", history.Summary.TotalChanges))
	sb.WriteString(fmt.Sprintf("Age: %d days\n", history.Summary.AgeInDays))
	sb.WriteString(fmt.Sprintf("Stability: %.1f%%\n", history.Summary.StabilityScore*100))
	sb.WriteString(fmt.Sprintf("Main author: %s\n\n", history.Summary.MainAuthor))

	sb.WriteString("CHANGE LOG:\n")
	sb.WriteString(strings.Repeat("-", 40) + "\n")
	for i, change := range history.Changes {
		if i >= 15 {
			sb.WriteString(fmt.Sprintf("  ... and %d more changes\n", len(history.Changes)-15))
			break
		}
		sb.WriteString(fmt.Sprintf("  %s %s\n", change.Hash[:7], change.Subject))
		sb.WriteString(fmt.Sprintf("    by %s, %s\n", change.Author, humanizeAge(time.Since(change.Date))))
		if change.LinesChanged > 0 {
			sb.WriteString(fmt.Sprintf("    %d lines changed\n", change.LinesChanged))
		}
	}

	return sb.String()
}

// FormatRecentChanges formats recent changes for display.
func FormatRecentChanges(changes *RecentChanges) string {
	var sb strings.Builder

	sb.WriteString("RECENT CHANGES\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n")
	sb.WriteString(fmt.Sprintf("Path: %s\n", changes.Path))
	sb.WriteString(fmt.Sprintf("Since: %s\n", changes.Since.Format("2006-01-02")))
	sb.WriteString(fmt.Sprintf("Commits: %d\n", changes.Summary.TotalCommits))
	sb.WriteString(fmt.Sprintf("Files: %d\n", changes.Summary.TotalFiles))
	sb.WriteString(fmt.Sprintf("Authors: %d\n", changes.Summary.TotalAuthors))
	sb.WriteString(fmt.Sprintf("Lines: +%d/-%d\n\n",
		changes.Summary.TotalLinesAdded, changes.Summary.TotalLinesRemoved))

	// Hot spots
	if len(changes.HotSpots) > 0 {
		sb.WriteString("HOT SPOTS (frequently changed):\n")
		sb.WriteString(strings.Repeat("-", 40) + "\n")
		for i, hs := range changes.HotSpots {
			if i >= 10 {
				break
			}
			riskIcon := "•"
			if hs.Risk == "high" {
				riskIcon = "!"
			} else if hs.Risk == "medium" {
				riskIcon = "*"
			}
			sb.WriteString(fmt.Sprintf("  %s %s (%d changes, %d authors) [%s]\n",
				riskIcon, hs.File, hs.Changes, hs.Authors, hs.Risk))
		}
		sb.WriteString("\n")
	}

	// Most changed files
	sb.WriteString("MOST CHANGED FILES:\n")
	sb.WriteString(strings.Repeat("-", 40) + "\n")
	for i, fc := range changes.FileChanges {
		if i >= 15 {
			sb.WriteString(fmt.Sprintf("  ... and %d more files\n", len(changes.FileChanges)-15))
			break
		}
		sb.WriteString(fmt.Sprintf("  %d changes: %s\n", fc.Changes, fc.File))
	}
	sb.WriteString("\n")

	// Recent commits
	sb.WriteString("RECENT COMMITS:\n")
	sb.WriteString(strings.Repeat("-", 40) + "\n")
	for i, commit := range changes.Commits {
		if i >= 10 {
			sb.WriteString(fmt.Sprintf("  ... and %d more commits\n", len(changes.Commits)-10))
			break
		}
		sb.WriteString(fmt.Sprintf("  %s %s\n", commit.ShortHash, commit.Subject))
		sb.WriteString(fmt.Sprintf("    by %s, %s\n", commit.Author, humanizeAge(time.Since(commit.Date))))
	}

	return sb.String()
}
