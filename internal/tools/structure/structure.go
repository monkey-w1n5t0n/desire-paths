// Package structure provides project structure visualization tools.
// It helps AI agents quickly understand codebase organization by
// generating concise, token-efficient representations.
package structure

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// TreeNode represents a node in the project tree
type TreeNode struct {
	Name       string      `json:"name"`
	Path       string      `json:"path"`
	IsDir      bool        `json:"is_dir"`
	Size       int64       `json:"size,omitempty"`
	FileCount  int         `json:"file_count,omitempty"`
	LineCount  int         `json:"line_count,omitempty"`
	Children   []*TreeNode `json:"children,omitempty"`
	Language   string      `json:"language,omitempty"`
	EntryPoint bool        `json:"entry_point,omitempty"`
}

// TreeOptions configures tree generation
type TreeOptions struct {
	// MaxDepth limits how deep to traverse (0 = unlimited)
	MaxDepth int
	// ShowHidden includes hidden files and directories
	ShowHidden bool
	// IgnorePatterns are glob patterns to exclude
	IgnorePatterns []string
	// IncludeMetrics adds line counts and sizes
	IncludeMetrics bool
	// OnlyDirs shows only directories
	OnlyDirs bool
	// Extensions filters by file extension
	Extensions []string
}

// DefaultTreeOptions returns sensible defaults
func DefaultTreeOptions() TreeOptions {
	return TreeOptions{
		MaxDepth:       0,
		ShowHidden:     false,
		IgnorePatterns: []string{"node_modules", "vendor", ".git", "__pycache__", "*.pyc", ".DS_Store"},
		IncludeMetrics: true,
		OnlyDirs:       false,
		Extensions:     nil,
	}
}

// GenerateTree builds a tree structure from the given path
func GenerateTree(rootPath string, options TreeOptions) (*TreeNode, error) {
	absPath, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat path: %w", err)
	}

	if !info.IsDir() {
		return buildFileNode(absPath, info, options)
	}

	return buildDirNode(absPath, info, 0, options)
}

func buildFileNode(path string, info os.FileInfo, options TreeOptions) (*TreeNode, error) {
	node := &TreeNode{
		Name:     info.Name(),
		Path:     path,
		IsDir:    false,
		Size:     info.Size(),
		Language: detectLanguage(path),
	}

	// Check if it's an entry point
	name := strings.ToLower(info.Name())
	if name == "main.go" || name == "main.py" || name == "index.ts" || name == "index.js" ||
		name == "app.ts" || name == "app.js" || name == "main.rs" || name == "main.c" ||
		name == "main.cpp" || name == "main.java" {
		node.EntryPoint = true
	}

	if options.IncludeMetrics {
		node.LineCount = countLines(path)
	}

	return node, nil
}

