package analyze

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Result represents an analysis result
type Result struct {
	Type    string
	Message string
	Details []string
}

// DeadCodeFinding represents a potentially unused code element
type DeadCodeFinding struct {
	File     string
	Line     int
	FuncName string
	Type     string // "function" or "variable"
}

// CircularDependency represents a circular import chain
type CircularDependency struct {
	Cycle []string
}

// ComplexityResult represents complexity metrics for a file or directory
type ComplexityResult struct {
	Path         string
	Lines        int
	Functions    int
	MaxNesting   int
	IsOverLimit  bool
	Threshold    int
}

// PatternMatch represents a code pattern match
type PatternMatch struct {
	File    string
	Line    int
	Match   string
	Context string
}

// StatsResult represents codebase statistics
type StatsResult struct {
	LanguageStats map[string]*LanguageStat
	TotalLines    int
	TotalFiles    int
	AverageSize   int
	LargestFiles  []FileSize
}

// LanguageStat represents statistics for a single language
type LanguageStat struct {
	Lines int
	Files int
}

// FileSize represents file size information
type FileSize struct {
	Path  string
	Lines int
}

// FindDeadCode searches for potentially unused code in Go files
func FindDeadCode(rootPath string) ([]DeadCodeFinding, error) {
	findings := []DeadCodeFinding{}

	// Map to track all function definitions and their calls
	functionDefs := make(map[string][]DeadCodeFinding)
	functionCalls := make(map[string]bool)

	// Walk the directory tree
	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip non-Go files and test files
		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		lineNum := 0

		// Regex patterns
		funcDefPattern := regexp.MustCompile(`^\s*func\s+([a-z][a-zA-Z0-9_]*)\s*\(`)
		funcCallPattern := regexp.MustCompile(`\b([a-z][a-zA-Z0-9_]*)\s*\(`)

		for scanner.Scan() {
			lineNum++
			line := scanner.Text()

			// Find function definitions (lowercase start = unexported)
			if matches := funcDefPattern.FindStringSubmatch(line); matches != nil {
				funcName := matches[1]
				finding := DeadCodeFinding{
					File:     path,
					Line:     lineNum,
					FuncName: funcName,
					Type:     "function",
				}
				functionDefs[funcName] = append(functionDefs[funcName], finding)
			}

			// Find function calls
			if matches := funcCallPattern.FindAllStringSubmatch(line, -1); matches != nil {
				for _, match := range matches {
					funcName := match[1]
					functionCalls[funcName] = true
				}
			}
		}

		return scanner.Err()
	})

	if err != nil {
		return nil, err
	}

	// Find functions that are defined but never called
	for funcName, defs := range functionDefs {
		if !functionCalls[funcName] {
			findings = append(findings, defs...)
		}
	}

	// Sort findings by file and line
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].File == findings[j].File {
			return findings[i].Line < findings[j].Line
		}
		return findings[i].File < findings[j].File
	})

	return findings, nil
}

// FindCircularDependencies detects circular imports in Go packages
func FindCircularDependencies(rootPath string) ([]CircularDependency, error) {
	// Build import graph
	imports := make(map[string][]string)
	packagePaths := make(map[string]bool)

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		// Get package path
		dir := filepath.Dir(path)
		relDir, err := filepath.Rel(rootPath, dir)
		if err != nil {
			return err
		}

		packagePaths[relDir] = true

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		importPattern := regexp.MustCompile(`^\s*import\s+\(\s*$`)
		singleImportPattern := regexp.MustCompile(`^\s*import\s+"([^"]+)"\s*$`)
		importLinePattern := regexp.MustCompile(`^\s*"([^"]+)"\s*$`)

		inImportBlock := false

		for scanner.Scan() {
			line := scanner.Text()

			// Check for import block start
			if importPattern.MatchString(line) {
				inImportBlock = true
				continue
			}

			// Check for import block end
			if inImportBlock && strings.TrimSpace(line) == ")" {
				inImportBlock = false
				continue
			}

			// Single line import
			if matches := singleImportPattern.FindStringSubmatch(line); matches != nil {
				importPath := matches[1]
				if strings.Contains(importPath, "/") {
					imports[relDir] = append(imports[relDir], importPath)
				}
			}

			// Multi-line import block
			if inImportBlock {
				if matches := importLinePattern.FindStringSubmatch(line); matches != nil {
					importPath := matches[1]
					if strings.Contains(importPath, "/") {
						imports[relDir] = append(imports[relDir], importPath)
					}
				}
			}
		}

		return scanner.Err()
	})

	if err != nil {
		return nil, err
	}

	// Find cycles using DFS
	cycles := []CircularDependency{}
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var dfs func(pkg string, path []string) bool
	dfs = func(pkg string, path []string) bool {
		visited[pkg] = true
		recStack[pkg] = true
		path = append(path, pkg)

		for _, imp := range imports[pkg] {
			// Check if this is a local import
			if !packagePaths[imp] {
				continue
			}

			if !visited[imp] {
				if dfs(imp, path) {
					return true
				}
			} else if recStack[imp] {
				// Found a cycle
				cycleStart := -1
				for i, p := range path {
					if p == imp {
						cycleStart = i
						break
					}
				}
				if cycleStart >= 0 {
					cycle := append([]string{}, path[cycleStart:]...)
					cycle = append(cycle, imp)
					cycles = append(cycles, CircularDependency{Cycle: cycle})
				}
				return true
			}
		}

		recStack[pkg] = false
		return false
	}

	for pkg := range packagePaths {
		if !visited[pkg] {
			dfs(pkg, []string{})
		}
	}

	return cycles, nil
}

