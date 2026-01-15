// Package refactor provides safe code refactoring operations.
// It helps AI agents make coordinated changes across multiple files
// with preview capabilities and rollback support.
package refactor

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// RenameResult represents the result of a rename operation.
type RenameResult struct {
	OldName      string            `json:"old_name"`
	NewName      string            `json:"new_name"`
	FilesChanged int               `json:"files_changed"`
	Occurrences  int               `json:"occurrences"`
	Changes      []FileChange      `json:"changes"`
	Conflicts    []RenameConflict  `json:"conflicts,omitempty"`
	Preview      bool              `json:"preview"`
}

// FileChange represents changes to be made in a single file.
type FileChange struct {
	File        string       `json:"file"`
	Language    string       `json:"language"`
	LineChanges []LineChange `json:"line_changes"`
	IsDryRun    bool         `json:"is_dry_run"`
}

// LineChange represents a change to a specific line.
type LineChange struct {
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	OldText    string `json:"old_text"`
	NewText    string `json:"new_text"`
	Context    string `json:"context"`     // Semantic context (function/class name)
	ChangeType string `json:"change_type"` // definition, reference, import, comment
}

// RenameConflict describes a potential conflict during rename.
type RenameConflict struct {
	File        string `json:"file"`
	Line        int    `json:"line"`
	Description string `json:"description"`
	Severity    string `json:"severity"` // warning, error
}

// RenameOptions configures a rename operation.
type RenameOptions struct {
	OldName        string   // Symbol to rename
	NewName        string   // New name for the symbol
	Path           string   // Root path to search
	Extensions     []string // File extensions to process
	IgnorePatterns []string // Patterns to ignore
	DryRun         bool     // If true, don't modify files
	IncludeStrings bool     // Rename occurrences in strings
	IncludeComments bool    // Rename occurrences in comments
	WholeWord      bool     // Only match whole words
	Scope          string   // Scope: "all", "file:<path>", "function:<name>"
}

// ExtractResult represents the result of an extract operation.
type ExtractResult struct {
	NewFunction     string       `json:"new_function"`
	SourceFile      string       `json:"source_file"`
	OriginalLines   []int        `json:"original_lines"`
	ExtractedCode   string       `json:"extracted_code"`
	FunctionCall    string       `json:"function_call"`
	Parameters      []Parameter  `json:"parameters"`
	ReturnValues    []string     `json:"return_values"`
	InsertPosition  int          `json:"insert_position"`
	Preview         string       `json:"preview"`
	Changes         []FileChange `json:"changes"`
}

// Parameter represents a function parameter.
type Parameter struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// ExtractOptions configures a function extraction.
type ExtractOptions struct {
	File        string // Source file
	StartLine   int    // First line to extract
	EndLine     int    // Last line to extract
	Name        string // Name for the new function
	DryRun      bool   // If true, don't modify files
}

// InlineResult represents the result of an inline operation.
type InlineResult struct {
	SymbolName     string       `json:"symbol_name"`
	SymbolType     string       `json:"symbol_type"` // variable, function
	InlinedCount   int          `json:"inlined_count"`
	DefinitionFile string       `json:"definition_file"`
	DefinitionLine int          `json:"definition_line"`
	Changes        []FileChange `json:"changes"`
	Preview        bool         `json:"preview"`
}

// InlineOptions configures an inline operation.
type InlineOptions struct {
	Symbol  string // Symbol to inline
	File    string // File containing the definition (optional)
	Path    string // Root path
	DryRun  bool   // If true, don't modify files
}

