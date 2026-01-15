package nav

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Language represents a supported programming language
type Language string

const (
	LanguageGo         Language = "go"
	LanguageTypeScript Language = "typescript"
	LanguageJavaScript Language = "javascript"
	LanguagePython     Language = "python"
	LanguageUnknown    Language = "unknown"
)

// CallSite represents a location where a function is called
type CallSite struct {
	File string
	Line int
	Code string
}

// Dependency represents an import/dependency
type Dependency struct {
	Path       string
	IsExternal bool
}

// DetectLanguage determines the language of a file based on extension
func DetectLanguage(filePath string) Language {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".go":
		return LanguageGo
	case ".ts", ".tsx":
		return LanguageTypeScript
	case ".js", ".jsx":
		return LanguageJavaScript
	case ".py", ".pyi":
		return LanguagePython
	default:
		return LanguageUnknown
	}
}

// FindCalls finds all function calls within a function body
func FindCalls(filePath, functionName string) ([]string, error) {
	lang := DetectLanguage(filePath)
	if lang == LanguageUnknown {
		return nil, fmt.Errorf("unsupported file type: %s", filePath)
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var functionBody string
	switch lang {
	case LanguageGo:
		functionBody = extractGoFunctionBody(string(content), functionName)
	case LanguageTypeScript, LanguageJavaScript:
		functionBody = extractTSFunctionBody(string(content), functionName)
	case LanguagePython:
		functionBody = extractPythonFunctionBody(string(content), functionName)
	}

	if functionBody == "" {
		return nil, fmt.Errorf("function %s not found in %s", functionName, filePath)
	}

	return extractFunctionCalls(functionBody, lang), nil
}

// FindCallers finds all locations where a function is called
func FindCallers(functionName, searchPath string) ([]CallSite, error) {
	var callSites []CallSite

	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			// Skip common directories
			if strings.HasPrefix(info.Name(), ".") || info.Name() == "node_modules" || info.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}

		lang := DetectLanguage(path)
		if lang == LanguageUnknown {
			return nil
		}

		sites, err := findCallersInFile(path, functionName, lang)
		if err != nil {
			// Don't fail on individual file errors
			return nil
		}
		callSites = append(callSites, sites...)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return callSites, nil
}

