// Package search provides intelligent code search with semantic context.
// It helps AI agents quickly locate relevant code across large codebases.
package search

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// SearchResult represents a single search match with context.
type SearchResult struct {
	File       string   `json:"file"`
	Line       int      `json:"line"`
	Column     int      `json:"column"`
	Match      string   `json:"match"`
	Context    string   `json:"context"`    // Surrounding function/class
	BeforeCtx  []string `json:"before_ctx"` // Lines before match
	AfterCtx   []string `json:"after_ctx"`  // Lines after match
	Language   string   `json:"language"`
	MatchType  string   `json:"match_type"` // function, class, variable, comment, etc.
	Relevance  float64  `json:"relevance"`
}

// SearchOptions configures search behavior.
type SearchOptions struct {
	Query          string   // The search query (text or regex)
	Path           string   // Root path to search
	Extensions     []string // File extensions to search (empty = all supported)
	IgnorePatterns []string // Patterns to ignore
	CaseSensitive  bool     // Whether search is case-sensitive
	UseRegex       bool     // Treat query as regex
	ContextLines   int      // Number of context lines before/after match
	MaxResults     int      // Maximum results to return (0 = unlimited)
	MatchTypes     []string // Filter by match type (function, class, etc.)
	SemanticSearch bool     // Include semantic context (function/class names)
}

// SearchSummary provides aggregated search statistics.
type SearchSummary struct {
	TotalMatches  int               `json:"total_matches"`
	FileCount     int               `json:"file_count"`
	MatchesByFile map[string]int    `json:"matches_by_file"`
	MatchesByType map[string]int    `json:"matches_by_type"`
	TopFiles      []FileMatchCount  `json:"top_files"`
}

// FileMatchCount tracks matches per file.
type FileMatchCount struct {
	File    string `json:"file"`
	Matches int    `json:"matches"`
}

// DefaultSearchOptions returns sensible defaults.
func DefaultSearchOptions() SearchOptions {
	return SearchOptions{
		Extensions:     []string{".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".pyi"},
		IgnorePatterns: []string{"node_modules", "vendor", ".git", "__pycache__", "dist", "build", ".next"},
		CaseSensitive:  false,
		UseRegex:       false,
		ContextLines:   3,
		MaxResults:     100,
		SemanticSearch: true,
	}
}

// Search performs an intelligent code search across the codebase.
func Search(options SearchOptions) ([]SearchResult, *SearchSummary, error) {
	var results []SearchResult
	summary := &SearchSummary{
		MatchesByFile: make(map[string]int),
		MatchesByType: make(map[string]int),
	}

	// Compile search pattern
	var searchRe *regexp.Regexp
	var err error

	if options.UseRegex {
		if options.CaseSensitive {
			searchRe, err = regexp.Compile(options.Query)
		} else {
			searchRe, err = regexp.Compile("(?i)" + options.Query)
		}
		if err != nil {
			return nil, nil, err
		}
	} else {
		escaped := regexp.QuoteMeta(options.Query)
		if options.CaseSensitive {
			searchRe, err = regexp.Compile(escaped)
		} else {
			searchRe, err = regexp.Compile("(?i)" + escaped)
		}
		if err != nil {
			return nil, nil, err
		}
	}

	// Walk the directory tree
	err = filepath.Walk(options.Path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		// Skip directories in ignore list
		if info.IsDir() {
			for _, pattern := range options.IgnorePatterns {
				if matchPattern(info.Name(), pattern) {
					return filepath.SkipDir
				}
			}
			return nil
		}

		// Check file extension
		ext := filepath.Ext(path)
		if len(options.Extensions) > 0 && !contains(options.Extensions, ext) {
			return nil
		}

		// Search the file
		fileResults, err := searchFile(path, searchRe, options)
		if err != nil {
			return nil // Skip unreadable files
		}

		if len(fileResults) > 0 {
			results = append(results, fileResults...)
			relPath, _ := filepath.Rel(options.Path, path)
			summary.MatchesByFile[relPath] = len(fileResults)
			summary.FileCount++
			for _, r := range fileResults {
				summary.MatchesByType[r.MatchType]++
			}
		}

		// Check result limit
		if options.MaxResults > 0 && len(results) >= options.MaxResults {
			return filepath.SkipAll
		}

		return nil
	})

	if err != nil && err != filepath.SkipAll {
		return nil, nil, err
	}

	// Sort results by relevance
	sort.Slice(results, func(i, j int) bool {
		return results[i].Relevance > results[j].Relevance
	})

	// Limit results
	if options.MaxResults > 0 && len(results) > options.MaxResults {
		results = results[:options.MaxResults]
	}

	// Calculate summary
	summary.TotalMatches = len(results)

	// Get top files
	var fileCounts []FileMatchCount
	for file, count := range summary.MatchesByFile {
		fileCounts = append(fileCounts, FileMatchCount{File: file, Matches: count})
	}
	sort.Slice(fileCounts, func(i, j int) bool {
		return fileCounts[i].Matches > fileCounts[j].Matches
	})
	if len(fileCounts) > 10 {
		fileCounts = fileCounts[:10]
	}
	summary.TopFiles = fileCounts

	return results, summary, nil
}