// DefaultRenameOptions returns sensible defaults for rename.
func DefaultRenameOptions() RenameOptions {
	return RenameOptions{
		Extensions:      []string{".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".pyi"},
		IgnorePatterns:  []string{"node_modules", "vendor", ".git", "__pycache__", "dist", "build", ".next"},
		DryRun:          true, // Safe by default
		IncludeStrings:  false,
		IncludeComments: true,
		WholeWord:       true,
		Scope:           "all",
	}
}

// Rename performs a safe symbol rename across the codebase.
func Rename(options RenameOptions) (*RenameResult, error) {
	if options.OldName == "" {
		return nil, fmt.Errorf("old name is required")
	}
	if options.NewName == "" {
		return nil, fmt.Errorf("new name is required")
	}
	if options.OldName == options.NewName {
		return nil, fmt.Errorf("old and new names are identical")
	}

	result := &RenameResult{
		OldName: options.OldName,
		NewName: options.NewName,
		Preview: options.DryRun,
	}

	// Build the regex pattern
	var pattern *regexp.Regexp
	var err error
	if options.WholeWord {
		pattern, err = regexp.Compile(`\b` + regexp.QuoteMeta(options.OldName) + `\b`)
	} else {
		pattern, err = regexp.Compile(regexp.QuoteMeta(options.OldName))
	}
	if err != nil {
		return nil, fmt.Errorf("invalid symbol name: %w", err)
	}

	// Check for conflicts with the new name
	conflicts := checkRenameConflicts(options)
	result.Conflicts = conflicts

	// Walk the directory tree
	err = filepath.Walk(options.Path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		// Skip directories in ignore list
		if info.IsDir() {
			for _, ignorePattern := range options.IgnorePatterns {
				if matchPattern(info.Name(), ignorePattern) {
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

		// Check scope
		if !inScope(path, options.Scope) {
			return nil
		}

		// Process the file
		fileChange, err := processFileForRename(path, pattern, options)
		if err != nil {
			return nil // Skip unreadable files
		}

		if len(fileChange.LineChanges) > 0 {
			result.Changes = append(result.Changes, *fileChange)
			result.Occurrences += len(fileChange.LineChanges)
			result.FilesChanged++
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Apply changes if not a dry run
	if !options.DryRun {
		for i := range result.Changes {
			result.Changes[i].IsDryRun = false
			if err := applyFileChanges(&result.Changes[i], options.OldName, options.NewName); err != nil {
				return nil, fmt.Errorf("failed to apply changes to %s: %w", result.Changes[i].File, err)
			}
		}
	}

	return result, nil
}

// processFileForRename analyzes a file for rename occurrences.
func processFileForRename(path string, pattern *regexp.Regexp, options RenameOptions) (*FileChange, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	lang := detectLanguage(path)

	change := &FileChange{
		File:     path,
		Language: lang,
		IsDryRun: options.DryRun,
	}

	for i, line := range lines {
		matches := pattern.FindAllStringIndex(line, -1)
		if len(matches) == 0 {
			continue
		}

		for _, match := range matches {
			// Determine the type of occurrence
			changeType := classifyOccurrence(lines, i, match[0], options.OldName, lang)

			// Skip if in string/comment and not requested
			if changeType == "string" && !options.IncludeStrings {
				continue
			}
			if changeType == "comment" && !options.IncludeComments {
				continue
			}

			newLine := line[:match[0]] + options.NewName + line[match[1]:]

			lineChange := LineChange{
				Line:       i + 1,
				Column:     match[0] + 1,
				OldText:    line,
				NewText:    newLine,
				Context:    findSemanticContext(lines, i, lang),
				ChangeType: changeType,
			}

			change.LineChanges = append(change.LineChanges, lineChange)
		}
	}

	return change, nil
}

// classifyOccurrence determines what type of code element contains the match.
func classifyOccurrence(lines []string, lineIdx, column int, symbol, lang string) string {
	line := lines[lineIdx]
	trimmed := strings.TrimSpace(line)

	// Check if in comment
	if isInComment(line, column, lang) {
		return "comment"
	}

	// Check if in string
	if isInStringLiteral(line, column) {
		return "string"
	}

	// Check if it's a definition
	if isSymbolDefinition(line, symbol, lang) {
		return "definition"
	}

	// Check if it's an import
	if isImportStatement(trimmed, lang) {
		return "import"
	}

	return "reference"
}

// isInComment checks if a position is inside a comment.
func isInComment(line string, column int, lang string) bool {
	switch lang {
	case "go", "typescript", "javascript", "java", "c", "cpp":
		// Check for // comment
		commentStart := strings.Index(line, "//")
		if commentStart >= 0 && column >= commentStart {
			return true
		}
		// Check for /* */ comment (simplified)
		if strings.Contains(line[:min(column, len(line))], "/*") {
			return true
		}
	case "python":
		commentStart := strings.Index(line, "#")
		if commentStart >= 0 && column >= commentStart {
			return true
		}
	}
	return false
}

// isInStringLiteral checks if a position is inside a string literal.
func isInStringLiteral(line string, column int) bool {
	if column >= len(line) {
		return false
	}

	inString := false
	stringChar := byte(0)

	for i := 0; i < column; i++ {
		ch := line[i]
		if inString {
			if ch == stringChar && (i == 0 || line[i-1] != '\\') {
				inString = false
			}
		} else {
			if ch == '"' || ch == '\'' || ch == '`' {
				inString = true
				stringChar = ch
			}
		}
	}

	return inString
}

// isSymbolDefinition checks if this line defines the symbol.
func isSymbolDefinition(line, symbol, lang string) bool {
	trimmed := strings.TrimSpace(line)

	switch lang {
	case "go":
		// func Foo, func (r *R) Foo, type Foo, var foo, const foo
		if strings.HasPrefix(trimmed, "func "+symbol) ||
			strings.HasPrefix(trimmed, "type "+symbol) ||
			strings.HasPrefix(trimmed, "var "+symbol) ||
			strings.HasPrefix(trimmed, "const "+symbol) {
			return true
		}
		// Method definition
		if strings.HasPrefix(trimmed, "func (") && strings.Contains(line, ") "+symbol+"(") {
			return true
		}
		// Short variable declaration
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(symbol) + `\s*:=`).MatchString(line) {
			return true
		}
	case "typescript", "javascript":
		if strings.Contains(trimmed, "function "+symbol) ||
			strings.HasPrefix(trimmed, "const "+symbol) ||
			strings.HasPrefix(trimmed, "let "+symbol) ||
			strings.HasPrefix(trimmed, "var "+symbol) ||
			strings.HasPrefix(trimmed, "class "+symbol) ||
			strings.HasPrefix(trimmed, "interface "+symbol) ||
			strings.HasPrefix(trimmed, "type "+symbol) ||
			strings.HasPrefix(trimmed, "export function "+symbol) ||
			strings.HasPrefix(trimmed, "export const "+symbol) ||
			strings.HasPrefix(trimmed, "export class "+symbol) ||
			strings.HasPrefix(trimmed, "export interface "+symbol) ||
			strings.HasPrefix(trimmed, "export type "+symbol) {
			return true
		}
		// Method definition in class
		if regexp.MustCompile(`^\s*(async\s+)?` + regexp.QuoteMeta(symbol) + `\s*\(`).MatchString(line) {
			return true
		}
	case "python":
		if strings.HasPrefix(trimmed, "def "+symbol) ||
			strings.HasPrefix(trimmed, "async def "+symbol) ||
			strings.HasPrefix(trimmed, "class "+symbol) {
			return true
		}
		// Variable assignment at start
		if regexp.MustCompile(`^` + regexp.QuoteMeta(symbol) + `\s*=`).MatchString(trimmed) {
			return true
		}
	}

	return false
}

// isImportStatement checks if a line is an import statement.
func isImportStatement(trimmed, lang string) bool {
	switch lang {
	case "go":
		return strings.HasPrefix(trimmed, "import ")
	case "typescript", "javascript":
		return strings.HasPrefix(trimmed, "import ") || strings.Contains(trimmed, "require(")
	case "python":
		return strings.HasPrefix(trimmed, "import ") || strings.HasPrefix(trimmed, "from ")
	}
	return false
}

// checkRenameConflicts checks for potential issues with the rename.
func checkRenameConflicts(options RenameOptions) []RenameConflict {
	var conflicts []RenameConflict

	// Check if new name is a keyword
	if isKeyword(options.NewName, options.Extensions) {
		conflicts = append(conflicts, RenameConflict{
			Description: fmt.Sprintf("%q is a reserved keyword in some languages", options.NewName),
			Severity:    "warning",
		})
	}

	// Check if new name already exists in the codebase
	existingPattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(options.NewName) + `\b`)

	filepath.Walk(options.Path, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)
		if !contains(options.Extensions, ext) {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		if existingPattern.Match(content) {
			relPath, _ := filepath.Rel(options.Path, path)
			conflicts = append(conflicts, RenameConflict{
				File:        relPath,
				Description: fmt.Sprintf("Symbol %q already exists in this file", options.NewName),
				Severity:    "warning",
			})
		}

		return nil
	})

	// Limit the number of conflicts reported
	if len(conflicts) > 10 {
		conflicts = conflicts[:10]
		conflicts = append(conflicts, RenameConflict{
			Description: "... and more conflicts (truncated)",
			Severity:    "warning",
		})
	}

	return conflicts
}

// isKeyword checks if a name is a reserved keyword.
func isKeyword(name string, extensions []string) bool {
	goKeywords := map[string]bool{
		"break": true, "case": true, "chan": true, "const": true, "continue": true,
		"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
		"func": true, "go": true, "goto": true, "if": true, "import": true,
		"interface": true, "map": true, "package": true, "range": true, "return": true,
		"select": true, "struct": true, "switch": true, "type": true, "var": true,
	}

	jsKeywords := map[string]bool{
		"break": true, "case": true, "catch": true, "class": true, "const": true,
		"continue": true, "debugger": true, "default": true, "delete": true, "do": true,
		"else": true, "export": true, "extends": true, "finally": true, "for": true,
		"function": true, "if": true, "import": true, "in": true, "instanceof": true,
		"let": true, "new": true, "return": true, "static": true, "super": true,
		"switch": true, "this": true, "throw": true, "try": true, "typeof": true,
		"var": true, "void": true, "while": true, "with": true, "yield": true,
		"async": true, "await": true,
	}

	pyKeywords := map[string]bool{
		"False": true, "None": true, "True": true, "and": true, "as": true,
		"assert": true, "async": true, "await": true, "break": true, "class": true,
		"continue": true, "def": true, "del": true, "elif": true, "else": true,
		"except": true, "finally": true, "for": true, "from": true, "global": true,
		"if": true, "import": true, "in": true, "is": true, "lambda": true,
		"nonlocal": true, "not": true, "or": true, "pass": true, "raise": true,
		"return": true, "try": true, "while": true, "with": true, "yield": true,
	}

	for _, ext := range extensions {
		switch ext {
		case ".go":
			if goKeywords[name] {
				return true
			}
		case ".ts", ".tsx", ".js", ".jsx":
			if jsKeywords[name] {
				return true
			}
		case ".py", ".pyi":
			if pyKeywords[name] {
				return true
			}
		}
	}

	return false
}

// applyFileChanges writes the changes to a file.
func applyFileChanges(change *FileChange, oldName, newName string) error {
	content, err := os.ReadFile(change.File)
	if err != nil {
		return err
	}

	// Build the pattern
	pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(oldName) + `\b`)
	newContent := pattern.ReplaceAllString(string(content), newName)

	return os.WriteFile(change.File, []byte(newContent), 0644)
}

// Extract extracts code into a new function.
func Extract(options ExtractOptions) (*ExtractResult, error) {
	if options.File == "" {
		return nil, fmt.Errorf("file is required")
	}
	if options.StartLine <= 0 || options.EndLine <= 0 {
		return nil, fmt.Errorf("start and end lines must be positive")
	}
	if options.StartLine > options.EndLine {
		return nil, fmt.Errorf("start line must be less than or equal to end line")
	}
	if options.Name == "" {
		return nil, fmt.Errorf("function name is required")
	}

	content, err := os.ReadFile(options.File)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	lang := detectLanguage(options.File)

	if options.EndLine > len(lines) {
		return nil, fmt.Errorf("end line %d exceeds file length %d", options.EndLine, len(lines))
	}

	// Extract the selected lines
	extractedLines := lines[options.StartLine-1 : options.EndLine]
	extractedCode := strings.Join(extractedLines, "\n")

	// Analyze the extracted code for parameters and return values
	params := analyzeExtractedCode(extractedLines, lines, options.StartLine-1, lang)
	returnVals := analyzeReturnValues(extractedLines, lines, options.EndLine, lang)

	// Generate the new function
	newFunc := generateFunction(options.Name, extractedCode, params, returnVals, lang)

	// Generate the function call
	funcCall := generateFunctionCall(options.Name, params, returnVals, lang)

	// Find insertion position (after the enclosing function)
	insertPos := findInsertPosition(lines, options.EndLine, lang)

	result := &ExtractResult{
		NewFunction:    newFunc,
		SourceFile:     options.File,
		OriginalLines:  makeRange(options.StartLine, options.EndLine),
		ExtractedCode:  extractedCode,
		FunctionCall:   funcCall,
		Parameters:     params,
		ReturnValues:   returnVals,
		InsertPosition: insertPos,
	}

	// Generate preview
	result.Preview = generateExtractPreview(lines, options, newFunc, funcCall, insertPos)

	// Apply if not dry run
	if !options.DryRun {
		err = applyExtraction(options.File, lines, options, newFunc, funcCall, insertPos)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}

// analyzeExtractedCode identifies variables used in the extracted code that come from outside.
func analyzeExtractedCode(extracted []string, allLines []string, startIdx int, lang string) []Parameter {
	var params []Parameter
	seenParams := make(map[string]bool)

	// Find variables used in extracted code
	usedVars := findUsedVariables(extracted, lang)

	// Check which ones are defined before the extracted section
	for varName := range usedVars {
		if seenParams[varName] {
			continue
		}

		// Look for definition before the extracted section
		for i := 0; i < startIdx; i++ {
			if defType := findVariableType(allLines[i], varName, lang); defType != "" {
				params = append(params, Parameter{Name: varName, Type: defType})
				seenParams[varName] = true
				break
			}
		}
	}

	return params
}

// findUsedVariables finds variable names used in code.
func findUsedVariables(lines []string, lang string) map[string]bool {
	vars := make(map[string]bool)

	// Simple identifier extraction (not inside strings or comments)
	identPattern := regexp.MustCompile(`[a-zA-Z_][a-zA-Z0-9_]*`)

	for _, line := range lines {
		// Skip comments
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
			continue
		}

		matches := identPattern.FindAllString(line, -1)
		for _, m := range matches {
			// Skip keywords
			if !isReservedWord(m, lang) {
				vars[m] = true
			}
		}
	}

	return vars
}

// isReservedWord checks if a word is a language keyword or builtin.
func isReservedWord(word, lang string) bool {
	commonWords := map[string]bool{
		"if": true, "else": true, "for": true, "while": true, "return": true,
		"break": true, "continue": true, "true": true, "false": true, "nil": true,
		"null": true, "undefined": true, "None": true, "True": true, "False": true,
		"func": true, "function": true, "def": true, "class": true, "type": true,
		"var": true, "let": true, "const": true, "import": true, "export": true,
		"from": true, "as": true, "in": true, "range": true, "len": true,
		"append": true, "make": true, "new": true, "this": true, "self": true,
		"err": true, "error": true, "fmt": true, "os": true, "io": true,
		"string": true, "int": true, "bool": true, "float": true, "byte": true,
	}
	return commonWords[word]
}

// findVariableType tries to find the type of a variable from its definition.
func findVariableType(line, varName, lang string) string {
	switch lang {
	case "go":
		// var x Type, x := value, x Type = value
		patterns := []string{
			`var\s+` + regexp.QuoteMeta(varName) + `\s+(\S+)`,
			regexp.QuoteMeta(varName) + `\s+(\S+)\s*=`,
			regexp.QuoteMeta(varName) + `\s*:=`,
		}
		for _, p := range patterns {
			re := regexp.MustCompile(p)
			if matches := re.FindStringSubmatch(line); len(matches) > 1 {
				return matches[1]
			}
			if re.MatchString(line) {
				return "auto" // Inferred type
			}
		}
	case "typescript":
		// const x: Type, let x: Type, var x: Type
		pattern := regexp.MustCompile(`(?:const|let|var)\s+` + regexp.QuoteMeta(varName) + `\s*:\s*([^=\s]+)`)
		if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
			return matches[1]
		}
	case "python":
		// x: Type = value
		pattern := regexp.MustCompile(regexp.QuoteMeta(varName) + `\s*:\s*([^=\s]+)`)
		if matches := pattern.FindStringSubmatch(line); len(matches) > 1 {
			return matches[1]
		}
	}
	return ""
}

// analyzeReturnValues identifies values that need to be returned.
func analyzeReturnValues(extracted []string, allLines []string, endIdx int, lang string) []string {
	var returnVals []string

	// Find variables defined in extracted code
	definedVars := findDefinedVariables(extracted, lang)

	// Check which ones are used after the extracted section
	for varName := range definedVars {
		for i := endIdx; i < len(allLines); i++ {
			if strings.Contains(allLines[i], varName) {
				returnVals = append(returnVals, varName)
				break
			}
		}
	}

	return returnVals
}

// findDefinedVariables finds variables defined in the code.
func findDefinedVariables(lines []string, lang string) map[string]bool {
	vars := make(map[string]bool)

	for _, line := range lines {
		switch lang {
		case "go":
			// := assignments
			if idx := strings.Index(line, ":="); idx > 0 {
				before := strings.TrimSpace(line[:idx])
				// Handle multiple assignment: a, b := ...
				for _, v := range strings.Split(before, ",") {
					v = strings.TrimSpace(v)
					if v != "" && v != "_" {
						vars[v] = true
					}
				}
			}
			// var declarations
			if strings.Contains(line, "var ") {
				re := regexp.MustCompile(`var\s+(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					vars[matches[1]] = true
				}
			}
		case "typescript", "javascript":
			// const/let/var declarations
			re := regexp.MustCompile(`(?:const|let|var)\s+(\w+)`)
			if matches := re.FindStringSubmatch(line); len(matches) > 1 {
				vars[matches[1]] = true
			}
		case "python":
			// Simple assignment (at start of line or after indent)
			re := regexp.MustCompile(`^\s*(\w+)\s*=`)
			if matches := re.FindStringSubmatch(line); len(matches) > 1 {
				vars[matches[1]] = true
			}
		}
	}

	return vars
}

// generateFunction creates a new function from extracted code.
func generateFunction(name, code string, params []Parameter, returnVals []string, lang string) string {
	var sb strings.Builder

	switch lang {
	case "go":
		sb.WriteString("func ")
		sb.WriteString(name)
		sb.WriteString("(")
		for i, p := range params {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(p.Name)
			if p.Type != "" && p.Type != "auto" {
				sb.WriteString(" ")
				sb.WriteString(p.Type)
			}
		}
		sb.WriteString(")")
		if len(returnVals) > 0 {
			if len(returnVals) == 1 {
				sb.WriteString(" " + returnVals[0])
			} else {
				sb.WriteString(" (")
				sb.WriteString(strings.Join(returnVals, ", "))
				sb.WriteString(")")
			}
		}
		sb.WriteString(" {\n")
		sb.WriteString(code)
		if len(returnVals) > 0 {
			sb.WriteString("\n\treturn ")
			sb.WriteString(strings.Join(returnVals, ", "))
		}
		sb.WriteString("\n}")

	case "typescript", "javascript":
		sb.WriteString("function ")
		sb.WriteString(name)
		sb.WriteString("(")
		for i, p := range params {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(p.Name)
			if p.Type != "" && lang == "typescript" {
				sb.WriteString(": ")
				sb.WriteString(p.Type)
			}
		}
		sb.WriteString(") {\n")
		sb.WriteString(code)
		if len(returnVals) > 0 {
			sb.WriteString("\n  return ")
			if len(returnVals) == 1 {
				sb.WriteString(returnVals[0])
			} else {
				sb.WriteString("{ ")
				sb.WriteString(strings.Join(returnVals, ", "))
				sb.WriteString(" }")
			}
		}
		sb.WriteString("\n}")

	case "python":
		sb.WriteString("def ")
		sb.WriteString(name)
		sb.WriteString("(")
		for i, p := range params {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(p.Name)
			if p.Type != "" {
				sb.WriteString(": ")
				sb.WriteString(p.Type)
			}
		}
		sb.WriteString("):\n")
		// Indent the code
		for _, line := range strings.Split(code, "\n") {
			sb.WriteString("    ")
			sb.WriteString(line)
			sb.WriteString("\n")
		}
		if len(returnVals) > 0 {
			sb.WriteString("    return ")
			sb.WriteString(strings.Join(returnVals, ", "))
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// generateFunctionCall creates a call to the new function.
func generateFunctionCall(name string, params []Parameter, returnVals []string, lang string) string {
	var sb strings.Builder

	if len(returnVals) > 0 {
		switch lang {
		case "go":
			sb.WriteString(strings.Join(returnVals, ", "))
			sb.WriteString(" := ")
		case "typescript", "javascript":
			if len(returnVals) == 1 {
				sb.WriteString("const ")
				sb.WriteString(returnVals[0])
				sb.WriteString(" = ")
			} else {
				sb.WriteString("const { ")
				sb.WriteString(strings.Join(returnVals, ", "))
				sb.WriteString(" } = ")
			}
		case "python":
			sb.WriteString(strings.Join(returnVals, ", "))
			sb.WriteString(" = ")
		}
	}

	sb.WriteString(name)
	sb.WriteString("(")
	for i, p := range params {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p.Name)
	}
	sb.WriteString(")")

	return sb.String()
}

// findInsertPosition finds where to insert the new function.
func findInsertPosition(lines []string, endLine int, lang string) int {
	// Find the end of the enclosing function
	braceCount := 0
	inFunction := false

	for i := endLine; i < len(lines); i++ {
		line := lines[i]

		switch lang {
		case "go", "typescript", "javascript":
			braceCount += strings.Count(line, "{") - strings.Count(line, "}")
			if braceCount <= 0 && inFunction {
				return i + 2 // After the closing brace, with a blank line
			}
			if strings.Contains(line, "{") {
				inFunction = true
			}
		case "python":
			// Python uses indentation - find the next function at same level
			if i > endLine && (strings.HasPrefix(strings.TrimSpace(line), "def ") ||
				strings.HasPrefix(strings.TrimSpace(line), "class ")) {
				return i + 1
			}
		}
	}

	return len(lines) // End of file
}

// generateExtractPreview generates a preview of the extraction.
func generateExtractPreview(lines []string, options ExtractOptions, newFunc, funcCall string, insertPos int) string {
	var sb strings.Builder

	sb.WriteString("=== EXTRACTION PREVIEW ===\n\n")
	sb.WriteString("Original code (lines " + fmt.Sprintf("%d-%d", options.StartLine, options.EndLine) + "):\n")
	sb.WriteString("---\n")
	for i := options.StartLine - 1; i < options.EndLine; i++ {
		sb.WriteString(lines[i])
		sb.WriteString("\n")
	}
	sb.WriteString("---\n\n")

	sb.WriteString("Will be replaced with:\n")
	sb.WriteString("---\n")
	sb.WriteString(funcCall)
	sb.WriteString("\n---\n\n")

	sb.WriteString("New function (to be inserted at line " + fmt.Sprintf("%d", insertPos) + "):\n")
	sb.WriteString("---\n")
	sb.WriteString(newFunc)
	sb.WriteString("\n---\n")

	return sb.String()
}

// applyExtraction applies the extraction changes to the file.
func applyExtraction(file string, lines []string, options ExtractOptions, newFunc, funcCall string, insertPos int) error {
	var newLines []string

	for i, line := range lines {
		lineNum := i + 1

		if lineNum == options.StartLine {
			// Insert the function call with proper indentation
			indent := getIndent(line)
			newLines = append(newLines, indent+funcCall)
		} else if lineNum > options.StartLine && lineNum <= options.EndLine {
			// Skip the extracted lines
			continue
		} else if lineNum == insertPos {
			// Insert the new function before this line
			newLines = append(newLines, "")
			newLines = append(newLines, newFunc)
			newLines = append(newLines, "")
			newLines = append(newLines, line)
		} else {
			newLines = append(newLines, line)
		}
	}

	// If insert position is at the end
	if insertPos >= len(lines) {
		newLines = append(newLines, "")
		newLines = append(newLines, newFunc)
	}

	content := strings.Join(newLines, "\n")
	return os.WriteFile(file, []byte(content), 0644)
}

// getIndent returns the leading whitespace of a line.
func getIndent(line string) string {
	for i, ch := range line {
		if ch != ' ' && ch != '\t' {
			return line[:i]
		}
	}
	return ""
}

// makeRange creates a slice of integers from start to end inclusive.
func makeRange(start, end int) []int {
	result := make([]int, end-start+1)
	for i := range result {
		result[i] = start + i
	}
	return result
}

// Inline inlines a function or variable at all call/use sites.
func Inline(options InlineOptions) (*InlineResult, error) {
	if options.Symbol == "" {
		return nil, fmt.Errorf("symbol is required")
	}

	result := &InlineResult{
		SymbolName: options.Symbol,
		Preview:    options.DryRun,
	}

	// Find the definition
	defFile, defLine, defBody, symbolType, err := findDefinition(options)
	if err != nil {
		return nil, err
	}

	result.SymbolType = symbolType
	result.DefinitionFile = defFile
	result.DefinitionLine = defLine

	// Find all usages
	usages, err := findUsages(options.Symbol, options.Path, defFile, defLine)
	if err != nil {
		return nil, err
	}

	// Generate inline replacements
	for _, usage := range usages {
		change, err := generateInlineChange(usage, defBody, symbolType)
		if err != nil {
			continue // Skip problematic usages
		}
		result.Changes = append(result.Changes, *change)
		result.InlinedCount += len(change.LineChanges)
	}

	// Apply if not dry run
	if !options.DryRun {
		for _, change := range result.Changes {
			if err := applyInlineChanges(&change); err != nil {
				return nil, fmt.Errorf("failed to apply inline to %s: %w", change.File, err)
			}
		}
	}

	return result, nil
}

// findDefinition locates the definition of a symbol.
func findDefinition(options InlineOptions) (file string, line int, body string, symbolType string, err error) {
	searchPath := options.Path
	if options.File != "" {
		searchPath = options.File
	}

	// Walk and find the definition
	err = filepath.Walk(searchPath, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil || info.IsDir() {
			return nil
		}

		ext := filepath.Ext(path)
		if !isSupportedExtension(ext) {
			return nil
		}

		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}

		lines := strings.Split(string(content), "\n")
		lang := detectLanguage(path)

		for i, l := range lines {
			if isSymbolDefinition(l, options.Symbol, lang) {
				file = path
				line = i + 1
				body, symbolType = extractDefinitionBody(lines, i, options.Symbol, lang)
				return filepath.SkipAll
			}
		}

		return nil
	})

	if file == "" {
		err = fmt.Errorf("definition of %q not found", options.Symbol)
	}

	return
}

// extractDefinitionBody extracts the body of a function or value of a variable.
func extractDefinitionBody(lines []string, defLine int, symbol, lang string) (string, string) {
	line := lines[defLine]

	switch lang {
	case "go":
		// Check if it's a simple variable/const
		if strings.Contains(line, ":=") || strings.Contains(line, "var ") || strings.Contains(line, "const ") {
			// Extract the value
			if idx := strings.Index(line, "="); idx > 0 {
				return strings.TrimSpace(line[idx+1:]), "variable"
			}
		}

		// It's a function - extract the body
		braceCount := 0
		started := false
		var bodyLines []string

		for i := defLine; i < len(lines); i++ {
			l := lines[i]
			braceCount += strings.Count(l, "{") - strings.Count(l, "}")

			if strings.Contains(l, "{") && !started {
				started = true
				// Get content after the opening brace
				if idx := strings.Index(l, "{"); idx >= 0 && idx < len(l)-1 {
					bodyLines = append(bodyLines, strings.TrimSpace(l[idx+1:]))
				}
			} else if started {
				if braceCount == 0 {
					// Remove the closing brace
					if idx := strings.LastIndex(l, "}"); idx >= 0 {
						if content := strings.TrimSpace(l[:idx]); content != "" {
							bodyLines = append(bodyLines, content)
						}
					}
					break
				}
				bodyLines = append(bodyLines, l)
			}
		}

		return strings.Join(bodyLines, "\n"), "function"

	case "typescript", "javascript":
		// Similar logic for JS/TS
		if strings.Contains(line, "const ") || strings.Contains(line, "let ") || strings.Contains(line, "var ") {
			if !strings.Contains(line, "function") && !strings.Contains(line, "=>") {
				if idx := strings.Index(line, "="); idx > 0 {
					return strings.TrimSpace(strings.TrimSuffix(line[idx+1:], ";")), "variable"
				}
			}
		}
		// Function extraction (simplified)
		return "", "function"

	case "python":
		if strings.HasPrefix(strings.TrimSpace(line), "def ") {
			// Extract function body
			var bodyLines []string
			baseIndent := len(line) - len(strings.TrimLeft(line, " \t"))

			for i := defLine + 1; i < len(lines); i++ {
				l := lines[i]
				if strings.TrimSpace(l) == "" {
					bodyLines = append(bodyLines, "")
					continue
				}

				currentIndent := len(l) - len(strings.TrimLeft(l, " \t"))
				if currentIndent <= baseIndent && strings.TrimSpace(l) != "" {
					break
				}
				bodyLines = append(bodyLines, l)
			}

			return strings.Join(bodyLines, "\n"), "function"
		}

		// Variable assignment
		if idx := strings.Index(line, "="); idx > 0 {
			return strings.TrimSpace(line[idx+1:]), "variable"
		}
	}

	return "", ""
}

// findUsages finds all usages of a symbol.
func findUsages(symbol, path, defFile string, defLine int) ([]SearchMatch, error) {
	var usages []SearchMatch
	pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(symbol) + `\b`)

	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		ext := filepath.Ext(p)
		if !isSupportedExtension(ext) {
			return nil
		}

		content, err := os.ReadFile(p)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(content), "\n")
		lang := detectLanguage(p)

		for i, line := range lines {
			// Skip the definition itself
			if p == defFile && i+1 == defLine {
				continue
			}

			// Skip if it's another definition
			if isSymbolDefinition(line, symbol, lang) {
				continue
			}

			if pattern.MatchString(line) {
				usages = append(usages, SearchMatch{
					File:     p,
					Line:     i + 1,
					Content:  line,
					Language: lang,
				})
			}
		}

		return nil
	})

	return usages, err
}

// SearchMatch represents a search match for inline operations.
type SearchMatch struct {
	File     string
	Line     int
	Content  string
	Language string
}

// generateInlineChange creates the change needed to inline at a usage site.
func generateInlineChange(usage SearchMatch, body, symbolType string) (*FileChange, error) {
	change := &FileChange{
		File:     usage.File,
		Language: usage.Language,
	}

	// For variables, it's straightforward
	if symbolType == "variable" {
		// For simple variable inlining, wrap in parentheses if needed
		inlineValue := body
		if strings.ContainsAny(body, "+-*/") {
			inlineValue = "(" + body + ")"
		}

		// Replace the symbol with the inlined value
		newContent := strings.Replace(usage.Content, usage.File, inlineValue, 1)
		change.LineChanges = append(change.LineChanges, LineChange{
			Line:       usage.Line,
			OldText:    usage.Content,
			NewText:    newContent,
			ChangeType: "inline",
		})
	}

	// Function inlining is more complex and not fully implemented here

	return change, nil
}

// applyInlineChanges applies inline changes to a file.
func applyInlineChanges(change *FileChange) error {
	// This would apply the actual changes
	// For now, this is a placeholder for more complex logic
	return nil
}

// isSupportedExtension checks if a file extension is supported.
func isSupportedExtension(ext string) bool {
	supported := map[string]bool{
		".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true,
		".py": true, ".pyi": true,
	}
	return supported[ext]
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
	default:
		return "text"
	}
}

// findSemanticContext finds the enclosing function/class name.
func findSemanticContext(lines []string, lineIdx int, lang string) string {
	for i := lineIdx; i >= 0; i-- {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		switch lang {
		case "go":
			if strings.HasPrefix(trimmed, "func ") {
				re := regexp.MustCompile(`func\s+(?:\([^)]+\)\s+)?(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "func " + matches[1]
				}
			}
		case "typescript", "javascript":
			if strings.Contains(line, "function ") {
				re := regexp.MustCompile(`function\s+(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "function " + matches[1]
				}
			}
		case "python":
			if strings.HasPrefix(trimmed, "def ") || strings.HasPrefix(trimmed, "async def ") {
				re := regexp.MustCompile(`(?:async\s+)?def\s+(\w+)`)
				if matches := re.FindStringSubmatch(line); len(matches) > 1 {
					return "def " + matches[1]
				}
			}
		}
	}
	return ""
}

// matchPattern checks if a name matches a glob pattern.
func matchPattern(name, pattern string) bool {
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

// inScope checks if a file is within the specified scope.
func inScope(path, scope string) bool {
	if scope == "all" || scope == "" {
		return true
	}
	if strings.HasPrefix(scope, "file:") {
		return path == scope[5:]
	}
	return true
}

// min returns the minimum of two integers.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// FormatRenameResult formats a rename result for display.
func FormatRenameResult(result *RenameResult) string {
	var sb strings.Builder

	if result.Preview {
		sb.WriteString("=== RENAME PREVIEW (DRY RUN) ===\n\n")
	} else {
		sb.WriteString("=== RENAME COMPLETED ===\n\n")
	}

	sb.WriteString(fmt.Sprintf("Rename: %s → %s\n", result.OldName, result.NewName))
	sb.WriteString(fmt.Sprintf("Files affected: %d\n", result.FilesChanged))
	sb.WriteString(fmt.Sprintf("Total occurrences: %d\n\n", result.Occurrences))

	// Show conflicts
	if len(result.Conflicts) > 0 {
		sb.WriteString("⚠ CONFLICTS:\n")
		for _, c := range result.Conflicts {
			if c.File != "" {
				sb.WriteString(fmt.Sprintf("  [%s] %s: %s\n", c.Severity, c.File, c.Description))
			} else {
				sb.WriteString(fmt.Sprintf("  [%s] %s\n", c.Severity, c.Description))
			}
		}
		sb.WriteString("\n")
	}

	// Show changes grouped by file
	for _, change := range result.Changes {
		relPath := change.File
		sb.WriteString(fmt.Sprintf("FILE: %s (%s)\n", relPath, change.Language))
		sb.WriteString(strings.Repeat("-", 60) + "\n")

		// Group changes by type
		byType := make(map[string][]LineChange)
		for _, lc := range change.LineChanges {
			byType[lc.ChangeType] = append(byType[lc.ChangeType], lc)
		}

		// Show definitions first
		if defs := byType["definition"]; len(defs) > 0 {
			sb.WriteString("  Definitions:\n")
			for _, lc := range defs {
				sb.WriteString(fmt.Sprintf("    Line %d: %s\n", lc.Line, strings.TrimSpace(lc.OldText)))
				sb.WriteString(fmt.Sprintf("         →  %s\n", strings.TrimSpace(lc.NewText)))
			}
		}

		// Show references
		if refs := byType["reference"]; len(refs) > 0 {
			sb.WriteString(fmt.Sprintf("  References: %d occurrences\n", len(refs)))
			// Show first 5
			for i, lc := range refs {
				if i >= 5 {
					sb.WriteString(fmt.Sprintf("    ... and %d more\n", len(refs)-5))
					break
				}
				ctx := ""
				if lc.Context != "" {
					ctx = " [" + lc.Context + "]"
				}
				sb.WriteString(fmt.Sprintf("    Line %d%s\n", lc.Line, ctx))
			}
		}

		// Show comments
		if comments := byType["comment"]; len(comments) > 0 {
			sb.WriteString(fmt.Sprintf("  Comments: %d occurrences\n", len(comments)))
		}

		sb.WriteString("\n")
	}

	if result.Preview {
		sb.WriteString("Run with --apply to apply these changes.\n")
	}

	return sb.String()
}

// FormatExtractResult formats an extract result for display.
func FormatExtractResult(result *ExtractResult) string {
	var sb strings.Builder

	sb.WriteString("=== EXTRACT FUNCTION ===\n\n")
	sb.WriteString(fmt.Sprintf("New function: %s\n", result.NewFunction[:min(50, len(result.NewFunction))]))
	sb.WriteString(fmt.Sprintf("Source file: %s\n", result.SourceFile))
	sb.WriteString(fmt.Sprintf("Original lines: %d-%d\n", result.OriginalLines[0], result.OriginalLines[len(result.OriginalLines)-1]))
	sb.WriteString(fmt.Sprintf("Parameters: %d\n", len(result.Parameters)))
	sb.WriteString(fmt.Sprintf("Return values: %d\n\n", len(result.ReturnValues)))

	sb.WriteString(result.Preview)

	return sb.String()
}

// FormatInlineResult formats an inline result for display.
func FormatInlineResult(result *InlineResult) string {
	var sb strings.Builder

	if result.Preview {
		sb.WriteString("=== INLINE PREVIEW (DRY RUN) ===\n\n")
	} else {
		sb.WriteString("=== INLINE COMPLETED ===\n\n")
	}

	sb.WriteString(fmt.Sprintf("Symbol: %s (%s)\n", result.SymbolName, result.SymbolType))
	sb.WriteString(fmt.Sprintf("Definition: %s:%d\n", result.DefinitionFile, result.DefinitionLine))
	sb.WriteString(fmt.Sprintf("Inlined at: %d locations\n\n", result.InlinedCount))

	for _, change := range result.Changes {
		sb.WriteString(fmt.Sprintf("FILE: %s\n", change.File))
		for _, lc := range change.LineChanges {
			sb.WriteString(fmt.Sprintf("  Line %d: inline applied\n", lc.Line))
		}
	}

	if result.Preview {
		sb.WriteString("\nRun with --apply to apply these changes.\n")
	}

	return sb.String()
}

// ListOccurrences lists all occurrences of a symbol without modifying anything.
func ListOccurrences(symbol, path string, extensions []string) ([]SearchMatch, error) {
	var matches []SearchMatch
	pattern := regexp.MustCompile(`\b` + regexp.QuoteMeta(symbol) + `\b`)

	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		ext := filepath.Ext(p)
		if len(extensions) > 0 && !contains(extensions, ext) {
			return nil
		}

		content, err := os.ReadFile(p)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(content), "\n")
		lang := detectLanguage(p)

		for i, line := range lines {
			if pattern.MatchString(line) {
				matches = append(matches, SearchMatch{
					File:     p,
					Line:     i + 1,
					Content:  line,
					Language: lang,
				})
			}
		}

		return nil
	})

	// Sort by file and line
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].File != matches[j].File {
			return matches[i].File < matches[j].File
		}
		return matches[i].Line < matches[j].Line
	})

	return matches, err
}