// GetDependencies extracts all imports/dependencies from a file
func GetDependencies(filePath string) ([]Dependency, error) {
	lang := DetectLanguage(filePath)
	if lang == LanguageUnknown {
		return nil, fmt.Errorf("unsupported file type: %s", filePath)
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var deps []Dependency
	switch lang {
	case LanguageGo:
		deps = extractGoDependencies(string(content))
	case LanguageTypeScript, LanguageJavaScript:
		deps = extractTSDependencies(string(content), filePath)
	case LanguagePython:
		deps = extractPythonDependencies(string(content))
	}

	return deps, nil
}

// FindReverseDeps finds all files that import the target file
func FindReverseDeps(targetFile, searchPath string) ([]string, error) {
	var importers []string
	targetAbs, err := filepath.Abs(targetFile)
	if err != nil {
		return nil, err
	}

	// For Go files, we need to determine the import path
	var targetImportPath string
	if DetectLanguage(targetFile) == LanguageGo {
		targetImportPath = getGoImportPath(targetAbs)
	}

	err = filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") || info.Name() == "node_modules" || info.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip the target file itself
		absPath, _ := filepath.Abs(path)
		if absPath == targetAbs {
			return nil
		}

		lang := DetectLanguage(path)
		if lang == LanguageUnknown {
			return nil
		}

		imports, err := findImportsInFile(path, targetFile, targetImportPath, lang)
		if err != nil {
			return nil
		}
		if imports {
			importers = append(importers, path)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return importers, nil
}

// extractGoFunctionBody extracts the body of a Go function
func extractGoFunctionBody(content, functionName string) string {
	// Match function declarations: func (receiver) FunctionName(...) { ... }
	// This is a simplified regex-based approach
	pattern := fmt.Sprintf(`func\s+(?:\([^)]*\)\s+)?%s\s*\([^)]*\)(?:\s*[^{]*)?{`, regexp.QuoteMeta(functionName))
	re := regexp.MustCompile(pattern)

	loc := re.FindStringIndex(content)
	if loc == nil {
		return ""
	}

	// Find matching closing brace
	braceCount := 0
	start := loc[1] - 1 // Position of opening {
	for i := start; i < len(content); i++ {
		if content[i] == '{' {
			braceCount++
		} else if content[i] == '}' {
			braceCount--
			if braceCount == 0 {
				return content[start:i+1]
			}
		}
	}
	return ""
}

// extractTSFunctionBody extracts the body of a TypeScript/JavaScript function
func extractTSFunctionBody(content, functionName string) string {
	// Match various function forms:
	// function name() {}
	// const name = () => {}
	// name: () => {}
	// async function name() {}
	patterns := []string{
		fmt.Sprintf(`(?:async\s+)?function\s+%s\s*\([^)]*\)(?:\s*:\s*[^{]+)?{`, regexp.QuoteMeta(functionName)),
		fmt.Sprintf(`(?:const|let|var)\s+%s\s*=\s*(?:async\s*)?\([^)]*\)(?:\s*:\s*[^=]+)?=>(?:\s*{)?`, regexp.QuoteMeta(functionName)),
		fmt.Sprintf(`%s\s*:\s*(?:async\s*)?\([^)]*\)(?:\s*:\s*[^=]+)?=>(?:\s*{)?`, regexp.QuoteMeta(functionName)),
		fmt.Sprintf(`%s\s*\([^)]*\)(?:\s*:\s*[^{]+)?{`, regexp.QuoteMeta(functionName)),
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		loc := re.FindStringIndex(content)
		if loc != nil {
			// Find matching closing brace or end of arrow function
			start := strings.Index(content[loc[0]:], "{")
			if start == -1 {
				// Arrow function without braces - take until semicolon or newline
				end := strings.IndexAny(content[loc[1]:], ";\n")
				if end == -1 {
					return content[loc[1]:]
				}
				return content[loc[1] : loc[1]+end]
			}
			start += loc[0]

			braceCount := 0
			for i := start; i < len(content); i++ {
				if content[i] == '{' {
					braceCount++
				} else if content[i] == '}' {
					braceCount--
					if braceCount == 0 {
						return content[start:i+1]
					}
				}
			}
		}
	}
	return ""
}

// extractFunctionCalls extracts function call names from a function body
func extractFunctionCalls(body string, lang Language) []string {
	callMap := make(map[string]bool)

	var patterns []*regexp.Regexp
	switch lang {
	case LanguageGo:
		// Match Go function calls: functionName(...) or receiver.MethodName(...)
		patterns = []*regexp.Regexp{
			regexp.MustCompile(`\b([a-zA-Z_][a-zA-Z0-9_]*)\s*\(`),
			regexp.MustCompile(`\.([a-zA-Z_][a-zA-Z0-9_]*)\s*\(`),
		}
	case LanguageTypeScript, LanguageJavaScript:
		// Match TS/JS function calls
		patterns = []*regexp.Regexp{
			regexp.MustCompile(`\b([a-zA-Z_$][a-zA-Z0-9_$]*)\s*\(`),
			regexp.MustCompile(`\.([a-zA-Z_$][a-zA-Z0-9_$]*)\s*\(`),
		}
	case LanguagePython:
		// Match Python function calls: function_name(...) or object.method(...)
		patterns = []*regexp.Regexp{
			regexp.MustCompile(`\b([a-zA-Z_][a-zA-Z0-9_]*)\s*\(`),
			regexp.MustCompile(`\.([a-zA-Z_][a-zA-Z0-9_]*)\s*\(`),
		}
	}

	for _, pattern := range patterns {
		matches := pattern.FindAllStringSubmatch(body, -1)
		for _, match := range matches {
			if len(match) > 1 {
				callName := match[1]
				// Filter out common control structures
				if !isControlStructure(callName) {
					callMap[callName] = true
				}
			}
		}
	}

	// Convert map to sorted slice
	calls := make([]string, 0, len(callMap))
	for call := range callMap {
		calls = append(calls, call)
	}
	sort.Strings(calls)

	return calls
}

// isControlStructure checks if a name is a control structure keyword
func isControlStructure(name string) bool {
	controlStructures := map[string]bool{
		"if": true, "for": true, "while": true, "switch": true,
		"return": true, "continue": true, "break": true,
		"new": true, "delete": true, "typeof": true,
	}
	return controlStructures[name]
}

// findCallersInFile finds all calls to a function within a single file
func findCallersInFile(filePath, functionName string, lang Language) ([]CallSite, error) {
	var callSites []CallSite

	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Build regex pattern for function calls
	var pattern *regexp.Regexp
	switch lang {
	case LanguageGo:
		// Match: functionName(...) or .functionName(...)
		pattern = regexp.MustCompile(fmt.Sprintf(`(?:^|[^\w])(%s)\s*\(`, regexp.QuoteMeta(functionName)))
	case LanguageTypeScript, LanguageJavaScript:
		pattern = regexp.MustCompile(fmt.Sprintf(`(?:^|[^\w$])(%s)\s*\(`, regexp.QuoteMeta(functionName)))
	case LanguagePython:
		pattern = regexp.MustCompile(fmt.Sprintf(`(?:^|[^\w])(%s)\s*\(`, regexp.QuoteMeta(functionName)))
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if pattern.MatchString(line) {
			callSites = append(callSites, CallSite{
				File: filePath,
				Line: lineNum,
				Code: strings.TrimSpace(line),
			})
		}
	}

	return callSites, scanner.Err()
}

// extractGoDependencies extracts import paths from Go source
func extractGoDependencies(content string) []Dependency {
	var deps []Dependency

	// Match both single and grouped imports
	singleImportRe := regexp.MustCompile(`import\s+"([^"]+)"`)
	groupImportRe := regexp.MustCompile(`import\s+\(((?:[^)]+|\n)+)\)`)

	// Find single imports
	matches := singleImportRe.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) > 1 {
			deps = append(deps, Dependency{
				Path:       match[1],
				IsExternal: isExternalGoPackage(match[1]),
			})
		}
	}

	// Find grouped imports
	groupMatches := groupImportRe.FindAllStringSubmatch(content, -1)
	for _, groupMatch := range groupMatches {
		if len(groupMatch) > 1 {
			// Extract individual imports from the group
			importRe := regexp.MustCompile(`"([^"]+)"`)
			imports := importRe.FindAllStringSubmatch(groupMatch[1], -1)
			for _, imp := range imports {
				if len(imp) > 1 {
					deps = append(deps, Dependency{
						Path:       imp[1],
						IsExternal: isExternalGoPackage(imp[1]),
					})
				}
			}
		}
	}

	return deps
}

