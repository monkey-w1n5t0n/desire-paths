// Package diff provides intelligent diff generation for code changes.
// It produces structured, semantic-aware diffs that help AI agents
// understand the impact of their changes.
package diff

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Change represents a single code change
type Change struct {
	File        string     `json:"file"`
	Type        ChangeType `json:"type"`
	OldLines    []string   `json:"old_lines,omitempty"`
	NewLines    []string   `json:"new_lines,omitempty"`
	StartLine   int        `json:"start_line"`
	EndLine     int        `json:"end_line"`
	Context     string     `json:"context,omitempty"`     // Surrounding function/class name
	Description string     `json:"description,omitempty"` // AI-generated description
}

// ChangeType categorizes the type of change
type ChangeType string

const (
	ChangeTypeAdded    ChangeType = "added"
	ChangeTypeRemoved  ChangeType = "removed"
	ChangeTypeModified ChangeType = "modified"
)

// FileDiff represents all changes in a single file
type FileDiff struct {
	Path       string   `json:"path"`
	Language   string   `json:"language"`
	Changes    []Change `json:"changes"`
	LinesAdded int      `json:"lines_added"`
	LinesRemoved int    `json:"lines_removed"`
	IsNew      bool     `json:"is_new"`
	IsDeleted  bool     `json:"is_deleted"`
}

// DiffResult contains all diffs from a comparison
type DiffResult struct {
	Files        []FileDiff `json:"files"`
	TotalAdded   int        `json:"total_added"`
	TotalRemoved int        `json:"total_removed"`
	Summary      string     `json:"summary"`
}

// DiffOptions configures diff generation
type DiffOptions struct {
	// ContextLines is the number of surrounding lines to include
	ContextLines int
	// IncludeUnchanged includes files with no changes
	IncludeUnchanged bool
	// SemanticContext tries to identify the function/class containing changes
	SemanticContext bool
}

// DefaultDiffOptions returns sensible defaults
func DefaultDiffOptions() DiffOptions {
	return DiffOptions{
		ContextLines:     3,
		IncludeUnchanged: false,
		SemanticContext:  true,
	}
}

// GenerateGitDiff generates a structured diff from git
func GenerateGitDiff(repoPath string, options DiffOptions) (*DiffResult, error) {
	// Get the git diff output
	cmd := exec.Command("git", "-C", repoPath, "diff", "--unified="+strconv.Itoa(options.ContextLines))
	output, err := cmd.Output()
	if err != nil {
		// Check if we're not in a git repo
		if strings.Contains(err.Error(), "fatal:") {
			return nil, fmt.Errorf("not a git repository: %s", repoPath)
		}
		return nil, fmt.Errorf("failed to run git diff: %w", err)
	}

	return parseDiff(string(output), options)
}

// GenerateGitDiffStaged generates a structured diff for staged changes
func GenerateGitDiffStaged(repoPath string, options DiffOptions) (*DiffResult, error) {
	cmd := exec.Command("git", "-C", repoPath, "diff", "--cached", "--unified="+strconv.Itoa(options.ContextLines))
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run git diff --cached: %w", err)
	}

	return parseDiff(string(output), options)
}

// GenerateGitDiffCommit generates a diff between two commits
func GenerateGitDiffCommit(repoPath, commit1, commit2 string, options DiffOptions) (*DiffResult, error) {
	cmd := exec.Command("git", "-C", repoPath, "diff", commit1, commit2, "--unified="+strconv.Itoa(options.ContextLines))
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run git diff between commits: %w", err)
	}

	return parseDiff(string(output), options)
}

// GenerateFileDiff generates a diff between two files
func GenerateFileDiff(file1, file2 string, options DiffOptions) (*DiffResult, error) {
	// Check that files exist
	if _, err := os.Stat(file1); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to access %s: %w", file1, err)
	}

	if _, err := os.Stat(file2); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to access %s: %w", file2, err)
	}

	// Use diff command to generate unified diff
	cmd := exec.Command("diff", "-u", file1, file2)
	output, _ := cmd.Output() // diff returns non-zero if files differ

	return parseDiff(string(output), options)
}

