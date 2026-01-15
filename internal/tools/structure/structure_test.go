package structure

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createTestDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	// Create directory structure
	dirs := []string{
		"src",
		"src/components",
		"pkg",
		"internal",
		"cmd",
	}
	for _, d := range dirs {
		os.MkdirAll(filepath.Join(dir, d), 0755)
	}

	// Create files
	files := map[string]string{
		"main.go":                    "package main\n\nfunc main() {\n\t// entry point\n}\n",
		"README.md":                  "# Test Project\n\nThis is a test.\n",
		"src/app.ts":                 "export function App() {\n  return null;\n}\n",
		"src/components/Button.tsx":  "export const Button = () => <button>Click</button>;\n",
		"pkg/handler.go":             "package pkg\n\nfunc Handler() error {\n\treturn nil\n}\n",
		"internal/config.go":         "package internal\n\ntype Config struct {\n\tPort int\n}\n",
		"cmd/cli.go":                 "package main\n\nfunc run() {\n\t// CLI code\n}\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		os.WriteFile(path, []byte(content), 0644)
	}

	return dir
}

func TestGenerateTree(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultTreeOptions()
	tree, err := GenerateTree(dir, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if tree == nil {
		t.Fatal("Tree is nil")
	}

	if !tree.IsDir {
		t.Error("Root should be a directory")
	}

	if len(tree.Children) == 0 {
		t.Error("Tree should have children")
	}
}

func TestGenerateTree_MaxDepth(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultTreeOptions()
	options.MaxDepth = 1

	tree, err := GenerateTree(dir, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Check that nested directories don't have children
	for _, child := range tree.Children {
		if child.IsDir && len(child.Children) > 0 {
			t.Error("Should not traverse beyond depth 1")
		}
	}
}

func TestGenerateTree_ShowHidden(t *testing.T) {
	dir := createTestDir(t)
	// Create a hidden file
	os.WriteFile(filepath.Join(dir, ".hidden"), []byte("hidden"), 0644)

	// Without ShowHidden
	options := DefaultTreeOptions()
	options.ShowHidden = false
	tree, _ := GenerateTree(dir, options)

	found := false
	for _, child := range tree.Children {
		if child.Name == ".hidden" {
			found = true
			break
		}
	}
	if found {
		t.Error("Hidden file should not be visible")
	}

	// With ShowHidden
	options.ShowHidden = true
	tree, _ = GenerateTree(dir, options)

	found = false
	for _, child := range tree.Children {
		if child.Name == ".hidden" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Hidden file should be visible with ShowHidden=true")
	}
}

func TestGenerateTree_Extensions(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultTreeOptions()
	options.Extensions = []string{".go"}

	tree, _ := GenerateTree(dir, options)

	var checkNoOtherExtensions func(*TreeNode) bool
	checkNoOtherExtensions = func(node *TreeNode) bool {
		if !node.IsDir {
			ext := filepath.Ext(node.Name)
			if ext != ".go" {
				return false
			}
		}
		for _, child := range node.Children {
			if !checkNoOtherExtensions(child) {
				return false
			}
		}
		return true
	}

	if !checkNoOtherExtensions(tree) {
		t.Error("Should only contain .go files")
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
		{"main.rs", "rust"},
		{"App.java", "java"},
		{"main.c", "c"},
		{"main.cpp", "cpp"},
		{"script.rb", "ruby"},
		{"index.php", "php"},
		{"README.md", "markdown"},
		{"config.json", "json"},
		{"config.yaml", "yaml"},
		{"config.yml", "yaml"},
		{"setup.toml", "toml"},
		{"script.sh", "shell"},
		{"query.sql", "sql"},
		{"index.html", "html"},
		{"styles.css", "css"},
		{"unknown.xyz", ""},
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

func TestFormatTree(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultTreeOptions()
	tree, err := GenerateTree(dir, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	output := FormatTree(tree, options)

	// Check for expected content
	expectedParts := []string{
		"main.go",
		"src/",
		"pkg/",
	}

	for _, part := range expectedParts {
		if !strings.Contains(output, part) {
			t.Errorf("Expected output to contain '%s'", part)
		}
	}
}

func TestFormatCompact(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultTreeOptions()
	tree, err := GenerateTree(dir, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	output := FormatCompact(tree)

	// Check for expected sections
	expectedParts := []string{
		"PROJECT STRUCTURE",
		"Entry Points:",
		"Languages:",
		"Key Directories:",
	}

	for _, part := range expectedParts {
		if !strings.Contains(output, part) {
			t.Errorf("Expected output to contain '%s'", part)
		}
	}
}

func TestFindByPattern(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultTreeOptions()
	tree, err := GenerateTree(dir, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Find .go files
	matches := FindByPattern(tree, ".go")
	if len(matches) == 0 {
		t.Error("Should find .go files")
	}

	// Find main files
	matches = FindByPattern(tree, "main")
	if len(matches) == 0 {
		t.Error("Should find main files")
	}

	// Find nonexistent pattern
	matches = FindByPattern(tree, "nonexistent123")
	if len(matches) != 0 {
		t.Error("Should not find nonexistent pattern")
	}
}

func TestGetDirectoryBreakdown(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultTreeOptions()
	tree, err := GenerateTree(dir, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	summaries := GetDirectoryBreakdown(tree)

	if len(summaries) == 0 {
		t.Error("Should have directory summaries")
	}

	// Check that we have the expected directories
	expectedDirs := []string{"src", "pkg", "internal", "cmd"}
	for _, expected := range expectedDirs {
		found := false
		for _, s := range summaries {
			if strings.Contains(s.Path, expected) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find directory '%s'", expected)
		}
	}
}

func TestGetLargestFiles(t *testing.T) {
	dir := createTestDir(t)

	options := DefaultTreeOptions()
	tree, err := GenerateTree(dir, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	largest := GetLargestFiles(tree, 3)

	if len(largest) == 0 {
		t.Error("Should have largest files")
	}

	if len(largest) > 3 {
		t.Error("Should only return 3 files")
	}

	// Check that they're sorted by line count (descending)
	for i := 1; i < len(largest); i++ {
		if largest[i].LineCount > largest[i-1].LineCount {
			t.Error("Files should be sorted by line count descending")
		}
	}
}

func TestDefaultTreeOptions(t *testing.T) {
	options := DefaultTreeOptions()

	if options.MaxDepth != 0 {
		t.Error("Expected MaxDepth to be 0 (unlimited)")
	}

	if options.ShowHidden {
		t.Error("Expected ShowHidden to be false")
	}

	if !options.IncludeMetrics {
		t.Error("Expected IncludeMetrics to be true")
	}

	if len(options.IgnorePatterns) == 0 {
		t.Error("Expected some default ignore patterns")
	}
}

func TestShouldIgnore(t *testing.T) {
	patterns := []string{"node_modules", "*.pyc", ".git"}

	tests := []struct {
		name     string
		expected bool
	}{
		{"node_modules", true},
		{"__pycache__.pyc", true},
		{".git", true},
		{"src", false},
		{"main.go", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := shouldIgnore(tt.name, patterns)
			if result != tt.expected {
				t.Errorf("Expected %v for %s, got %v", tt.expected, tt.name, result)
			}
		})
	}
}

func TestCountLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")

	// Empty file
	os.WriteFile(path, []byte(""), 0644)
	if countLines(path) != 1 {
		t.Error("Empty file should have 1 line")
	}

	// Multi-line file
	os.WriteFile(path, []byte("line1\nline2\nline3"), 0644)
	if countLines(path) != 3 {
		t.Error("File should have 3 lines")
	}

	// Non-existent file
	if countLines("/nonexistent/path") != 0 {
		t.Error("Non-existent file should return 0")
	}
}

func TestEntryPointDetection(t *testing.T) {
	dir := t.TempDir()

	// Create entry point files
	entryPoints := []string{"main.go", "index.ts", "app.js"}
	for _, ep := range entryPoints {
		os.WriteFile(filepath.Join(dir, ep), []byte("// entry"), 0644)
	}

	// Create non-entry point file
	os.WriteFile(filepath.Join(dir, "utils.go"), []byte("// helper"), 0644)

	options := DefaultTreeOptions()
	tree, err := GenerateTree(dir, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	entryPointCount := 0
	for _, child := range tree.Children {
		if child.EntryPoint {
			entryPointCount++
		}
	}

	if entryPointCount != 3 {
		t.Errorf("Expected 3 entry points, got %d", entryPointCount)
	}
}