func buildDirNode(path string, info os.FileInfo, depth int, options TreeOptions) (*TreeNode, error) {
	node := &TreeNode{
		Name:      info.Name(),
		Path:      path,
		IsDir:     true,
		Children:  []*TreeNode{},
		FileCount: 0,
	}

	// Check depth limit
	if options.MaxDepth > 0 && depth >= options.MaxDepth {
		return node, nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return node, nil // Silently skip unreadable directories
	}

	// Sort entries: directories first, then files
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		entryName := entry.Name()

		// Skip hidden files unless explicitly included
		if !options.ShowHidden && strings.HasPrefix(entryName, ".") {
			continue
		}

		// Check ignore patterns
		if shouldIgnore(entryName, options.IgnorePatterns) {
			continue
		}

		// Filter by extension if specified
		if len(options.Extensions) > 0 && !entry.IsDir() {
			ext := strings.ToLower(filepath.Ext(entryName))
			matched := false
			for _, e := range options.Extensions {
				if ext == e || ext == "."+e {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		// Skip non-directories if OnlyDirs is set
		if options.OnlyDirs && !entry.IsDir() {
			continue
		}

		entryPath := filepath.Join(path, entryName)
		entryInfo, err := entry.Info()
		if err != nil {
			continue
		}

		var child *TreeNode
		if entry.IsDir() {
			child, err = buildDirNode(entryPath, entryInfo, depth+1, options)
		} else {
			child, err = buildFileNode(entryPath, entryInfo, options)
			node.FileCount++
		}

		if err != nil {
			continue
		}

		// Add child's file count to parent
		if child.IsDir {
			node.FileCount += child.FileCount
		}

		node.Children = append(node.Children, child)
	}

	return node, nil
}

func shouldIgnore(name string, patterns []string) bool {
	for _, pattern := range patterns {
		matched, err := filepath.Match(pattern, name)
		if err == nil && matched {
			return true
		}
	}
	return false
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
	case ".cpp", ".hpp", ".cc", ".cxx":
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
	case ".toml":
		return "toml"
	case ".sh", ".bash":
		return "shell"
	case ".sql":
		return "sql"
	case ".html", ".htm":
		return "html"
	case ".css", ".scss", ".sass", ".less":
		return "css"
	default:
		return ""
	}
}

func countLines(path string) int {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	return strings.Count(string(content), "\n") + 1
}

// FormatTree formats a tree node as a text tree
func FormatTree(node *TreeNode, options TreeOptions) string {
	var sb strings.Builder
	formatTreeNode(&sb, node, "", true, options)
	return sb.String()
}

func formatTreeNode(sb *strings.Builder, node *TreeNode, prefix string, isLast bool, options TreeOptions) {
	// Choose connector
	connector := "├─"
	if isLast {
		connector = "└─"
	}

	// Build line
	var line strings.Builder
	if prefix != "" {
		line.WriteString(prefix)
		line.WriteString(connector)
	}

	// Node name with decorations
	line.WriteString(node.Name)

	if node.IsDir {
		line.WriteString("/")
		if options.IncludeMetrics && node.FileCount > 0 {
			line.WriteString(fmt.Sprintf(" (%d files)", node.FileCount))
		}
	} else {
		if node.EntryPoint {
			line.WriteString(" [entry]")
		}
		if options.IncludeMetrics && node.LineCount > 0 {
			line.WriteString(fmt.Sprintf(" (%d lines)", node.LineCount))
		}
	}

	sb.WriteString(line.String())
	sb.WriteString("\n")

	// Process children
	if len(node.Children) == 0 {
		return
	}

	// New prefix for children
	childPrefix := prefix
	if prefix != "" {
		if isLast {
			childPrefix += "   "
		} else {
			childPrefix += "│  "
		}
	}

	for i, child := range node.Children {
		isLastChild := i == len(node.Children)-1
		formatTreeNode(sb, child, childPrefix, isLastChild, options)
	}
}

// FormatCompact generates a compact representation for AI context
func FormatCompact(node *TreeNode) string {
	var sb strings.Builder
	sb.WriteString("PROJECT STRUCTURE\n")
	sb.WriteString(strings.Repeat("=", 40) + "\n\n")

	// Find entry points
	entryPoints := findEntryPoints(node)
	if len(entryPoints) > 0 {
		sb.WriteString("Entry Points:\n")
		for _, ep := range entryPoints {
			relPath, _ := filepath.Rel(node.Path, ep.Path)
			if relPath == "" {
				relPath = ep.Path
			}
			sb.WriteString(fmt.Sprintf("  • %s\n", relPath))
		}
		sb.WriteString("\n")
	}

	// Language breakdown
	langStats := collectLanguageStats(node)
	if len(langStats) > 0 {
		sb.WriteString("Languages:\n")
		for lang, stats := range langStats {
			sb.WriteString(fmt.Sprintf("  • %s: %d files, %d lines\n", lang, stats.Files, stats.Lines))
		}
		sb.WriteString("\n")
	}

	// Key directories
	sb.WriteString("Key Directories:\n")
	formatKeyDirs(&sb, node, "", 0, 2)

	return sb.String()
}

type langStat struct {
	Files int
	Lines int
}

func collectLanguageStats(node *TreeNode) map[string]*langStat {
	stats := make(map[string]*langStat)
	collectLanguageStatsRecursive(node, stats)
	return stats
}

func collectLanguageStatsRecursive(node *TreeNode, stats map[string]*langStat) {
	if !node.IsDir && node.Language != "" {
		if stats[node.Language] == nil {
			stats[node.Language] = &langStat{}
		}
		stats[node.Language].Files++
		stats[node.Language].Lines += node.LineCount
	}

	for _, child := range node.Children {
		collectLanguageStatsRecursive(child, stats)
	}
}

func findEntryPoints(node *TreeNode) []*TreeNode {
	var entryPoints []*TreeNode
	findEntryPointsRecursive(node, &entryPoints)
	return entryPoints
}

func findEntryPointsRecursive(node *TreeNode, entryPoints *[]*TreeNode) {
	if !node.IsDir && node.EntryPoint {
		*entryPoints = append(*entryPoints, node)
	}
	for _, child := range node.Children {
		findEntryPointsRecursive(child, entryPoints)
	}
}

func formatKeyDirs(sb *strings.Builder, node *TreeNode, prefix string, depth int, maxDepth int) {
	if depth > maxDepth {
		return
	}

	for _, child := range node.Children {
		if child.IsDir {
			relPath := child.Name
			if prefix != "" {
				relPath = prefix + "/" + child.Name
			}
			sb.WriteString(fmt.Sprintf("  • %s/ (%d files)\n", relPath, child.FileCount))
			formatKeyDirs(sb, child, relPath, depth+1, maxDepth)
		}
	}
}

// FindByPattern searches for files matching a pattern
func FindByPattern(node *TreeNode, pattern string) []*TreeNode {
	var matches []*TreeNode
	findByPatternRecursive(node, strings.ToLower(pattern), &matches)
	return matches
}

func findByPatternRecursive(node *TreeNode, pattern string, matches *[]*TreeNode) {
	name := strings.ToLower(node.Name)
	if strings.Contains(name, pattern) || matchesGlob(name, pattern) {
		*matches = append(*matches, node)
	}

	for _, child := range node.Children {
		findByPatternRecursive(child, pattern, matches)
	}
}

func matchesGlob(name, pattern string) bool {
	matched, err := filepath.Match(pattern, name)
	return err == nil && matched
}

// GetDirectoryBreakdown provides a summary of directories
func GetDirectoryBreakdown(node *TreeNode) []DirSummary {
	var summaries []DirSummary
	getDirSummaryRecursive(node, &summaries, "", 0)
	return summaries
}

// DirSummary contains summary information about a directory
type DirSummary struct {
	Path      string `json:"path"`
	FileCount int    `json:"file_count"`
	LineCount int    `json:"line_count"`
	Depth     int    `json:"depth"`
}

func getDirSummaryRecursive(node *TreeNode, summaries *[]DirSummary, prefix string, depth int) {
	if !node.IsDir {
		return
	}

	path := node.Name
	if prefix != "" {
		path = prefix + "/" + node.Name
	}

	// Calculate total lines in this directory
	lines := getTotalLines(node)

	*summaries = append(*summaries, DirSummary{
		Path:      path,
		FileCount: node.FileCount,
		LineCount: lines,
		Depth:     depth,
	})

	for _, child := range node.Children {
		if child.IsDir {
			getDirSummaryRecursive(child, summaries, path, depth+1)
		}
	}
}

func getTotalLines(node *TreeNode) int {
	if !node.IsDir {
		return node.LineCount
	}

	total := 0
	for _, child := range node.Children {
		total += getTotalLines(child)
	}
	return total
}

// GetLargestFiles returns the N largest files in the tree
func GetLargestFiles(node *TreeNode, n int) []*TreeNode {
	var files []*TreeNode
	collectFiles(node, &files)

	sort.Slice(files, func(i, j int) bool {
		return files[i].LineCount > files[j].LineCount
	})

	if len(files) > n {
		files = files[:n]
	}
	return files
}

func collectFiles(node *TreeNode, files *[]*TreeNode) {
	if !node.IsDir {
		*files = append(*files, node)
	}
	for _, child := range node.Children {
		collectFiles(child, files)
	}
}