// extractTSDependencies extracts import paths from TypeScript/JavaScript source
func extractTSDependencies(content, filePath string) []Dependency {
	var deps []Dependency

	// Match ES6 imports: import ... from "path"
	importRe := regexp.MustCompile(`import\s+(?:(?:\{[^}]*\}|\*\s+as\s+\w+|\w+)\s+from\s+)?["']([^"']+)["']`)
	// Match require: require("path")
	requireRe := regexp.MustCompile(`require\s*\(\s*["']([^"']+)["']\s*\)`)

	matches := importRe.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) > 1 {
			deps = append(deps, Dependency{
				Path:       match[1],
				IsExternal: isExternalTSPackage(match[1]),
			})
		}
	}

	matches = requireRe.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) > 1 {
			deps = append(deps, Dependency{
				Path:       match[1],
				IsExternal: isExternalTSPackage(match[1]),
			})
		}
	}

	return deps
}

// isExternalGoPackage checks if a Go import path is external
func isExternalGoPackage(importPath string) bool {
	// External packages typically contain a dot (domain name) or are stdlib
	// Internal packages start with the module path
	if strings.Contains(importPath, ".") {
		return true
	}
	// Check common stdlib packages
	stdlibPrefixes := []string{"fmt", "os", "io", "net", "path", "strings", "bytes", "encoding", "time", "sync", "context"}
	for _, prefix := range stdlibPrefixes {
		if strings.HasPrefix(importPath, prefix+"/") || importPath == prefix {
			return true
		}
	}
	return false
}

// isExternalTSPackage checks if a TS/JS import path is external
func isExternalTSPackage(importPath string) bool {
	// External packages don't start with . or /
	return !strings.HasPrefix(importPath, ".") && !strings.HasPrefix(importPath, "/")
}

// getGoImportPath attempts to determine the import path for a Go file
func getGoImportPath(filePath string) string {
	// Walk up the directory tree to find go.mod
	dir := filepath.Dir(filePath)
	for {
		goModPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			// Found go.mod, read module path
			content, err := os.ReadFile(goModPath)
			if err != nil {
				return ""
			}

			moduleRe := regexp.MustCompile(`module\s+([^\s]+)`)
			matches := moduleRe.FindStringSubmatch(string(content))
			if len(matches) > 1 {
				modulePath := matches[1]
				// Calculate relative path from module root
				relPath, err := filepath.Rel(dir, filepath.Dir(filePath))
				if err != nil {
					return ""
				}
				if relPath == "." {
					return modulePath
				}
				return filepath.Join(modulePath, relPath)
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root
			break
		}
		dir = parent
	}
	return ""
}