// searchFile searches a single file for matches.
func searchFile(path string, pattern *regexp.Regexp, options SearchOptions) ([]SearchResult, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var results []SearchResult
	var lines []string

	// Read all lines
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Detect language
	lang := detectLanguage(path)

	// Search for matches
	for i, line := range lines {
		matches := pattern.FindAllStringIndex(line, -1)
		if len(matches) == 0 {
			continue
		}

		for _, match := range matches {
			result := SearchResult{
				File:     path,
				Line:     i + 1,
				Column:   match[0] + 1,
				Match:    line[match[0]:match[1]],
				Language: lang,
			}

			// Get context lines
			result.BeforeCtx = getContextLines(lines, i, options.ContextLines, true)
			result.AfterCtx = getContextLines(lines, i, options.ContextLines, false)

			// Determine match type and context
			result.MatchType = detectMatchType(lines, i, lang)

			if options.SemanticSearch {
				result.Context = findSemanticContext(lines, i, lang)
			}

			// Calculate relevance score
			result.Relevance = calculateRelevance(result, options)

			// Filter by match type if specified
			if len(options.MatchTypes) > 0 && !contains(options.MatchTypes, result.MatchType) {
				continue
			}

			results = append(results, result)
		}
	}

	return results, nil
}

// getContextLines retrieves lines before or after the match.
func getContextLines(lines []string, currentIdx, count int, before bool) []string {
	var ctx []string

	if before {
		start := currentIdx - count
		if start < 0 {
			start = 0
		}
		for i := start; i < currentIdx; i++ {
			ctx = append(ctx, lines[i])
		}
	} else {
		end := currentIdx + count + 1
		if end > len(lines) {
			end = len(lines)
		}
		for i := currentIdx + 1; i < end; i++ {
			ctx = append(ctx, lines[i])
		}
	}

	return ctx
}

// detectMatchType determines what kind of code element contains the match.
func detectMatchType(lines []string, lineIdx int, lang string) string {
	line := lines[lineIdx]
	trimmed := strings.TrimSpace(line)

	// Check for comments
	if isComment(trimmed, lang) {
		return "comment"
	}

	// Check for strings
	if isInString(line, lang) {
		return "string"
	}

	// Check for function/method definition
	if isFunctionDefinition(line, lang) {
		return "function"
	}

	// Check for class/type definition
	if isTypeDefinition(line, lang) {
		return "type"
	}

	// Check for import statement
	if isImport(line, lang) {
		return "import"
	}

	// Check for variable/constant definition
	if isVariableDefinition(line, lang) {
		return "variable"
	}

	return "code"
}

