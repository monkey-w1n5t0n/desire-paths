package refactor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRename_BasicGoFunction(t *testing.T) {
	// Create temp directory with test files
	tempDir := t.TempDir()

	// Create a Go file with a function to rename
	goContent := `package main

func ProcessPayment(amount float64) error {
	return nil
}

func main() {
	err := ProcessPayment(100.0)
	if err != nil {
		// ProcessPayment failed
		panic(err)
	}
}
`
	goFile := filepath.Join(tempDir, "main.go")
	if err := os.WriteFile(goFile, []byte(goContent), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	options := RenameOptions{
		OldName:         "ProcessPayment",
		NewName:         "HandlePayment",
		Path:            tempDir,
		Extensions:      []string{".go"},
		DryRun:          true,
		IncludeComments: true,
		WholeWord:       true,
		Scope:           "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	if result.OldName != "ProcessPayment" {
		t.Errorf("expected OldName 'ProcessPayment', got '%s'", result.OldName)
	}
	if result.NewName != "HandlePayment" {
		t.Errorf("expected NewName 'HandlePayment', got '%s'", result.NewName)
	}
	if result.FilesChanged != 1 {
		t.Errorf("expected 1 file changed, got %d", result.FilesChanged)
	}
	if result.Occurrences != 3 { // definition, call, comment
		t.Errorf("expected 3 occurrences, got %d", result.Occurrences)
	}
	if !result.Preview {
		t.Error("expected preview to be true for dry run")
	}
}

func TestRename_WholeWordMatching(t *testing.T) {
	tempDir := t.TempDir()

	// Create a file where "user" appears as part of other words
	content := `package main

var user string = "test"
var userID string = "123"
var currentUser string = "admin"

func getUser() string {
	return user
}
`
	file := filepath.Join(tempDir, "users.go")
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	options := RenameOptions{
		OldName:    "user",
		NewName:    "account",
		Path:       tempDir,
		Extensions: []string{".go"},
		DryRun:     true,
		WholeWord:  true,
		Scope:      "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	// Should only match "user" as a standalone word, not "userID" or "currentUser"
	if result.Occurrences != 2 { // var user and return user
		t.Errorf("expected 2 occurrences with whole word matching, got %d", result.Occurrences)
	}
}

func TestRename_TypeScript(t *testing.T) {
	tempDir := t.TempDir()

	content := `interface UserService {
	getUser(id: string): Promise<User>;
}

class UserServiceImpl implements UserService {
	async getUser(id: string): Promise<User> {
		return fetchUser(id);
	}
}

const userService: UserService = new UserServiceImpl();
`
	file := filepath.Join(tempDir, "service.ts")
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	options := RenameOptions{
		OldName:    "UserService",
		NewName:    "AccountService",
		Path:       tempDir,
		Extensions: []string{".ts"},
		DryRun:     true,
		WholeWord:  true,
		Scope:      "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	if result.Occurrences != 3 { // interface, implements, const type annotation (impl name is UserServiceImpl which doesn't match)
		t.Errorf("expected 3 occurrences, got %d", result.Occurrences)
	}
}

func TestRename_Python(t *testing.T) {
	tempDir := t.TempDir()

	content := `class DataProcessor:
    def process_data(self, data):
        return self._transform(data)

    def _transform(self, data):
        return data

def main():
    processor = DataProcessor()
    processor.process_data([1, 2, 3])
`
	file := filepath.Join(tempDir, "processor.py")
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	options := RenameOptions{
		OldName:    "process_data",
		NewName:    "transform_data",
		Path:       tempDir,
		Extensions: []string{".py"},
		DryRun:     true,
		WholeWord:  true,
		Scope:      "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	if result.Occurrences != 2 { // definition and call
		t.Errorf("expected 2 occurrences, got %d", result.Occurrences)
	}
}

func TestRename_ConflictDetection(t *testing.T) {
	tempDir := t.TempDir()

	// Create files where the new name already exists
	content1 := `package main

func OldFunc() {}
`
	content2 := `package main

func NewFunc() {}
`
	file1 := filepath.Join(tempDir, "old.go")
	file2 := filepath.Join(tempDir, "new.go")
	os.WriteFile(file1, []byte(content1), 0644)
	os.WriteFile(file2, []byte(content2), 0644)

	options := RenameOptions{
		OldName:    "OldFunc",
		NewName:    "NewFunc",
		Path:       tempDir,
		Extensions: []string{".go"},
		DryRun:     true,
		WholeWord:  true,
		Scope:      "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	if len(result.Conflicts) == 0 {
		t.Error("expected conflicts to be detected")
	}

	hasConflict := false
	for _, c := range result.Conflicts {
		if strings.Contains(c.Description, "already exists") {
			hasConflict = true
			break
		}
	}
	if !hasConflict {
		t.Error("expected 'already exists' conflict")
	}
}

func TestRename_KeywordConflict(t *testing.T) {
	tempDir := t.TempDir()

	content := `package main

func myFunc() {}
`
	file := filepath.Join(tempDir, "main.go")
	os.WriteFile(file, []byte(content), 0644)

	options := RenameOptions{
		OldName:    "myFunc",
		NewName:    "func", // reserved keyword
		Path:       tempDir,
		Extensions: []string{".go"},
		DryRun:     true,
		WholeWord:  true,
		Scope:      "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	hasKeywordConflict := false
	for _, c := range result.Conflicts {
		if strings.Contains(c.Description, "reserved keyword") {
			hasKeywordConflict = true
			break
		}
	}
	if !hasKeywordConflict {
		t.Error("expected keyword conflict warning")
	}
}

func TestRename_ApplyChanges(t *testing.T) {
	tempDir := t.TempDir()

	content := `package main

func OldName() {
	println("hello")
}

func main() {
	OldName()
}
`
	file := filepath.Join(tempDir, "main.go")
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	options := RenameOptions{
		OldName:    "OldName",
		NewName:    "NewName",
		Path:       tempDir,
		Extensions: []string{".go"},
		DryRun:     false, // Actually apply changes
		WholeWord:  true,
		Scope:      "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	if result.Preview {
		t.Error("expected preview to be false when applying")
	}

	// Read the file and check if changes were applied
	newContent, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if strings.Contains(string(newContent), "OldName") {
		t.Error("file still contains OldName after rename")
	}
	if !strings.Contains(string(newContent), "NewName") {
		t.Error("file doesn't contain NewName after rename")
	}
}

func TestRename_ExcludeStrings(t *testing.T) {
	tempDir := t.TempDir()

	content := `package main

func ProcessData() {
	println("ProcessData started")
}
`
	file := filepath.Join(tempDir, "main.go")
	os.WriteFile(file, []byte(content), 0644)

	options := RenameOptions{
		OldName:        "ProcessData",
		NewName:        "HandleData",
		Path:           tempDir,
		Extensions:     []string{".go"},
		DryRun:         true,
		IncludeStrings: false, // Default: don't rename in strings
		WholeWord:      true,
		Scope:          "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	// Should only find the function definition, not the string
	if result.Occurrences != 1 {
		t.Errorf("expected 1 occurrence without strings, got %d", result.Occurrences)
	}
}

func TestRename_IncludeStrings(t *testing.T) {
	tempDir := t.TempDir()

	content := `package main

func ProcessData() {
	println("ProcessData started")
}
`
	file := filepath.Join(tempDir, "main.go")
	os.WriteFile(file, []byte(content), 0644)

	options := RenameOptions{
		OldName:        "ProcessData",
		NewName:        "HandleData",
		Path:           tempDir,
		Extensions:     []string{".go"},
		DryRun:         true,
		IncludeStrings: true, // Include strings
		WholeWord:      true,
		Scope:          "all",
	}

	result, err := Rename(options)
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}

	// Should find both the function definition and the string
	if result.Occurrences != 2 {
		t.Errorf("expected 2 occurrences with strings, got %d", result.Occurrences)
	}
}

func TestRename_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		options RenameOptions
		errMsg  string
	}{
		{
			name: "empty old name",
			options: RenameOptions{
				OldName: "",
				NewName: "NewName",
				Path:    ".",
			},
			errMsg: "old name is required",
		},
		{
			name: "empty new name",
			options: RenameOptions{
				OldName: "OldName",
				NewName: "",
				Path:    ".",
			},
			errMsg: "new name is required",
		},
		{
			name: "identical names",
			options: RenameOptions{
				OldName: "SameName",
				NewName: "SameName",
				Path:    ".",
			},
			errMsg: "identical",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Rename(tt.options)
			if err == nil {
				t.Error("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("expected error containing '%s', got '%s'", tt.errMsg, err.Error())
			}
		})
	}
}

func TestExtract_BasicGoFunction(t *testing.T) {
	tempDir := t.TempDir()

	content := `package main

func main() {
	a := 1
	b := 2
	sum := a + b
	println(sum)
}
`
	file := filepath.Join(tempDir, "main.go")
	if err := os.WriteFile(file, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	options := ExtractOptions{
		File:      file,
		StartLine: 5,
		EndLine:   5,
		Name:      "calculateSum",
		DryRun:    true,
	}

	result, err := Extract(options)
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}

	if result.NewFunction == "" {
		t.Error("expected new function to be generated")
	}
	if result.FunctionCall == "" {
		t.Error("expected function call to be generated")
	}
	if result.SourceFile != file {
		t.Errorf("expected source file '%s', got '%s'", file, result.SourceFile)
	}
}

func TestExtract_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		options ExtractOptions
		errMsg  string
	}{
		{
			name: "empty file",
			options: ExtractOptions{
				File:      "",
				StartLine: 1,
				EndLine:   5,
				Name:      "func",
			},
			errMsg: "file is required",
		},
		{
			name: "invalid start line",
			options: ExtractOptions{
				File:      "test.go",
				StartLine: 0,
				EndLine:   5,
				Name:      "func",
			},
			errMsg: "must be positive",
		},
		{
			name: "start after end",
			options: ExtractOptions{
				File:      "test.go",
				StartLine: 10,
				EndLine:   5,
				Name:      "func",
			},
			errMsg: "less than or equal",
		},
		{
			name: "empty name",
			options: ExtractOptions{
				File:      "test.go",
				StartLine: 1,
				EndLine:   5,
				Name:      "",
			},
			errMsg: "function name is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Extract(tt.options)
			if err == nil {
				t.Error("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("expected error containing '%s', got '%s'", tt.errMsg, err.Error())
			}
		})
	}
}

