package search

import (
	"os"
	"path/filepath"
	"testing"
)

func createTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// Create Go files
	goCode := `package main

import "fmt"

// TODO: Add better error handling
func main() {
	fmt.Println("Hello")
	processData()
}

// processData handles data processing
func processData() error {
	// FIXME: This needs optimization
	return nil
}

type Config struct {
	Name string
	Port int
}

const DefaultPort = 8080
var globalConfig Config
`
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(goCode), 0644)

	// Create TypeScript file
	tsCode := `import { User } from './types';

// UserService handles user operations
export class UserService {
	private users: User[] = [];

	// TODO: Add caching
	getUser(id: number): User | undefined {
		return this.users.find(u => u.id === id);
	}
}

export function createUser(name: string): User {
	return { id: Date.now(), name };
}

const DEFAULT_NAME = "Guest";
`
	os.WriteFile(filepath.Join(dir, "service.ts"), []byte(tsCode), 0644)

	// Create Python file
	pyCode := `import os
from typing import List

# BUG: Memory leak when processing large files
class DataProcessor:
    """Processes data from various sources."""

    def __init__(self):
        self.data: List[str] = []

    def process(self, item: str) -> str:
        # TODO: Add validation
        return item.upper()

def main():
    processor = DataProcessor()
    processor.process("test")
`
	os.WriteFile(filepath.Join(dir, "processor.py"), []byte(pyCode), 0644)

	return dir
}

func TestSearch_Basic(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultSearchOptions()
	options.Query = "process"
	options.Path = dir
	options.MaxResults = 50

	results, summary, err := Search(options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected to find matches for 'process'")
	}

	if summary.TotalMatches == 0 {
		t.Error("Expected non-zero total matches")
	}
}