// isComment checks if a line is a comment.
func isComment(line, lang string) bool {
	switch lang {
	case "go", "typescript", "javascript", "java", "c", "cpp":
		return strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*") || strings.HasPrefix(line, "*")
	case "python":
		return strings.HasPrefix(line, "#")
	}
	return false
}

// isInString checks if the line appears to be inside a string literal.
func isInString(line, lang string) bool {
	// Simple heuristic: count quotes
	dQuotes := strings.Count(line, "\"") - strings.Count(line, "\\\"")
	sQuotes := strings.Count(line, "'") - strings.Count(line, "\\'")
	return dQuotes%2 != 0 || sQuotes%2 != 0
}

// isFunctionDefinition checks if a line defines a function.
func isFunctionDefinition(line, lang string) bool {
	trimmed := strings.TrimSpace(line)
	switch lang {
	case "go":
		return strings.HasPrefix(trimmed, "func ")
	case "typescript", "javascript":
		return strings.Contains(trimmed, "function ") ||
			regexp.MustCompile(`^\s*(async\s+)?(\w+)\s*\(`).MatchString(line) ||
			strings.Contains(trimmed, "=>")
	case "python":
		return strings.HasPrefix(trimmed, "def ") || strings.HasPrefix(trimmed, "async def ")
	case "java":
		return regexp.MustCompile(`(public|private|protected|static|\s)+[\w<>\[\]]+\s+\w+\s*\(`).MatchString(line)
	}
	return false
}

// isTypeDefinition checks if a line defines a type/class.
func isTypeDefinition(line, lang string) bool {
	trimmed := strings.TrimSpace(line)
	switch lang {
	case "go":
		return strings.HasPrefix(trimmed, "type ")
	case "typescript":
		return strings.HasPrefix(trimmed, "interface ") ||
			strings.HasPrefix(trimmed, "type ") ||
			strings.HasPrefix(trimmed, "class ") ||
			strings.HasPrefix(trimmed, "export interface ") ||
			strings.HasPrefix(trimmed, "export type ") ||
			strings.HasPrefix(trimmed, "export class ")
	case "javascript":
		return strings.HasPrefix(trimmed, "class ") || strings.HasPrefix(trimmed, "export class ")
	case "python":
		return strings.HasPrefix(trimmed, "class ")
	case "java":
		return strings.Contains(trimmed, "class ") || strings.Contains(trimmed, "interface ")
	}
	return false
}

// isImport checks if a line is an import statement.
func isImport(line, lang string) bool {
	trimmed := strings.TrimSpace(line)
	switch lang {
	case "go":
		return strings.HasPrefix(trimmed, "import ")
	case "typescript", "javascript":
		return strings.HasPrefix(trimmed, "import ") || strings.HasPrefix(trimmed, "require(")
	case "python":
		return strings.HasPrefix(trimmed, "import ") || strings.HasPrefix(trimmed, "from ")
	case "java":
		return strings.HasPrefix(trimmed, "import ")
	}
	return false
}

// isVariableDefinition checks if a line defines a variable.
func isVariableDefinition(line, lang string) bool {
	trimmed := strings.TrimSpace(line)
	switch lang {
	case "go":
		return strings.HasPrefix(trimmed, "var ") || strings.HasPrefix(trimmed, "const ") || strings.Contains(trimmed, ":=")
	case "typescript", "javascript":
		return strings.HasPrefix(trimmed, "const ") || strings.HasPrefix(trimmed, "let ") || strings.HasPrefix(trimmed, "var ")
	case "python":
		return regexp.MustCompile(`^\s*\w+\s*=`).MatchString(line) && !strings.Contains(line, "==")
	}
	return false
}