func TestListOccurrences(t *testing.T) {
	tempDir := t.TempDir()

	// Create multiple files with the symbol
	content1 := `package main

func ProcessData() {}
`
	content2 := `package main

func helper() {
	ProcessData()
}
`
	file1 := filepath.Join(tempDir, "main.go")
	file2 := filepath.Join(tempDir, "helper.go")
	os.WriteFile(file1, []byte(content1), 0644)
	os.WriteFile(file2, []byte(content2), 0644)

	matches, err := ListOccurrences("ProcessData", tempDir, []string{".go"})
	if err != nil {
		t.Fatalf("ListOccurrences failed: %v", err)
	}

	if len(matches) != 2 {
		t.Errorf("expected 2 matches, got %d", len(matches))
	}
}

func TestClassifyOccurrence(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		lineIdx  int
		symbol   string
		lang     string
		expected string
	}{
		{
			name:     "Go function definition",
			line:     "func ProcessData() error {",
			symbol:   "ProcessData",
			lang:     "go",
			expected: "definition",
		},
		{
			name:     "Go method definition",
			line:     "func (s *Service) ProcessData() error {",
			symbol:   "ProcessData",
			lang:     "go",
			expected: "definition",
		},
		{
			name:     "Go variable definition",
			line:     "var ProcessData = func() {}",
			symbol:   "ProcessData",
			lang:     "go",
			expected: "definition",
		},
		{
			name:     "TypeScript function",
			line:     "function processData() {",
			symbol:   "processData",
			lang:     "typescript",
			expected: "definition",
		},
		{
			name:     "TypeScript const",
			line:     "const processData = () => {}",
			symbol:   "processData",
			lang:     "typescript",
			expected: "definition",
		},
		{
			name:     "Python function",
			line:     "def process_data():",
			symbol:   "process_data",
			lang:     "python",
			expected: "definition",
		},
		{
			name:     "Comment",
			line:     "// ProcessData handles data",
			symbol:   "ProcessData",
			lang:     "go",
			expected: "comment",
		},
		{
			name:     "Import statement",
			line:     "import \"ProcessData\"",
			symbol:   "ProcessData",
			lang:     "go",
			expected: "import",
		},
		{
			name:     "Reference",
			line:     "result := ProcessData()",
			symbol:   "ProcessData",
			lang:     "go",
			expected: "reference",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := classifyOccurrence([]string{tt.line}, 0, 0, tt.symbol, tt.lang)
			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

func TestIsInComment(t *testing.T) {
	tests := []struct {
		line     string
		column   int
		lang     string
		expected bool
	}{
		{"// comment here", 5, "go", true},
		{"code // comment", 10, "go", true},
		{"code // comment", 2, "go", false},
		{"/* comment */", 5, "go", true},
		{"# python comment", 5, "python", true},
		{"code = value # comment", 18, "python", true},
		{"code = value # comment", 5, "python", false},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			result := isInComment(tt.line, tt.column, tt.lang)
			if result != tt.expected {
				t.Errorf("isInComment(%q, %d, %q) = %v, want %v",
					tt.line, tt.column, tt.lang, result, tt.expected)
			}
		})
	}
}