// AnalyzeComplexity calculates complexity metrics for files
func AnalyzeComplexity(path string, threshold int) ([]ComplexityResult, error) {
	results := []ComplexityResult{}

	err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() || !strings.HasSuffix(filePath, ".go") {
			return nil
		}

		file, err := os.Open(filePath)
		if err != nil {
			return err
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)

		lines := 0
		functions := 0
		currentNesting := 0
		maxNesting := 0

		funcPattern := regexp.MustCompile(`^\s*func\s+`)
		openBracePattern := regexp.MustCompile(`\{`)
		closeBracePattern := regexp.MustCompile(`\}`)

		for scanner.Scan() {
			line := scanner.Text()
			trimmed := strings.TrimSpace(line)

			// Skip empty lines and comments
			if trimmed == "" || strings.HasPrefix(trimmed, "//") {
				continue
			}

			lines++

			// Count functions
			if funcPattern.MatchString(line) {
				functions++
			}

			// Count nesting depth
			openCount := len(openBracePattern.FindAllString(line, -1))
			closeCount := len(closeBracePattern.FindAllString(line, -1))

			currentNesting += openCount
			if currentNesting > maxNesting {
				maxNesting = currentNesting
			}
			currentNesting -= closeCount
		}

		if err := scanner.Err(); err != nil {
			return err
		}

		result := ComplexityResult{
			Path:        filePath,
			Lines:       lines,
			Functions:   functions,
			MaxNesting:  maxNesting,
			IsOverLimit: lines > threshold,
			Threshold:   threshold,
		}

		results = append(results, result)

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Sort by line count descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].Lines > results[j].Lines
	})

	return results, nil
}

// FindPatterns searches for code patterns
func FindPatterns(rootPath string, pattern string, builtIn bool) ([]PatternMatch, error) {
	matches := []PatternMatch{}

	var regex *regexp.Regexp
	var err error

	if builtIn {
		// Built-in patterns
		switch strings.ToLower(pattern) {
		case "todo":
			regex = regexp.MustCompile(`(?i)\b(TODO|@todo)\b.*`)
		case "fixme":
			regex = regexp.MustCompile(`(?i)\b(FIXME|@fixme)\b.*`)
		case "hack":
			regex = regexp.MustCompile(`(?i)\b(HACK|@hack)\b.*`)
		case "deprecated":
			regex = regexp.MustCompile(`(?i)\b(DEPRECATED|@deprecated)\b.*`)
		default:
			return nil, fmt.Errorf("unknown built-in pattern: %s", pattern)
		}
	} else {
		regex, err = regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid regex pattern: %w", err)
		}
	}

	err = filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and binary files
		if info.IsDir() {
			return nil
		}

		// Skip non-code files
		ext := filepath.Ext(path)
		codeExts := map[string]bool{
			".go": true, ".js": true, ".ts": true, ".py": true,
			".java": true, ".c": true, ".cpp": true, ".h": true,
			".rs": true, ".rb": true, ".php": true, ".cs": true,
		}
		if !codeExts[ext] {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		lineNum := 0

		for scanner.Scan() {
			lineNum++
			line := scanner.Text()

			if regex.MatchString(line) {
				match := PatternMatch{
					File:    path,
					Line:    lineNum,
					Match:   regex.FindString(line),
					Context: strings.TrimSpace(line),
				}
				matches = append(matches, match)
			}
		}

		return scanner.Err()
	})

	if err != nil {
		return nil, err
	}

	return matches, nil
}

// CalculateStats generates codebase statistics
func CalculateStats(rootPath string) (*StatsResult, error) {
	stats := &StatsResult{
		LanguageStats: make(map[string]*LanguageStat),
		LargestFiles:  []FileSize{},
	}

	// Language extensions mapping
	langExtensions := map[string]string{
		".go":   "Go",
		".js":   "JavaScript",
		".ts":   "TypeScript",
		".py":   "Python",
		".java": "Java",
		".c":    "C",
		".cpp":  "C++",
		".h":    "C/C++ Header",
		".rs":   "Rust",
		".rb":   "Ruby",
		".php":  "PHP",
		".cs":   "C#",
		".json": "JSON",
		".xml":  "XML",
		".yaml": "YAML",
		".yml":  "YAML",
		".md":   "Markdown",
		".html": "HTML",
		".css":  "CSS",
		".sh":   "Shell",
	}

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)
		lang, ok := langExtensions[ext]
		if !ok {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		lines := 0

		for scanner.Scan() {
			lines++
		}

		if err := scanner.Err(); err != nil {
			return err
		}

		// Update language stats
		if stats.LanguageStats[lang] == nil {
			stats.LanguageStats[lang] = &LanguageStat{}
		}
		stats.LanguageStats[lang].Lines += lines
		stats.LanguageStats[lang].Files++

		stats.TotalLines += lines
		stats.TotalFiles++

		// Track largest files
		stats.LargestFiles = append(stats.LargestFiles, FileSize{
			Path:  path,
			Lines: lines,
		})

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Calculate average
	if stats.TotalFiles > 0 {
		stats.AverageSize = stats.TotalLines / stats.TotalFiles
	}

	// Sort and keep top 10 largest files
	sort.Slice(stats.LargestFiles, func(i, j int) bool {
		return stats.LargestFiles[i].Lines > stats.LargestFiles[j].Lines
	})

	if len(stats.LargestFiles) > 10 {
		stats.LargestFiles = stats.LargestFiles[:10]
	}

	return stats, nil
}