// parseDiff parses unified diff output into structured format
func parseDiff(diffOutput string, options DiffOptions) (*DiffResult, error) {
	result := &DiffResult{
		Files: []FileDiff{},
	}

	if strings.TrimSpace(diffOutput) == "" {
		result.Summary = "No changes detected"
		return result, nil
	}

	lines := strings.Split(diffOutput, "\n")
	var currentFile *FileDiff
	var currentHunk *hunkState

	// Patterns for parsing
	diffFilePattern := regexp.MustCompile(`^diff --git a/(.+) b/(.+)$`)
	newFilePattern := regexp.MustCompile(`^--- /dev/null$`)
	oldFilePattern := regexp.MustCompile(`^\+\+\+ /dev/null$`)
	hunkPattern := regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@(.*)$`)

	for _, line := range lines {
		// New file diff starts
		if matches := diffFilePattern.FindStringSubmatch(line); matches != nil {
			// Save previous file
			if currentFile != nil {
				if currentHunk != nil {
					finishHunk(currentFile, currentHunk, options)
				}
				result.Files = append(result.Files, *currentFile)
				result.TotalAdded += currentFile.LinesAdded
				result.TotalRemoved += currentFile.LinesRemoved
			}

			currentFile = &FileDiff{
				Path:     matches[2],
				Language: detectLanguage(matches[2]),
				Changes:  []Change{},
			}
			currentHunk = nil
			continue
		}

		if currentFile == nil {
			continue
		}

		// Check for new/deleted file markers
		if newFilePattern.MatchString(line) {
			currentFile.IsNew = true
			continue
		}
		if oldFilePattern.MatchString(line) {
			currentFile.IsDeleted = true
			continue
		}

		// Skip other header lines
		if strings.HasPrefix(line, "---") || strings.HasPrefix(line, "+++") ||
			strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "Binary files") {
			continue
		}

		// New hunk starts
		if matches := hunkPattern.FindStringSubmatch(line); matches != nil {
			// Save previous hunk
			if currentHunk != nil {
				finishHunk(currentFile, currentHunk, options)
			}

			oldStart, _ := strconv.Atoi(matches[1])
			newStart, _ := strconv.Atoi(matches[2])
			funcContext := strings.TrimSpace(matches[3])

			currentHunk = &hunkState{
				oldStart:    oldStart,
				newStart:    newStart,
				oldLine:     oldStart,
				newLine:     newStart,
				funcContext: funcContext,
			}
			continue
		}

		// Process diff lines
		if currentHunk == nil {
			continue
		}

		if strings.HasPrefix(line, "+") {
			// Added line
			currentHunk.addedLines = append(currentHunk.addedLines, strings.TrimPrefix(line, "+"))
			currentHunk.newLine++
			currentFile.LinesAdded++
		} else if strings.HasPrefix(line, "-") {
			// Removed line
			currentHunk.removedLines = append(currentHunk.removedLines, strings.TrimPrefix(line, "-"))
			currentHunk.oldLine++
			currentFile.LinesRemoved++
		} else if strings.HasPrefix(line, " ") {
			// Context line - finish any pending change
			if len(currentHunk.addedLines) > 0 || len(currentHunk.removedLines) > 0 {
				saveChange(currentFile, currentHunk, options)
				currentHunk.addedLines = nil
				currentHunk.removedLines = nil
			}
			currentHunk.oldLine++
			currentHunk.newLine++
		}
	}

	// Save last file
	if currentFile != nil {
		if currentHunk != nil {
			finishHunk(currentFile, currentHunk, options)
		}
		result.Files = append(result.Files, *currentFile)
		result.TotalAdded += currentFile.LinesAdded
		result.TotalRemoved += currentFile.LinesRemoved
	}

	// Generate summary
	result.Summary = generateSummary(result)

	return result, nil
}

type hunkState struct {
	oldStart     int
	newStart     int
	oldLine      int
	newLine      int
	funcContext  string
	addedLines   []string
	removedLines []string
	changeStart  int
}

func finishHunk(file *FileDiff, hunk *hunkState, options DiffOptions) {
	if len(hunk.addedLines) > 0 || len(hunk.removedLines) > 0 {
		saveChange(file, hunk, options)
	}
}

func saveChange(file *FileDiff, hunk *hunkState, options DiffOptions) {
	change := Change{
		File:      file.Path,
		OldLines:  hunk.removedLines,
		NewLines:  hunk.addedLines,
		StartLine: hunk.newLine - len(hunk.addedLines),
		EndLine:   hunk.newLine - 1,
	}

	// Determine change type
	if len(hunk.removedLines) == 0 {
		change.Type = ChangeTypeAdded
	} else if len(hunk.addedLines) == 0 {
		change.Type = ChangeTypeRemoved
	} else {
		change.Type = ChangeTypeModified
	}

	// Add semantic context
	if options.SemanticContext && hunk.funcContext != "" {
		change.Context = hunk.funcContext
	}

	// Generate description
	change.Description = describeChange(change)

	file.Changes = append(file.Changes, change)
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
	case ".rs":
		return "rust"
	case ".java":
		return "java"
	case ".c", ".h":
		return "c"
	case ".cpp", ".hpp", ".cc":
		return "cpp"
	case ".rb":
		return "ruby"
	case ".php":
		return "php"
	case ".md":
		return "markdown"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	default:
		return "text"
	}
}

func describeChange(change Change) string {
	switch change.Type {
	case ChangeTypeAdded:
		if len(change.NewLines) == 1 {
			return fmt.Sprintf("Added 1 line")
		}
		return fmt.Sprintf("Added %d lines", len(change.NewLines))
	case ChangeTypeRemoved:
		if len(change.OldLines) == 1 {
			return fmt.Sprintf("Removed 1 line")
		}
		return fmt.Sprintf("Removed %d lines", len(change.OldLines))
	case ChangeTypeModified:
		return fmt.Sprintf("Modified: -%d/+%d lines", len(change.OldLines), len(change.NewLines))
	}
	return ""
}

func generateSummary(result *DiffResult) string {
	if len(result.Files) == 0 {
		return "No changes detected"
	}

	var parts []string

	// Count file types
	newFiles := 0
	modifiedFiles := 0
	deletedFiles := 0
	for _, f := range result.Files {
		if f.IsNew {
			newFiles++
		} else if f.IsDeleted {
			deletedFiles++
		} else {
			modifiedFiles++
		}
	}

	if newFiles > 0 {
		parts = append(parts, fmt.Sprintf("%d new file(s)", newFiles))
	}
	if modifiedFiles > 0 {
		parts = append(parts, fmt.Sprintf("%d modified file(s)", modifiedFiles))
	}
	if deletedFiles > 0 {
		parts = append(parts, fmt.Sprintf("%d deleted file(s)", deletedFiles))
	}

	parts = append(parts, fmt.Sprintf("+%d/-%d lines", result.TotalAdded, result.TotalRemoved))

	return strings.Join(parts, ", ")
}

// ImpactAnalysis analyzes the impact of changes
type ImpactAnalysis struct {
	AffectedFunctions []string `json:"affected_functions"`
	AffectedTypes     []string `json:"affected_types"`
	AffectedFiles     []string `json:"affected_files"`
	RiskLevel         string   `json:"risk_level"` // low, medium, high
	Notes             []string `json:"notes"`
}

// AnalyzeImpact analyzes the impact of changes in a diff
func AnalyzeImpact(result *DiffResult) *ImpactAnalysis {
	analysis := &ImpactAnalysis{
		AffectedFunctions: []string{},
		AffectedTypes:     []string{},
		AffectedFiles:     []string{},
		Notes:             []string{},
	}

	for _, file := range result.Files {
		analysis.AffectedFiles = append(analysis.AffectedFiles, file.Path)

		// Check for high-impact changes
		if strings.Contains(file.Path, "main") || strings.Contains(file.Path, "config") {
			analysis.Notes = append(analysis.Notes, fmt.Sprintf("Changes to critical file: %s", file.Path))
		}

		// Extract affected functions from context
		for _, change := range file.Changes {
			if change.Context != "" {
				analysis.AffectedFunctions = append(analysis.AffectedFunctions, change.Context)
			}
		}

		// Check for large changes
		if file.LinesAdded > 100 || file.LinesRemoved > 100 {
			analysis.Notes = append(analysis.Notes,
				fmt.Sprintf("Large change in %s: +%d/-%d lines", file.Path, file.LinesAdded, file.LinesRemoved))
		}
	}

	// Determine risk level
	if len(result.Files) > 10 || result.TotalAdded+result.TotalRemoved > 500 {
		analysis.RiskLevel = "high"
	} else if len(result.Files) > 5 || result.TotalAdded+result.TotalRemoved > 200 {
		analysis.RiskLevel = "medium"
	} else {
		analysis.RiskLevel = "low"
	}

	return analysis
}

// FormatDiffText formats a diff result as human-readable text
func FormatDiffText(result *DiffResult) string {
	var sb strings.Builder

	sb.WriteString("DIFF SUMMARY\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n")
	sb.WriteString(result.Summary + "\n\n")

	for _, file := range result.Files {
		// File header
		status := ""
		if file.IsNew {
			status = " [NEW]"
		} else if file.IsDeleted {
			status = " [DELETED]"
		}

		sb.WriteString(fmt.Sprintf("FILE: %s%s\n", file.Path, status))
		sb.WriteString(fmt.Sprintf("Language: %s | Changes: +%d/-%d lines\n",
			file.Language, file.LinesAdded, file.LinesRemoved))
		sb.WriteString(strings.Repeat("-", 60) + "\n")

		for i, change := range file.Changes {
			if change.Context != "" {
				sb.WriteString(fmt.Sprintf("  Context: %s\n", change.Context))
			}
			sb.WriteString(fmt.Sprintf("  Change #%d (%s) at line %d:\n",
				i+1, change.Type, change.StartLine))

			if len(change.OldLines) > 0 {
				for _, line := range change.OldLines {
					sb.WriteString(fmt.Sprintf("    - %s\n", line))
				}
			}
			if len(change.NewLines) > 0 {
				for _, line := range change.NewLines {
					sb.WriteString(fmt.Sprintf("    + %s\n", line))
				}
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// GetChangedFunctions extracts a list of functions that were modified
func GetChangedFunctions(repoPath string) ([]string, error) {
	result, err := GenerateGitDiff(repoPath, DefaultDiffOptions())
	if err != nil {
		return nil, err
	}

	functions := make(map[string]bool)
	for _, file := range result.Files {
		for _, change := range file.Changes {
			if change.Context != "" {
				functions[change.Context] = true
			}
		}
	}

	var list []string
	for f := range functions {
		list = append(list, f)
	}
	return list, nil
}

// WatchForChanges sets up a watcher for file changes (simplified polling)
func WatchForChanges(path string, callback func([]string)) error {
	// Get initial file states
	files := make(map[string]int64)

	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			files[p] = info.ModTime().UnixNano()
		}
		return nil
	})
	if err != nil {
		return err
	}

	// Check for changes
	var changedFiles []string

	err = filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}

		oldTime, exists := files[p]
		if !exists || info.ModTime().UnixNano() != oldTime {
			changedFiles = append(changedFiles, p)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if len(changedFiles) > 0 {
		callback(changedFiles)
	}

	return nil
}

// ReadFileAtLine reads specific lines from a file
func ReadFileAtLine(filePath string, startLine, numLines int) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		if lineNum >= startLine && lineNum < startLine+numLines {
			lines = append(lines, scanner.Text())
		}
		if lineNum >= startLine+numLines {
			break
		}
	}

	return lines, scanner.Err()
}