func TestIsInStringLiteral(t *testing.T) {
	tests := []struct {
		line     string
		column   int
		expected bool
	}{
		{`"hello world"`, 5, true},
		{`prefix "hello" suffix`, 10, true},
		{`prefix "hello" suffix`, 2, false},
		{`prefix "hello" suffix`, 18, false},
		{`'single quotes'`, 5, true},
		{"backtick `string`", 12, true},
		{`"escaped \" quote"`, 12, true},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			result := isInStringLiteral(tt.line, tt.column)
			if result != tt.expected {
				t.Errorf("isInStringLiteral(%q, %d) = %v, want %v",
					tt.line, tt.column, result, tt.expected)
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

func TestFormatRenameResult(t *testing.T) {
	result := &RenameResult{
		OldName:      "OldFunc",
		NewName:      "NewFunc",
		FilesChanged: 2,
		Occurrences:  5,
		Preview:      true,
		Conflicts: []RenameConflict{
			{Description: "test conflict", Severity: "warning"},
		},
		Changes: []FileChange{
			{
				File:     "main.go",
				Language: "go",
				LineChanges: []LineChange{
					{Line: 10, ChangeType: "definition"},
				},
			},
		},
	}

	output := FormatRenameResult(result)

	// Check key components are present
	checks := []string{
		"PREVIEW",
		"OldFunc",
		"NewFunc",
		"Files affected: 2",
		"Total occurrences: 5",
		"CONFLICTS",
		"test conflict",
		"main.go",
	}

	for _, check := range checks {
		if !strings.Contains(output, check) {
			t.Errorf("output missing expected text: %q", check)
		}
	}
}

func TestFindSemanticContext(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		lineIdx  int
		lang     string
		expected string
	}{
		{
			name: "Go function context",
			lines: []string{
				"func ProcessData() {",
				"    x := 1",
				"}",
			},
			lineIdx:  1,
			lang:     "go",
			expected: "func ProcessData",
		},
		{
			name: "Go method context",
			lines: []string{
				"func (s *Service) Handle() {",
				"    s.process()",
				"}",
			},
			lineIdx:  1,
			lang:     "go",
			expected: "func Handle",
		},
		{
			name: "TypeScript function context",
			lines: []string{
				"function processData() {",
				"    return 1",
				"}",
			},
			lineIdx:  1,
			lang:     "typescript",
			expected: "function processData",
		},
		{
			name: "Python function context",
			lines: []string{
				"def process_data():",
				"    return 1",
			},
			lineIdx:  1,
			lang:     "python",
			expected: "def process_data",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findSemanticContext(tt.lines, tt.lineIdx, tt.lang)
			if result != tt.expected {
				t.Errorf("findSemanticContext() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		match   bool
	}{
		{"node_modules", "node_modules", true},
		{"vendor", "vendor", true},
		{"myvendor", "vendor", false},
		{"test.go", "*.go", true},
		{"test.ts", "*.go", false},
		{"prefix_test", "*_test", true},
		{"test_suffix", "test_*", true},
	}

	for _, tt := range tests {
		t.Run(tt.name+"_"+tt.pattern, func(t *testing.T) {
			result := matchPattern(tt.name, tt.pattern)
			if result != tt.match {
				t.Errorf("matchPattern(%q, %q) = %v, want %v",
					tt.name, tt.pattern, result, tt.match)
			}
		})
	}
}

func TestContains(t *testing.T) {
	slice := []string{"a", "b", "c"}

	if !contains(slice, "a") {
		t.Error("expected to find 'a'")
	}
	if !contains(slice, "b") {
		t.Error("expected to find 'b'")
	}
	if contains(slice, "d") {
		t.Error("didn't expect to find 'd'")
	}
	if contains([]string{}, "a") {
		t.Error("didn't expect to find anything in empty slice")
	}
}

func TestInScope(t *testing.T) {
	tests := []struct {
		path     string
		scope    string
		expected bool
	}{
		{"/path/to/file.go", "all", true},
		{"/path/to/file.go", "", true},
		{"/path/to/file.go", "file:/path/to/file.go", true},
		{"/path/to/file.go", "file:/path/to/other.go", false},
	}

	for _, tt := range tests {
		t.Run(tt.scope, func(t *testing.T) {
			result := inScope(tt.path, tt.scope)
			if result != tt.expected {
				t.Errorf("inScope(%q, %q) = %v, want %v",
					tt.path, tt.scope, result, tt.expected)
			}
		})
	}
}

func TestIsKeyword(t *testing.T) {
	tests := []struct {
		name       string
		extensions []string
		expected   bool
	}{
		{"func", []string{".go"}, true},
		{"interface", []string{".go"}, true},
		{"function", []string{".js"}, true},
		{"async", []string{".ts"}, true},
		{"def", []string{".py"}, true},
		{"class", []string{".py"}, true},
		{"myFunc", []string{".go", ".ts", ".py"}, false},
		{"customName", []string{".go"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isKeyword(tt.name, tt.extensions)
			if result != tt.expected {
				t.Errorf("isKeyword(%q, %v) = %v, want %v",
					tt.name, tt.extensions, result, tt.expected)
			}
		})
	}
}

func TestGenerateFunction_Go(t *testing.T) {
	params := []Parameter{
		{Name: "x", Type: "int"},
		{Name: "y", Type: "string"},
	}
	returnVals := []string{"result"}
	code := "    return x + len(y)"

	result := generateFunction("calculate", code, params, returnVals, "go")

	if !strings.Contains(result, "func calculate") {
		t.Error("expected function declaration")
	}
	if !strings.Contains(result, "x int") {
		t.Error("expected parameter x int")
	}
	if !strings.Contains(result, "y string") {
		t.Error("expected parameter y string")
	}
	if !strings.Contains(result, "return result") {
		t.Error("expected return statement")
	}
}

func TestGenerateFunction_TypeScript(t *testing.T) {
	params := []Parameter{
		{Name: "x", Type: "number"},
	}
	returnVals := []string{"result"}
	code := "  const result = x * 2"

	result := generateFunction("double", code, params, returnVals, "typescript")

	if !strings.Contains(result, "function double") {
		t.Error("expected function declaration")
	}
	if !strings.Contains(result, "x: number") {
		t.Error("expected typed parameter")
	}
	if !strings.Contains(result, "return result") {
		t.Error("expected return statement")
	}
}

func TestGenerateFunctionCall(t *testing.T) {
	params := []Parameter{
		{Name: "x"},
		{Name: "y"},
	}
	returnVals := []string{"result"}

	result := generateFunctionCall("calculate", params, returnVals, "go")
	if result != "result := calculate(x, y)" {
		t.Errorf("unexpected function call: %s", result)
	}

	// JavaScript with multiple return values
	multiReturns := []string{"a", "b"}
	jsResult := generateFunctionCall("split", params, multiReturns, "javascript")
	if !strings.Contains(jsResult, "{ a, b }") {
		t.Errorf("expected destructuring in JS, got: %s", jsResult)
	}
}

func TestMakeRange(t *testing.T) {
	result := makeRange(5, 8)
	expected := []int{5, 6, 7, 8}

	if len(result) != len(expected) {
		t.Fatalf("expected length %d, got %d", len(expected), len(result))
	}

	for i, v := range expected {
		if result[i] != v {
			t.Errorf("at index %d: expected %d, got %d", i, v, result[i])
		}
	}
}

func TestGetIndent(t *testing.T) {
	tests := []struct {
		line     string
		expected string
	}{
		{"    code", "    "},
		{"\t\tcode", "\t\t"},
		{"code", ""},
		{"  \tcode", "  \t"},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			result := getIndent(tt.line)
			if result != tt.expected {
				t.Errorf("getIndent(%q) = %q, want %q", tt.line, result, tt.expected)
			}
		})
	}
}

func TestMin(t *testing.T) {
	if min(5, 10) != 5 {
		t.Error("expected min(5, 10) = 5")
	}
	if min(10, 5) != 5 {
		t.Error("expected min(10, 5) = 5")
	}
	if min(5, 5) != 5 {
		t.Error("expected min(5, 5) = 5")
	}
}
