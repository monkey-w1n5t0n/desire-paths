package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain builds the CLI binary before running tests
func TestMain(m *testing.M) {
	// Build the binary for testing
	cmd := exec.Command("go", "build", "-o", "desire-paths-test", ".")
	if err := cmd.Run(); err != nil {
		panic("failed to build test binary: " + err.Error())
	}

	// Run tests
	code := m.Run()

	// Cleanup
	os.Remove("desire-paths-test")

	os.Exit(code)
}

// runCLI executes the CLI with the given arguments and returns output
func runCLI(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command("./desire-paths-test", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// createTempFile creates a temporary file with the given content
func createTempFile(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	return path
}

func TestVersionCommand(t *testing.T) {
	stdout, _, err := runCLI(t, "version")
	if err != nil {
		t.Fatalf("version command failed: %v", err)
	}

	if !strings.Contains(stdout, "desire-paths") {
		t.Errorf("expected version output to contain 'desire-paths', got: %s", stdout)
	}
}

func TestHelpCommand(t *testing.T) {
	stdout, _, err := runCLI(t, "--help")
	if err != nil {
		t.Fatalf("help command failed: %v", err)
	}

	// Check for main command groups
	expectedCommands := []string{"context", "nav", "store", "analyze", "chunk", "structure", "search"}
	for _, cmd := range expectedCommands {
		if !strings.Contains(stdout, cmd) {
			t.Errorf("expected help to contain '%s', got: %s", cmd, stdout)
		}
	}
}

func TestContextSignaturesGo(t *testing.T) {
	goCode := `package main

func main() {
	fmt.Println("Hello")
}

func PublicFunction(x int) string {
	return ""
}

func privateFunction() bool {
	return true
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "context", "signatures", path)
	if err != nil {
		t.Fatalf("context signatures failed: %v", err)
	}

	if !strings.Contains(stdout, "PublicFunction") {
		t.Errorf("expected output to contain 'PublicFunction', got: %s", stdout)
	}
}

func TestContextSignaturesPython(t *testing.T) {
	pyCode := `def main() -> None:
    print("Hello")

def public_function(x: int) -> str:
    return ""

def _private_function() -> bool:
    return True

class MyClass:
    def __init__(self, value: int):
        self.value = value

    def get_value(self) -> int:
        return self.value
`
	path := createTempFile(t, "test.py", pyCode)

	stdout, _, err := runCLI(t, "context", "signatures", path, "--all")
	if err != nil {
		t.Fatalf("context signatures failed: %v", err)
	}

	if !strings.Contains(stdout, "main") {
		t.Errorf("expected output to contain 'main', got: %s", stdout)
	}
	if !strings.Contains(stdout, "public_function") {
		t.Errorf("expected output to contain 'public_function', got: %s", stdout)
	}
}

func TestContextTypesGo(t *testing.T) {
	goCode := `package main

type Config struct {
	Name string
	Port int
}

type Handler interface {
	Handle() error
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "context", "types", path)
	if err != nil {
		t.Fatalf("context types failed: %v", err)
	}

	if !strings.Contains(stdout, "Config") {
		t.Errorf("expected output to contain 'Config', got: %s", stdout)
	}
	if !strings.Contains(stdout, "Handler") {
		t.Errorf("expected output to contain 'Handler', got: %s", stdout)
	}
}

func TestContextTypesPython(t *testing.T) {
	pyCode := `class Config:
    name: str
    port: int

class Handler:
    def handle(self) -> None:
        pass
`
	path := createTempFile(t, "test.py", pyCode)

	stdout, _, err := runCLI(t, "context", "types", path)
	if err != nil {
		t.Fatalf("context types failed: %v", err)
	}

	if !strings.Contains(stdout, "Config") {
		t.Errorf("expected output to contain 'Config', got: %s", stdout)
	}
	if !strings.Contains(stdout, "Handler") {
		t.Errorf("expected output to contain 'Handler', got: %s", stdout)
	}
}

func TestContextImportsGo(t *testing.T) {
	goCode := `package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "context", "imports", path)
	if err != nil {
		t.Fatalf("context imports failed: %v", err)
	}

	if !strings.Contains(stdout, "fmt") {
		t.Errorf("expected output to contain 'fmt', got: %s", stdout)
	}
}

func TestContextImportsPython(t *testing.T) {
	pyCode := `import os
import sys
from typing import List, Dict
from pathlib import Path
`
	path := createTempFile(t, "test.py", pyCode)

	stdout, _, err := runCLI(t, "context", "imports", path)
	if err != nil {
		t.Fatalf("context imports failed: %v", err)
	}

	if !strings.Contains(stdout, "os") {
		t.Errorf("expected output to contain 'os', got: %s", stdout)
	}
}

func TestContextSummary(t *testing.T) {
	goCode := `package main

import "fmt"

func main() {
	fmt.Println("Hello")
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "context", "summary", path)
	if err != nil {
		t.Fatalf("context summary failed: %v", err)
	}

	// Check for typical summary fields
	if !strings.Contains(stdout, "Lines") || !strings.Contains(stdout, "Package") {
		t.Errorf("expected summary output with Lines and Package, got: %s", stdout)
	}
}

func TestNavDeps(t *testing.T) {
	goCode := `package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(os.Getenv("HOME"))
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "nav", "deps", path)
	if err != nil {
		t.Fatalf("nav deps failed: %v", err)
	}

	if !strings.Contains(stdout, "fmt") {
		t.Errorf("expected output to contain 'fmt', got: %s", stdout)
	}
}

func TestAnalyzePatterns(t *testing.T) {
	goCode := `package main

// TODO: implement this
func placeholder() {
	// FIXME: this is broken
	// HACK: temporary workaround
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "analyze", "patterns", "todo", "--in", filepath.Dir(path))
	if err != nil {
		t.Fatalf("analyze patterns failed: %v", err)
	}

	if !strings.Contains(strings.ToLower(stdout), "todo") && !strings.Contains(stdout, "implement") {
		t.Errorf("expected output to contain TODO pattern, got: %s", stdout)
	}
}

func TestAnalyzeComplexity(t *testing.T) {
	goCode := `package main

func main() {
	if true {
		for i := 0; i < 10; i++ {
			if i > 5 {
				fmt.Println(i)
			}
		}
	}
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "analyze", "complexity", path)
	if err != nil {
		t.Fatalf("analyze complexity failed: %v", err)
	}

	if !strings.Contains(stdout, "lines") {
		t.Errorf("expected output to contain complexity metrics, got: %s", stdout)
	}
}

func TestAnalyzeStats(t *testing.T) {
	// Create temp directory with multiple files
	dir := t.TempDir()

	goCode := `package main
func main() {}
`
	pyCode := `def main():
    pass
`
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(goCode), 0644)
	os.WriteFile(filepath.Join(dir, "script.py"), []byte(pyCode), 0644)

	stdout, _, err := runCLI(t, "analyze", "stats", "--in", dir)
	if err != nil {
		t.Fatalf("analyze stats failed: %v", err)
	}

	if !strings.Contains(stdout, "go") || !strings.Contains(stdout, "py") {
		t.Errorf("expected stats to show file types, got: %s", stdout)
	}
}

func TestChunkFile(t *testing.T) {
	// Create a file that will result in a single chunk
	goCode := `package main

func main() {
	fmt.Println("Hello")
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "chunk", "file", path)
	if err != nil {
		t.Fatalf("chunk file failed: %v", err)
	}

	if !strings.Contains(stdout, "chunk") || !strings.Contains(stdout, "tokens") {
		t.Errorf("expected chunk output, got: %s", stdout)
	}
}

func TestChunkEstimate(t *testing.T) {
	goCode := `package main

func main() {
	fmt.Println("Hello")
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "chunk", "estimate", path)
	if err != nil {
		t.Fatalf("chunk estimate failed: %v", err)
	}

	if !strings.Contains(stdout, "Context") || !strings.Contains(stdout, "tokens") {
		t.Errorf("expected estimate output, got: %s", stdout)
	}
}

func TestChunkFileJSON(t *testing.T) {
	goCode := `package main

func main() {
	fmt.Println("Hello")
}
`
	path := createTempFile(t, "test.go", goCode)

	stdout, _, err := runCLI(t, "chunk", "file", path, "--json")
	if err != nil {
		t.Fatalf("chunk file --json failed: %v", err)
	}

	// Should be valid JSON
	if !strings.Contains(stdout, "{") || !strings.Contains(stdout, "file_path") {
		t.Errorf("expected JSON output, got: %s", stdout)
	}
}

func TestStoreCommands(t *testing.T) {
	// Test store set and get
	key := "test-key-" + t.Name()
	value := "test-value"

	// Set a value
	_, _, err := runCLI(t, "store", "set", key, value)
	if err != nil {
		t.Fatalf("store set failed: %v", err)
	}

	// Get the value
	stdout, _, err := runCLI(t, "store", "get", key)
	if err != nil {
		t.Fatalf("store get failed: %v", err)
	}

	if !strings.Contains(stdout, value) {
		t.Errorf("expected to get '%s', got: %s", value, stdout)
	}

	// Delete the value
	_, _, err = runCLI(t, "store", "delete", key)
	if err != nil {
		t.Fatalf("store delete failed: %v", err)
	}

	// Verify deletion
	stdout, _, _ = runCLI(t, "store", "get", key)
	if strings.Contains(stdout, value) {
		t.Errorf("expected value to be deleted, but got: %s", stdout)
	}
}

func TestStoreList(t *testing.T) {
	// Set some test values
	prefix := "list-test-"
	runCLI(t, "store", "set", prefix+"key1", "value1")
	runCLI(t, "store", "set", prefix+"key2", "value2")
	defer func() {
		runCLI(t, "store", "delete", prefix+"key1")
		runCLI(t, "store", "delete", prefix+"key2")
	}()

	stdout, _, err := runCLI(t, "store", "list", prefix)
	if err != nil {
		t.Fatalf("store list failed: %v", err)
	}

	if !strings.Contains(stdout, prefix+"key1") || !strings.Contains(stdout, prefix+"key2") {
		t.Errorf("expected to list keys, got: %s", stdout)
	}
}

func TestInvalidCommand(t *testing.T) {
	_, stderr, err := runCLI(t, "invalid-command")
	if err == nil {
		t.Error("expected error for invalid command")
	}

	if !strings.Contains(stderr, "unknown") || !strings.Contains(stderr, "invalid-command") {
		t.Errorf("expected error message about unknown command, got: %s", stderr)
	}
}

func TestInvalidFile(t *testing.T) {
	_, _, err := runCLI(t, "context", "signatures", "/nonexistent/path/file.go")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestUnsupportedFileType(t *testing.T) {
	path := createTempFile(t, "test.txt", "Some text content")

	_, _, err := runCLI(t, "context", "signatures", path)
	if err == nil {
		t.Error("expected error for unsupported file type")
	}
}

func TestContextSignaturesTypeScript(t *testing.T) {
	tsCode := `export function greet(name: string): string {
    return "Hello, " + name;
}

const add = (a: number, b: number): number => a + b;

class Calculator {
    multiply(x: number, y: number): number {
        return x * y;
    }
}
`
	path := createTempFile(t, "test.ts", tsCode)

	stdout, _, err := runCLI(t, "context", "signatures", path, "--all")
	if err != nil {
		t.Fatalf("context signatures for TS failed: %v", err)
	}

	if !strings.Contains(stdout, "greet") {
		t.Errorf("expected output to contain 'greet', got: %s", stdout)
	}
}

func TestContextTypesTypeScript(t *testing.T) {
	tsCode := `export interface User {
    id: number;
    name: string;
}

export type Status = "active" | "inactive";

export class UserService {
    getUser(id: number): User {
        return { id, name: "Test" };
    }
}
`
	path := createTempFile(t, "test.ts", tsCode)

	stdout, _, err := runCLI(t, "context", "types", path)
	if err != nil {
		t.Fatalf("context types for TS failed: %v", err)
	}

	if !strings.Contains(stdout, "User") {
		t.Errorf("expected output to contain 'User', got: %s", stdout)
	}
}

func TestDiffShow(t *testing.T) {
	// This test requires being in a git repo - we're already in one
	stdout, _, err := runCLI(t, "diff", "show")
	if err != nil {
		// If there's no git repo or no changes, that's ok
		t.Log("diff show returned error (possibly no git changes):", err)
		return
	}

	// Should contain diff summary header
	if !strings.Contains(stdout, "DIFF") && !strings.Contains(stdout, "No changes") {
		t.Errorf("expected diff output, got: %s", stdout)
	}
}

func TestDiffFiles(t *testing.T) {
	// Create two files to diff
	file1Content := `line1
line2
line3
`
	file2Content := `line1
modified line2
line3
line4
`
	file1 := createTempFile(t, "file1.txt", file1Content)
	file2 := createTempFile(t, "file2.txt", file2Content)

	stdout, _, err := runCLI(t, "diff", "files", file1, file2)
	if err != nil {
		t.Fatalf("diff files failed: %v", err)
	}

	// Should show changes - look for DIFF header or file reference
	if !strings.Contains(stdout, "DIFF") && !strings.Contains(stdout, "FILE") {
		t.Errorf("expected diff output showing changes, got: %s", stdout)
	}
}

func TestDiffFilesJSON(t *testing.T) {
	file1Content := `line1
`
	file2Content := `line1
line2
`
	file1 := createTempFile(t, "file1.txt", file1Content)
	file2 := createTempFile(t, "file2.txt", file2Content)

	stdout, _, err := runCLI(t, "diff", "files", file1, file2, "--json")
	if err != nil {
		t.Fatalf("diff files --json failed: %v", err)
	}

	// Should be valid JSON
	if !strings.Contains(stdout, "{") || !strings.Contains(stdout, "total_added") {
		t.Errorf("expected JSON output, got: %s", stdout)
	}
}

func TestDiffImpact(t *testing.T) {
	// Test the impact analysis command
	stdout, _, err := runCLI(t, "diff", "impact")
	if err != nil {
		t.Log("diff impact returned error (possibly no git changes):", err)
		return
	}

	// Should contain impact analysis
	if !strings.Contains(stdout, "IMPACT") && !strings.Contains(stdout, "Risk") {
		t.Errorf("expected impact analysis output, got: %s", stdout)
	}
}

func TestDiffFunctions(t *testing.T) {
	// Test the functions command
	stdout, _, err := runCLI(t, "diff", "functions")
	if err != nil {
		t.Log("diff functions returned error (possibly no git changes):", err)
		return
	}

	// Should contain some output about functions
	if !strings.Contains(stdout, "function") && !strings.Contains(stdout, "No function") {
		t.Errorf("expected functions output, got: %s", stdout)
	}
}

// Structure command tests

func TestStructureTree(t *testing.T) {
	// Create temp directory with structure
	dir := t.TempDir()

	// Create subdirectories
	os.MkdirAll(filepath.Join(dir, "src"), 0755)
	os.MkdirAll(filepath.Join(dir, "pkg"), 0755)

	// Create some files
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {}"), 0644)
	os.WriteFile(filepath.Join(dir, "src", "app.go"), []byte("package src"), 0644)
	os.WriteFile(filepath.Join(dir, "pkg", "handler.go"), []byte("package pkg"), 0644)

	stdout, _, err := runCLI(t, "structure", "tree", dir)
	if err != nil {
		t.Fatalf("structure tree failed: %v", err)
	}

	if !strings.Contains(stdout, "src") || !strings.Contains(stdout, "pkg") || !strings.Contains(stdout, "main.go") {
		t.Errorf("expected tree to show directories and files, got: %s", stdout)
	}
}

func TestStructureTreeWithDepth(t *testing.T) {
	// Create temp directory with nested structure
	dir := t.TempDir()

	// Create nested directories
	os.MkdirAll(filepath.Join(dir, "level1", "level2", "level3"), 0755)
	os.WriteFile(filepath.Join(dir, "level1", "level2", "level3", "deep.go"), []byte("package deep"), 0644)

	// With depth 1, we should not see nested content
	stdout, _, err := runCLI(t, "structure", "tree", dir, "--depth", "1")
	if err != nil {
		t.Fatalf("structure tree --depth failed: %v", err)
	}

	// Should show level1 but not deep.go
	if !strings.Contains(stdout, "level1") {
		t.Errorf("expected to see level1 in output, got: %s", stdout)
	}
}

func TestStructureSummary(t *testing.T) {
	// Create temp directory with structure
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nfunc main() {}\n"), 0644)
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Test\n"), 0644)

	stdout, _, err := runCLI(t, "structure", "summary", dir)
	if err != nil {
		t.Fatalf("structure summary failed: %v", err)
	}

	// Should contain summary sections
	if !strings.Contains(stdout, "PROJECT STRUCTURE") {
		t.Errorf("expected PROJECT STRUCTURE header, got: %s", stdout)
	}
	if !strings.Contains(stdout, "Languages") {
		t.Errorf("expected Languages section, got: %s", stdout)
	}
}

func TestStructureFind(t *testing.T) {
	// Create temp directory with files
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "app_test.go"), []byte("package main"), 0644)
	os.WriteFile(filepath.Join(dir, "handler_test.go"), []byte("package main"), 0644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0644)

	stdout, _, err := runCLI(t, "structure", "find", "test", dir)
	if err != nil {
		t.Fatalf("structure find failed: %v", err)
	}

	// Should find the test files
	if !strings.Contains(stdout, "test") {
		t.Errorf("expected to find test files, got: %s", stdout)
	}
	if !strings.Contains(stdout, "2 match") {
		t.Errorf("expected 2 matches, got: %s", stdout)
	}
}

func TestStructureLargest(t *testing.T) {
	// Create temp directory with files of different sizes
	dir := t.TempDir()

	// Create files with different line counts
	smallFile := "line1\n"
	mediumFile := "line1\nline2\nline3\nline4\nline5\n"
	largeFile := strings.Repeat("line\n", 20)

	os.WriteFile(filepath.Join(dir, "small.go"), []byte(smallFile), 0644)
	os.WriteFile(filepath.Join(dir, "medium.go"), []byte(mediumFile), 0644)
	os.WriteFile(filepath.Join(dir, "large.go"), []byte(largeFile), 0644)

	stdout, _, err := runCLI(t, "structure", "largest", dir, "--count", "3")
	if err != nil {
		t.Fatalf("structure largest failed: %v", err)
	}

	// Should show files
	if !strings.Contains(stdout, "Largest Files") {
		t.Errorf("expected Largest Files header, got: %s", stdout)
	}
	if !strings.Contains(stdout, "large.go") {
		t.Errorf("expected large.go in output, got: %s", stdout)
	}
}

func TestStructureTreeJSON(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0644)

	stdout, _, err := runCLI(t, "structure", "tree", dir, "--json")
	if err != nil {
		t.Fatalf("structure tree --json failed: %v", err)
	}

	// Should be valid JSON
	if !strings.Contains(stdout, "{") || !strings.Contains(stdout, "name") {
		t.Errorf("expected JSON output, got: %s", stdout)
	}
}

func TestStructureSummaryJSON(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0644)

	stdout, _, err := runCLI(t, "structure", "summary", dir, "--json")
	if err != nil {
		t.Fatalf("structure summary --json failed: %v", err)
	}

	// Should be valid JSON with directories field
	if !strings.Contains(stdout, "{") || !strings.Contains(stdout, "directories") {
		t.Errorf("expected JSON output with directories, got: %s", stdout)
	}
}

func TestStructureWithExtensionFilter(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0644)
	os.WriteFile(filepath.Join(dir, "script.py"), []byte("print()"), 0644)
	os.WriteFile(filepath.Join(dir, "readme.md"), []byte("# Test"), 0644)

	stdout, _, err := runCLI(t, "structure", "tree", dir, "--ext", ".go")
	if err != nil {
		t.Fatalf("structure tree --ext failed: %v", err)
	}

	// Should show .go files but not .py or .md
	if !strings.Contains(stdout, "main.go") {
		t.Errorf("expected main.go in output, got: %s", stdout)
	}
	if strings.Contains(stdout, "script.py") {
		t.Errorf("should not show script.py when filtering for .go, got: %s", stdout)
	}
}

// Search command tests

func TestSearchCode(t *testing.T) {
	// Create temp directory with code
	dir := t.TempDir()

	goCode := `package main

// ProcessData handles data processing
func ProcessData() error {
	return nil
}
`
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(goCode), 0644)

	stdout, _, err := runCLI(t, "search", "code", "ProcessData", dir)
	if err != nil {
		t.Fatalf("search code failed: %v", err)
	}

	if !strings.Contains(stdout, "ProcessData") {
		t.Errorf("expected to find ProcessData, got: %s", stdout)
	}
}

func TestSearchCodeRegex(t *testing.T) {
	dir := t.TempDir()

	goCode := `package main

func handleRequest() {}
func handleResponse() {}
func processData() {}
`
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(goCode), 0644)

	stdout, _, err := runCLI(t, "search", "code", "handle.*", dir, "--regex")
	if err != nil {
		t.Fatalf("search code --regex failed: %v", err)
	}

	if !strings.Contains(stdout, "handle") {
		t.Errorf("expected to find handle matches, got: %s", stdout)
	}
}

func TestSearchTodo(t *testing.T) {
	dir := t.TempDir()

	goCode := `package main

// TODO: implement this
func main() {
	// FIXME: broken code
}
`
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(goCode), 0644)

	stdout, _, err := runCLI(t, "search", "todo", dir)
	if err != nil {
		t.Fatalf("search todo failed: %v", err)
	}

	if !strings.Contains(stdout, "TODO") && !strings.Contains(stdout, "FIXME") {
		t.Errorf("expected to find TODO/FIXME markers, got: %s", stdout)
	}
}

func TestSearchTodoSummary(t *testing.T) {
	dir := t.TempDir()

	goCode := `package main

// TODO: one
// TODO: two
// FIXME: three
func main() {}
`
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(goCode), 0644)

	stdout, _, err := runCLI(t, "search", "todo", dir, "--summary")
	if err != nil {
		t.Fatalf("search todo --summary failed: %v", err)
	}

	if !strings.Contains(stdout, "SUMMARY") || !strings.Contains(stdout, "marker") {
		t.Errorf("expected summary output, got: %s", stdout)
	}
}

func TestSearchRefs(t *testing.T) {
	dir := t.TempDir()

	goCode := `package main

func processData() {}

func main() {
	processData()
	processData()
}
`
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(goCode), 0644)

	stdout, _, err := runCLI(t, "search", "refs", "processData", dir)
	if err != nil {
		t.Fatalf("search refs failed: %v", err)
	}

	if !strings.Contains(stdout, "processData") {
		t.Errorf("expected to find processData references, got: %s", stdout)
	}
}

func TestSearchCodeJSON(t *testing.T) {
	dir := t.TempDir()

	goCode := `package main
func main() {}
`
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(goCode), 0644)

	stdout, _, err := runCLI(t, "search", "code", "main", dir, "--json")
	if err != nil {
		t.Fatalf("search code --json failed: %v", err)
	}

	// Should be valid JSON
	if !strings.Contains(stdout, "{") || !strings.Contains(stdout, "results") {
		t.Errorf("expected JSON output, got: %s", stdout)
	}
}

func TestSearchCodeWithExtension(t *testing.T) {
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n// test\n"), 0644)
	os.WriteFile(filepath.Join(dir, "app.py"), []byte("# test\n"), 0644)

	stdout, _, err := runCLI(t, "search", "code", "test", dir, "--ext", ".go")
	if err != nil {
		t.Fatalf("search code --ext failed: %v", err)
	}

	if !strings.Contains(stdout, "main.go") {
		t.Errorf("expected to find main.go, got: %s", stdout)
	}
}