// findImportsInFile checks if a file imports the target
func findImportsInFile(filePath, targetFile, targetImportPath string, lang Language) (bool, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false, err
	}

	switch lang {
	case LanguageGo:
		// For Go, check if the import path matches
		if targetImportPath == "" {
			return false, nil
		}
		deps := extractGoDependencies(string(content))
		for _, dep := range deps {
			if dep.Path == targetImportPath {
				return true, nil
			}
		}

	case LanguagePython:
		// For Python, check relative imports and module paths
		deps := extractPythonDependencies(string(content))
		targetAbs, _ := filepath.Abs(targetFile)
		fileDir := filepath.Dir(filePath)

		for _, dep := range deps {
			if !dep.IsExternal {
				importPath := dep.Path
				var resolvedPath string

				if strings.HasPrefix(importPath, ".") {
					// Relative import
					resolvedPath = filepath.Join(fileDir, strings.ReplaceAll(importPath, ".", string(filepath.Separator)))
				} else {
					continue
				}

				// Try various extensions
				possiblePaths := []string{
					resolvedPath + ".py",
					filepath.Join(resolvedPath, "__init__.py"),
				}

				for _, p := range possiblePaths {
					absPath, _ := filepath.Abs(p)
					if absPath == targetAbs {
						return true, nil
					}
				}
			}
		}

	case LanguageTypeScript, LanguageJavaScript:
		// For TS/JS, resolve relative imports
		deps := extractTSDependencies(string(content), filePath)
		targetAbs, _ := filepath.Abs(targetFile)
		fileDir := filepath.Dir(filePath)

		for _, dep := range deps {
			if !dep.IsExternal {
				// Resolve relative import
				importPath := dep.Path
				var resolvedPath string

				if strings.HasPrefix(importPath, ".") {
					resolvedPath = filepath.Join(fileDir, importPath)
				} else if strings.HasPrefix(importPath, "/") {
					resolvedPath = importPath
				} else {
					continue
				}

				// Try various extensions
				possiblePaths := []string{
					resolvedPath,
					resolvedPath + ".ts",
					resolvedPath + ".tsx",
					resolvedPath + ".js",
					resolvedPath + ".jsx",
					filepath.Join(resolvedPath, "index.ts"),
					filepath.Join(resolvedPath, "index.tsx"),
					filepath.Join(resolvedPath, "index.js"),
					filepath.Join(resolvedPath, "index.jsx"),
				}

				for _, p := range possiblePaths {
					absPath, _ := filepath.Abs(p)
					if absPath == targetAbs {
						return true, nil
					}
				}
			}
		}
	}

	return false, nil
}

// GenerateDependencyGraph generates a simple text-based dependency graph
func GenerateDependencyGraph(rootPath string, format string) (string, error) {
	if format != "dot" && format != "text" {
		return "", fmt.Errorf("unsupported format: %s (use 'dot' or 'text')", format)
	}

	graph := make(map[string][]string)
	var files []string

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") || info.Name() == "node_modules" || info.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}

		lang := DetectLanguage(path)
		if lang == LanguageUnknown {
			return nil
		}

		files = append(files, path)
		deps, err := GetDependencies(path)
		if err != nil {
			return nil
		}

		var depPaths []string
		for _, dep := range deps {
			if !dep.IsExternal {
				depPaths = append(depPaths, dep.Path)
			}
		}

		if len(depPaths) > 0 {
			graph[path] = depPaths
		}

		return nil
	})

	if err != nil {
		return "", err
	}

	if format == "dot" {
		return generateDotFormat(graph), nil
	}
	return generateTextFormat(graph, rootPath), nil
}

// generateDotFormat generates a Graphviz DOT format graph
func generateDotFormat(graph map[string][]string) string {
	var sb strings.Builder
	sb.WriteString("digraph dependencies {\n")
	sb.WriteString("  rankdir=LR;\n")
	sb.WriteString("  node [shape=box];\n\n")

	for source, deps := range graph {
		sourceName := filepath.Base(source)
		for _, dep := range deps {
			sb.WriteString(fmt.Sprintf("  \"%s\" -> \"%s\";\n", sourceName, dep))
		}
	}

	sb.WriteString("}\n")
	return sb.String()
}