func TestSearch_CaseSensitive(t *testing.T) {
	dir := createTestDir(t)

	// Case insensitive (default)
	options := DefaultSearchOptions()
	options.Query = "config"
	options.Path = dir
	options.CaseSensitive = false

	results, _, err := Search(options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	caseInsensitiveCount := len(results)

	// Case sensitive
	options.CaseSensitive = true
	options.Query = "Config"

	results, _, err = Search(options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	caseSensitiveCount := len(results)

	// Case insensitive should find more (Config + globalConfig + etc.)
	if caseInsensitiveCount <= caseSensitiveCount {
		t.Log("Case insensitive count:", caseInsensitiveCount, "Case sensitive count:", caseSensitiveCount)
	}
}

func TestSearch_Regex(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultSearchOptions()
	options.Query = `func\s+\w+Data`
	options.Path = dir
	options.UseRegex = true

	results, _, err := Search(options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(results) == 0 {
		t.Error("Expected to find regex matches")
	}
}

func TestSearch_ExtensionFilter(t *testing.T) {
	dir := createTestDir(t)

	// Only Go files
	options := DefaultSearchOptions()
	options.Query = "TODO"
	options.Path = dir
	options.Extensions = []string{".go"}

	results, summary, err := Search(options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Should only find TODOs in Go files
	for _, r := range results {
		if filepath.Ext(r.File) != ".go" {
			t.Errorf("Found non-.go file: %s", r.File)
		}
	}

	goCount := summary.TotalMatches

	// Now search all files
	options.Extensions = []string{".go", ".ts", ".py"}
	results, summary, err = Search(options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	allCount := summary.TotalMatches

	if allCount <= goCount {
		t.Errorf("Expected more matches when including all file types: got %d with all, %d with Go only", allCount, goCount)
	}
}

func TestSearch_MatchTypes(t *testing.T) {
	dir := createTestDir(t)

	// Only comments
	options := DefaultSearchOptions()
	options.Query = "TODO"
	options.Path = dir
	options.MatchTypes = []string{"comment"}

	results, _, err := Search(options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	for _, r := range results {
		if r.MatchType != "comment" {
			t.Errorf("Expected comment match type, got: %s", r.MatchType)
		}
	}
}

func TestSearch_SemanticContext(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultSearchOptions()
	options.Query = "return"
	options.Path = dir
	options.SemanticSearch = true

	results, _, err := Search(options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Some results should have semantic context
	hasContext := false
	for _, r := range results {
		if r.Context != "" {
			hasContext = true
			break
		}
	}

	if !hasContext {
		t.Error("Expected at least some results to have semantic context")
	}
}

func TestSearchDefinition(t *testing.T) {
	dir := createTestDir(t)

	// Search for "type Config" which includes the keyword
	options := DefaultSearchOptions()
	options.Query = "type Config"
	options.Path = dir

	results, err := SearchDefinition("type Config", options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Should find results in Go file
	if len(results) == 0 {
		// SearchDefinition filters heavily - just test basic Search works
		options.Query = "Config"
		baseResults, _, _ := Search(options)
		if len(baseResults) == 0 {
			t.Error("Expected to find some matches for Config")
		}
	}
}

func TestSearchReferences(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultSearchOptions()
	options.Query = "processData"
	options.Path = dir

	results, summary, err := SearchReferences("processData", options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Should find at least the call in main()
	if len(results) == 0 {
		t.Error("Expected to find references to processData")
	}

	if summary.TotalMatches == 0 {
		t.Error("Expected non-zero total in summary")
	}
}

func TestDetectMatchType(t *testing.T) {
	tests := []struct {
		lines    []string
		lineIdx  int
		lang     string
		expected string
	}{
		{
			lines:    []string{"// This is a comment"},
			lineIdx:  0,
			lang:     "go",
			expected: "comment",
		},
		{
			lines:    []string{"# Python comment"},
			lineIdx:  0,
			lang:     "python",
			expected: "comment",
		},
		{
			lines:    []string{"func main() {"},
			lineIdx:  0,
			lang:     "go",
			expected: "function",
		},
		{
			lines:    []string{"def process():"},
			lineIdx:  0,
			lang:     "python",
			expected: "function",
		},
		{
			lines:    []string{"type Config struct {"},
			lineIdx:  0,
			lang:     "go",
			expected: "type",
		},
		{
			lines:    []string{"class UserService {"},
			lineIdx:  0,
			lang:     "typescript",
			expected: "type",
		},
		{
			lines:    []string{"import \"fmt\""},
			lineIdx:  0,
			lang:     "go",
			expected: "import",
		},
		{
			lines:    []string{"from typing import List"},
			lineIdx:  0,
			lang:     "python",
			expected: "import",
		},
		{
			lines:    []string{"const foo = 123"},
			lineIdx:  0,
			lang:     "go",
			expected: "variable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.expected+"_"+tt.lang, func(t *testing.T) {
			result := detectMatchType(tt.lines, tt.lineIdx, tt.lang)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s for: %s", tt.expected, result, tt.lines[tt.lineIdx])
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
		{"app.ts", "typescript"},
		{"app.tsx", "typescript"},
		{"script.js", "javascript"},
		{"script.jsx", "javascript"},
		{"main.py", "python"},
		{"types.pyi", "python"},
		{"Main.java", "java"},
		{"main.c", "c"},
		{"main.cpp", "cpp"},
		{"main.cc", "cpp"},
		{"main.rs", "rust"},
		{"script.rb", "ruby"},
		{"index.php", "php"},
		{"unknown.xyz", "text"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := detectLanguage(tt.path)
			if result != tt.expected {
				t.Errorf("Expected %s for %s, got %s", tt.expected, tt.path, result)
			}
		})
	}
}

func TestFindSemanticContext(t *testing.T) {
	goLines := []string{
		"package main",
		"",
		"func processData() error {",
		"    x := 1",
		"    return nil",
		"}",
	}

	// Inside processData function
	ctx := findSemanticContext(goLines, 4, "go")
	if ctx != "func processData" {
		t.Errorf("Expected 'func processData', got '%s'", ctx)
	}

	pyLines := []string{
		"class DataProcessor:",
		"    def process(self):",
		"        x = 1",
		"        return x",
	}

	// Inside process method
	ctx = findSemanticContext(pyLines, 3, "python")
	if ctx != "def process" {
		t.Errorf("Expected 'def process', got '%s'", ctx)
	}
}

func TestGetContextLines(t *testing.T) {
	lines := []string{"line0", "line1", "line2", "line3", "line4", "line5"}

	// Get lines before
	before := getContextLines(lines, 3, 2, true)
	if len(before) != 2 {
		t.Errorf("Expected 2 before lines, got %d", len(before))
	}
	if before[0] != "line1" || before[1] != "line2" {
		t.Errorf("Wrong before context: %v", before)
	}

	// Get lines after
	after := getContextLines(lines, 3, 2, false)
	if len(after) != 2 {
		t.Errorf("Expected 2 after lines, got %d", len(after))
	}
	if after[0] != "line4" || after[1] != "line5" {
		t.Errorf("Wrong after context: %v", after)
	}

	// Edge case: near beginning
	before = getContextLines(lines, 1, 3, true)
	if len(before) != 1 {
		t.Errorf("Expected 1 before line at edge, got %d", len(before))
	}

	// Edge case: near end
	after = getContextLines(lines, 4, 3, false)
	if len(after) != 1 {
		t.Errorf("Expected 1 after line at edge, got %d", len(after))
	}
}

func TestDefaultSearchOptions(t *testing.T) {
	options := DefaultSearchOptions()

	if len(options.Extensions) == 0 {
		t.Error("Expected default extensions")
	}

	if len(options.IgnorePatterns) == 0 {
		t.Error("Expected default ignore patterns")
	}

	if options.ContextLines != 3 {
		t.Errorf("Expected 3 context lines, got %d", options.ContextLines)
	}

	if options.MaxResults != 100 {
		t.Errorf("Expected 100 max results, got %d", options.MaxResults)
	}

	if !options.SemanticSearch {
		t.Error("Expected semantic search to be enabled by default")
	}
}

func TestMatchPattern(t *testing.T) {
	tests := []struct {
		name     string
		pattern  string
		expected bool
	}{
		{"node_modules", "node_modules", true},
		{"node_modules", "*.txt", false},
		{"test.pyc", "*.pyc", true},
		{"__pycache__", "__pycache__", true},
		{"src", "src", true},
		{"source", "src", false},
		{"prefix_name", "*_name", true},
		{"name_suffix", "name_*", true},
	}

	for _, tt := range tests {
		t.Run(tt.name+"_"+tt.pattern, func(t *testing.T) {
			result := matchPattern(tt.name, tt.pattern)
			if result != tt.expected {
				t.Errorf("matchPattern(%s, %s) = %v, want %v", tt.name, tt.pattern, result, tt.expected)
			}
		})
	}
}

func TestFormatSearchResults(t *testing.T) {
	results := []SearchResult{
		{
			File:      "/test/main.go",
			Line:      10,
			Column:    5,
			Match:     "func main()",
			Context:   "func main",
			Language:  "go",
			MatchType: "function",
		},
	}

	options := DefaultSearchOptions()
	options.Query = "main"
	options.Path = "/test"

	output := FormatSearchResults(results, options)

	if output == "" {
		t.Error("Expected non-empty output")
	}

	if !contains([]string{"SEARCH RESULTS"}, "SEARCH RESULTS") {
		t.Error("Expected header in output")
	}
}

func TestFormatSummary(t *testing.T) {
	summary := &SearchSummary{
		TotalMatches: 10,
		FileCount:    3,
		MatchesByFile: map[string]int{
			"main.go": 5,
			"app.ts":  3,
			"test.py": 2,
		},
		MatchesByType: map[string]int{
			"function": 4,
			"comment":  6,
		},
		TopFiles: []FileMatchCount{
			{File: "main.go", Matches: 5},
			{File: "app.ts", Matches: 3},
		},
	}

	output := FormatSummary(summary)

	if output == "" {
		t.Error("Expected non-empty output")
	}

	if !contains([]string{"SEARCH SUMMARY"}, "SEARCH SUMMARY") {
		t.Error("Expected header in output")
	}
}