// findSemanticContext finds the enclosing function/class name.
func findSemanticContext(lines []string, lineIdx int, lang string) string {
	// Search backwards for function/class definition
	for i := lineIdx; i >= 0; i-- {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		switch lang {
		case "go":
			if strings.HasPrefix(trimmed, "func ") {
				// Extract function name
				re := regexp.MustCompile(`func\s+(?:\([^)]+\)\s+)?(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "func " + matches[1]
				}
			}
			if strings.HasPrefix(trimmed, "type ") && strings.Contains(line, "struct") {
				re := regexp.MustCompile(`type\s+(\w+)\s+struct`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "type " + matches[1]
				}
			}
		case "typescript", "javascript":
			if strings.Contains(line, "function ") {
				re := regexp.MustCompile(`function\s+(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "function " + matches[1]
				}
			}
			if strings.Contains(trimmed, "class ") {
				re := regexp.MustCompile(`class\s+(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "class " + matches[1]
				}
			}
			// Arrow function assignment
			if regexp.MustCompile(`(?:const|let|var)\s+(\w+)\s*=\s*(?:async\s*)?\(`).MatchString(line) {
				re := regexp.MustCompile(`(?:const|let|var)\s+(\w+)\s*=`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "const " + matches[1]
				}
			}
		case "python":
			if strings.HasPrefix(trimmed, "def ") || strings.HasPrefix(trimmed, "async def ") {
				re := regexp.MustCompile(`(?:async\s+)?def\s+(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "def " + matches[1]
				}
			}
			if strings.HasPrefix(trimmed, "class ") {
				re := regexp.MustCompile(`class\s+(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "class " + matches[1]
				}
			}
		}
	}
	return ""
}

// calculateRelevance scores a match based on various factors.
func calculateRelevance(result SearchResult, options SearchOptions) float64 {
	score := 1.0

	// Boost function/class definitions
	switch result.MatchType {
	case "function":
		score *= 2.0
	case "type":
		score *= 1.8
	case "variable":
		score *= 1.3
	case "comment":
		score *= 0.5
	case "string":
		score *= 0.4
	case "import":
		score *= 0.3
	}

	// Boost matches with semantic context
	if result.Context != "" {
		score *= 1.2
	}

	// Exact case match boost
	if options.CaseSensitive && strings.Contains(result.Match, options.Query) {
		score *= 1.1
	}

	return score
}

// detectLanguage determines the programming language from file extension.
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
	case ".java":
		return "java"
	case ".c":
		return "c"
	case ".cpp", ".cc", ".cxx":
		return "cpp"
	case ".rs":
		return "rust"
	case ".rb":
		return "ruby"
	case ".php":
		return "php"
	default:
		return "text"
	}
}

// matchPattern checks if a name matches a glob pattern.
func matchPattern(name, pattern string) bool {
	// Simple pattern matching
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") {
		return strings.Contains(name, pattern[1:len(pattern)-1])
	}
	if strings.HasPrefix(pattern, "*") {
		return strings.HasSuffix(name, pattern[1:])
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(name, pattern[:len(pattern)-1])
	}
	return name == pattern
}

// contains checks if a slice contains a string.
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// SearchDefinition searches for definitions of a symbol.
func SearchDefinition(symbol string, options SearchOptions) ([]SearchResult, error) {
	options.MatchTypes = []string{"function", "type", "variable"}
	results, _, err := Search(options)
	if err != nil {
		return nil, err
	}

	// Filter to only include actual definitions (not usages)
	var definitions []SearchResult
	for _, r := range results {
		line := r.Match
		if isDefinition(line, symbol, r.Language) {
			definitions = append(definitions, r)
		}
	}

	return definitions, nil
}

// isDefinition checks if a match represents a symbol definition.
func isDefinition(line, symbol, lang string) bool {
	trimmed := strings.TrimSpace(line)

	switch lang {
	case "go":
		// func Foo, type Foo, var foo, const foo
		return strings.HasPrefix(trimmed, "func "+symbol) ||
			strings.HasPrefix(trimmed, "func (") && strings.Contains(line, ") "+symbol+"(") ||
			strings.HasPrefix(trimmed, "type "+symbol) ||
			strings.HasPrefix(trimmed, "var "+symbol) ||
			strings.HasPrefix(trimmed, "const "+symbol) ||
			strings.Contains(trimmed, symbol+" :=")
	case "typescript", "javascript":
		return strings.Contains(trimmed, "function "+symbol) ||
			strings.HasPrefix(trimmed, "const "+symbol) ||
			strings.HasPrefix(trimmed, "let "+symbol) ||
			strings.HasPrefix(trimmed, "var "+symbol) ||
			strings.HasPrefix(trimmed, "class "+symbol) ||
			strings.HasPrefix(trimmed, "interface "+symbol) ||
			strings.HasPrefix(trimmed, "type "+symbol)
	case "python":
		return strings.HasPrefix(trimmed, "def "+symbol) ||
			strings.HasPrefix(trimmed, "class "+symbol) ||
			regexp.MustCompile(`^`+symbol+`\s*=`).MatchString(trimmed)
	}

	return false
}

// SearchReferences searches for usages/references of a symbol.
func SearchReferences(symbol string, options SearchOptions) ([]SearchResult, *SearchSummary, error) {
	options.Query = symbol
	results, summary, err := Search(options)
	if err != nil {
		return nil, nil, err
	}

	// Filter out definitions to get only usages
	var references []SearchResult
	for _, r := range results {
		if !isDefinition(r.Match, symbol, r.Language) {
			references = append(references, r)
		}
	}

	// Update summary
	summary.TotalMatches = len(references)
	return references, summary, nil
}

// FormatSearchResults formats results for display.
func FormatSearchResults(results []SearchResult, options SearchOptions) string {
	var sb strings.Builder

	sb.WriteString("SEARCH RESULTS\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n")
	sb.WriteString("Query: " + options.Query + "\n")
	sb.WriteString("Total matches: " + formatInt(len(results)) + "\n\n")

	currentFile := ""
	for _, r := range results {
		// File header
		relPath, _ := filepath.Rel(options.Path, r.File)
		if relPath == "" {
			relPath = r.File
		}
		if relPath != currentFile {
			if currentFile != "" {
				sb.WriteString("\n")
			}
			sb.WriteString("FILE: " + relPath + " (" + r.Language + ")\n")
			sb.WriteString(strings.Repeat("-", 60) + "\n")
			currentFile = relPath
		}

		// Match info
		sb.WriteString("  Line " + formatInt(r.Line))
		if r.Context != "" {
			sb.WriteString(" [" + r.Context + "]")
		}
		sb.WriteString(" (" + r.MatchType + ")\n")

		// Context before
		for _, line := range r.BeforeCtx {
			sb.WriteString("    " + line + "\n")
		}

		// Match line (highlighted)
		sb.WriteString("  → " + strings.TrimSpace(r.Match) + "\n")

		// Context after
		for _, line := range r.AfterCtx {
			sb.WriteString("    " + line + "\n")
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func formatInt(n int) string {
	return fmt.Sprintf("%d", n)
}

// FormatSummary formats search summary for display.
func FormatSummary(summary *SearchSummary) string {
	var sb strings.Builder

	sb.WriteString("SEARCH SUMMARY\n")
	sb.WriteString(strings.Repeat("=", 60) + "\n")
	sb.WriteString("Total matches: " + formatInt(summary.TotalMatches) + "\n")
	sb.WriteString("Files with matches: " + formatInt(summary.FileCount) + "\n\n")

	if len(summary.MatchesByType) > 0 {
		sb.WriteString("Matches by type:\n")
		for matchType, count := range summary.MatchesByType {
			sb.WriteString("  • " + matchType + ": " + formatInt(count) + "\n")
		}
		sb.WriteString("\n")
	}

	if len(summary.TopFiles) > 0 {
		sb.WriteString("Top files:\n")
		for _, fc := range summary.TopFiles {
			sb.WriteString("  • " + fc.File + ": " + formatInt(fc.Matches) + " matches\n")
		}
	}

	return sb.String()
}