// generateTextFormat generates a simple text tree format
func generateTextFormat(graph map[string][]string, rootPath string) string {
	var sb strings.Builder
	sb.WriteString("Dependency Graph:\n")
	sb.WriteString(strings.Repeat("=", 50) + "\n\n")

	// Sort files for consistent output
	files := make([]string, 0, len(graph))
	for file := range graph {
		files = append(files, file)
	}
	sort.Strings(files)

	for _, file := range files {
		relPath, _ := filepath.Rel(rootPath, file)
		if relPath == "" {
			relPath = file
		}
		sb.WriteString(fmt.Sprintf("%s\n", relPath))

		deps := graph[file]
		for i, dep := range deps {
			prefix := "├─"
			if i == len(deps)-1 {
				prefix = "└─"
			}
			sb.WriteString(fmt.Sprintf("  %s %s\n", prefix, dep))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// extractPythonFunctionBody extracts the body of a Python function using indentation
func extractPythonFunctionBody(content, functionName string) string {
	lines := strings.Split(content, "\n")

	// Pattern to match function definition
	pattern := regexp.MustCompile(fmt.Sprintf(`^(\s*)(?:async\s+)?def\s+%s\s*\([^)]*\)(?:\s*->[^:]+)?:`, regexp.QuoteMeta(functionName)))

	var bodyLines []string
	var baseIndent int
	inFunction := false

	for i, line := range lines {
		if !inFunction {
			if matches := pattern.FindStringSubmatch(line); matches != nil {
				inFunction = true
				baseIndent = len(matches[1])
				bodyLines = append(bodyLines, line)
				continue
			}
		} else {
			// Check if we're still in the function (indentation > baseIndent or empty line)
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				bodyLines = append(bodyLines, line)
				continue
			}

			// Count leading whitespace
			currentIndent := len(line) - len(strings.TrimLeft(line, " \t"))

			// If we hit a line with same or less indentation that isn't empty, we're done
			if currentIndent <= baseIndent && i > 0 {
				break
			}

			bodyLines = append(bodyLines, line)
		}
	}

	if len(bodyLines) == 0 {
		return ""
	}

	return strings.Join(bodyLines, "\n")
}

// extractPythonDependencies extracts import paths from Python source
func extractPythonDependencies(content string) []Dependency {
	var deps []Dependency

	// Match import statements
	importRe := regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*(?:\s*,\s*[A-Za-z_][A-Za-z0-9_.]*)*)`)
	fromImportRe := regexp.MustCompile(`^\s*from\s+([A-Za-z_.][A-Za-z0-9_.]*)\s+import`)

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		// Check import statement
		if matches := importRe.FindStringSubmatch(line); matches != nil {
			modules := strings.Split(matches[1], ",")
			for _, module := range modules {
				module = strings.TrimSpace(module)
				deps = append(deps, Dependency{
					Path:       module,
					IsExternal: isExternalPythonPackage(module),
				})
			}
			continue
		}

		// Check from ... import statement
		if matches := fromImportRe.FindStringSubmatch(line); matches != nil {
			module := matches[1]
			deps = append(deps, Dependency{
				Path:       module,
				IsExternal: isExternalPythonPackage(module),
			})
		}
	}

	return deps
}

// isExternalPythonPackage checks if a Python import path is external
func isExternalPythonPackage(importPath string) bool {
	// Relative imports start with .
	if strings.HasPrefix(importPath, ".") {
		return false
	}
	// Standard library modules (common ones)
	stdlibModules := map[string]bool{
		"os": true, "sys": true, "re": true, "json": true, "datetime": true,
		"time": true, "math": true, "random": true, "collections": true,
		"itertools": true, "functools": true, "typing": true, "pathlib": true,
		"io": true, "abc": true, "copy": true, "pickle": true, "sqlite3": true,
		"urllib": true, "http": true, "email": true, "html": true, "xml": true,
		"logging": true, "threading": true, "multiprocessing": true, "asyncio": true,
		"subprocess": true, "argparse": true, "configparser": true, "unittest": true,
		"dataclasses": true, "enum": true, "contextlib": true, "warnings": true,
	}

	// Get base module name
	parts := strings.Split(importPath, ".")
	if len(parts) > 0 {
		if stdlibModules[parts[0]] {
			return true
		}
	}

	// Assume packages without dots that aren't stdlib are local
	return strings.Contains(importPath, ".")
}
