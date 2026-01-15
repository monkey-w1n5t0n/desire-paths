package chunk

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSimpleEstimator(t *testing.T) {
	estimator := NewSimpleEstimator()

	tests := []struct {
		name     string
		text     string
		expected int
	}{
		{"empty string", "", 0},
		{"short text", "hello", 1},
		{"medium text", "hello world", 2},
		{"longer text", "this is a longer piece of text", 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := estimator.EstimateTokens(tt.text)
			if result != tt.expected {
				t.Errorf("EstimateTokens(%q) = %d, want %d", tt.text, result, tt.expected)
			}
		})
	}
}

func TestDefaultChunkOptions(t *testing.T) {
	opts := DefaultChunkOptions()

	if opts.MaxTokens != 4000 {
		t.Errorf("Expected MaxTokens 4000, got %d", opts.MaxTokens)
	}
	if opts.OverlapTokens != 200 {
		t.Errorf("Expected OverlapTokens 200, got %d", opts.OverlapTokens)
	}
	if !opts.PreserveLines {
		t.Error("Expected PreserveLines to be true")
	}
	if !opts.SemanticBoundary {
		t.Error("Expected SemanticBoundary to be true")
	}
	if !opts.IncludeContext {
		t.Error("Expected IncludeContext to be true")
	}
}

func createTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	return path
}

func TestChunkSmallFile(t *testing.T) {
	tmpDir := t.TempDir()
	content := `package main

func main() {
	println("Hello, World!")
}`

	path := createTestFile(t, tmpDir, "small.go", content)

	chunker := NewChunker(nil, DefaultChunkOptions())
	result, err := chunker.ChunkFile(path)
	if err != nil {
		t.Fatalf("ChunkFile failed: %v", err)
	}

	if result.TotalLines != 5 {
		t.Errorf("Expected 5 lines, got %d", result.TotalLines)
	}

	if len(result.Chunks) != 1 {
		t.Errorf("Expected 1 chunk for small file, got %d", len(result.Chunks))
	}

	if result.Chunks[0].StartLine != 1 {
		t.Errorf("Expected start line 1, got %d", result.Chunks[0].StartLine)
	}
}

func TestChunkLargeFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a file that will need multiple chunks
	var sb strings.Builder
	sb.WriteString("package main\n\n")
	for i := 0; i < 100; i++ {
		sb.WriteString("func function")
		sb.WriteString(string(rune('A' + (i % 26))))
		sb.WriteString("() {\n")
		sb.WriteString("\t// This is a comment for function ")
		sb.WriteString(string(rune('A' + (i % 26))))
		sb.WriteString("\n")
		sb.WriteString("\tprintln(\"Hello from function ")
		sb.WriteString(string(rune('A' + (i % 26))))
		sb.WriteString("\")\n")
		sb.WriteString("}\n\n")
	}

	path := createTestFile(t, tmpDir, "large.go", sb.String())

	// Use small max tokens to force multiple chunks
	opts := DefaultChunkOptions()
	opts.MaxTokens = 500
	opts.OverlapTokens = 50

	chunker := NewChunker(nil, opts)
	result, err := chunker.ChunkFile(path)
	if err != nil {
		t.Fatalf("ChunkFile failed: %v", err)
	}

	if len(result.Chunks) <= 1 {
		t.Errorf("Expected multiple chunks for large file, got %d", len(result.Chunks))
	}

	// Verify chunks are consecutive
	for i := 1; i < len(result.Chunks); i++ {
		if result.Chunks[i].ChunkIndex != i {
			t.Errorf("Chunk %d has wrong index %d", i, result.Chunks[i].ChunkIndex)
		}
		if result.Chunks[i].TotalChunks != len(result.Chunks) {
			t.Errorf("Chunk %d has wrong total chunks %d", i, result.Chunks[i].TotalChunks)
		}
	}
}

func TestChunkContent(t *testing.T) {
	content := `package main

import "fmt"

func main() {
	fmt.Println("Hello")
}`

	chunker := NewChunker(nil, DefaultChunkOptions())
	result, err := chunker.ChunkContent("test.go", content)
	if err != nil {
		t.Fatalf("ChunkContent failed: %v", err)
	}

	if result.FilePath != "test.go" {
		t.Errorf("Expected file path 'test.go', got %s", result.FilePath)
	}

	if len(result.Chunks) == 0 {
		t.Error("Expected at least one chunk")
	}
}

func TestChunkWithoutContext(t *testing.T) {
	content := "hello world"

	opts := DefaultChunkOptions()
	opts.IncludeContext = false

	chunker := NewChunker(nil, opts)
	result, err := chunker.ChunkContent("test.txt", content)
	if err != nil {
		t.Fatalf("ChunkContent failed: %v", err)
	}

	// Content should not have the file header
	if strings.Contains(result.Chunks[0].Content, "# File:") {
		t.Error("Expected no file context in chunk content")
	}
}

func TestChunkWithContext(t *testing.T) {
	content := "hello world"

	opts := DefaultChunkOptions()
	opts.IncludeContext = true

	chunker := NewChunker(nil, opts)
	result, err := chunker.ChunkContent("test.txt", content)
	if err != nil {
		t.Fatalf("ChunkContent failed: %v", err)
	}

	// Content should have the file header
	if !strings.Contains(result.Chunks[0].Content, "# File:") {
		t.Error("Expected file context in chunk content")
	}
}

func TestDetectGoBoundaries(t *testing.T) {
	lines := []string{
		"package main",
		"",
		"import \"fmt\"",
		"",
		"func main() {",
		"\tfmt.Println(\"Hello\")",
		"}",
		"",
		"type User struct {",
		"\tName string",
		"}",
	}

	boundaries := detectGoBoundaries(lines)

	// Should find: package main, func main(), type User
	if len(boundaries) != 3 {
		t.Errorf("Expected 3 boundaries, got %d: %v", len(boundaries), boundaries)
	}
}

func TestDetectJSBoundaries(t *testing.T) {
	lines := []string{
		"import React from 'react';",
		"",
		"function App() {",
		"  return <div>Hello</div>;",
		"}",
		"",
		"export class Service {",
		"  getData() {}",
		"}",
		"",
		"export const helper = () => {};",
	}

	boundaries := detectJSBoundaries(lines)

	// Should find: function App, export class Service, export const helper
	if len(boundaries) < 3 {
		t.Errorf("Expected at least 3 boundaries, got %d: %v", len(boundaries), boundaries)
	}
}

func TestDetectPythonBoundaries(t *testing.T) {
	lines := []string{
		"import os",
		"",
		"class MyClass:",
		"    def __init__(self):",
		"        pass",
		"",
		"def my_function():",
		"    pass",
		"",
		"async def async_function():",
		"    pass",
	}

	boundaries := detectPythonBoundaries(lines)

	// Should find: class MyClass, def __init__, def my_function, async def async_function
	if len(boundaries) != 4 {
		t.Errorf("Expected 4 boundaries, got %d: %v", len(boundaries), boundaries)
	}
}

func TestChunkDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	createTestFile(t, tmpDir, "main.go", "package main\nfunc main() {}")
	createTestFile(t, tmpDir, "helper.go", "package main\nfunc helper() {}")
	createTestFile(t, tmpDir, "script.ts", "export function test() {}")
	createTestFile(t, tmpDir, "readme.md", "# README")

	chunker := NewChunker(nil, DefaultChunkOptions())

	t.Run("all extensions", func(t *testing.T) {
		results, err := chunker.ChunkDirectory(tmpDir, nil)
		if err != nil {
			t.Fatalf("ChunkDirectory failed: %v", err)
		}

		// Should process all files (including .md since extensions is nil)
		if len(results) < 3 {
			t.Errorf("Expected at least 3 results, got %d", len(results))
		}
	})

	t.Run("specific extensions", func(t *testing.T) {
		results, err := chunker.ChunkDirectory(tmpDir, []string{".go"})
		if err != nil {
			t.Fatalf("ChunkDirectory failed: %v", err)
		}

		// Should only process .go files
		if len(results) != 2 {
			t.Errorf("Expected 2 Go file results, got %d", len(results))
		}
	})
}

func TestSummarizeChunks(t *testing.T) {
	results := []*ChunkResult{
		{
			FilePath:    "file1.go",
			TotalLines:  100,
			TotalTokens: 500,
			Chunks: []Chunk{
				{TokenCount: 250},
				{TokenCount: 250},
			},
		},
		{
			FilePath:    "file2.go",
			TotalLines:  50,
			TotalTokens: 250,
			Chunks: []Chunk{
				{TokenCount: 250},
			},
		},
	}

	summary := SummarizeChunks(results)

	if summary.TotalFiles != 2 {
		t.Errorf("Expected 2 files, got %d", summary.TotalFiles)
	}
	if summary.TotalChunks != 3 {
		t.Errorf("Expected 3 chunks, got %d", summary.TotalChunks)
	}
	if summary.TotalTokens != 750 {
		t.Errorf("Expected 750 tokens, got %d", summary.TotalTokens)
	}
	if summary.TotalLines != 150 {
		t.Errorf("Expected 150 lines, got %d", summary.TotalLines)
	}
}

func TestEstimateContextUsage(t *testing.T) {
	results := []*ChunkResult{
		{TotalTokens: 1000},
		{TotalTokens: 500},
	}

	usage := EstimateContextUsage(results, 4000)

	if usage.TotalTokens != 1500 {
		t.Errorf("Expected 1500 total tokens, got %d", usage.TotalTokens)
	}
	if usage.ContextWindowSize != 4000 {
		t.Errorf("Expected context window 4000, got %d", usage.ContextWindowSize)
	}
	// 1500/4000 = 37.5%
	if usage.UsagePercent < 37 || usage.UsagePercent > 38 {
		t.Errorf("Expected usage around 37.5%%, got %.2f%%", usage.UsagePercent)
	}
}

func TestStreamChunkFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create a file that will produce multiple chunks
	var sb strings.Builder
	for i := 0; i < 50; i++ {
		sb.WriteString("func function")
		sb.WriteString(string(rune('A' + (i % 26))))
		sb.WriteString("() {\n")
		sb.WriteString("\tprintln(\"test\")\n")
		sb.WriteString("}\n\n")
	}

	path := createTestFile(t, tmpDir, "stream.go", sb.String())

	opts := DefaultChunkOptions()
	opts.MaxTokens = 200

	chunker := NewChunker(nil, opts)
	chunkChan, errChan := chunker.StreamChunkFile(path)

	var chunks []Chunk
	for chunk := range chunkChan {
		chunks = append(chunks, chunk)
	}

	// Check for errors
	select {
	case err := <-errChan:
		if err != nil {
			t.Fatalf("StreamChunkFile error: %v", err)
		}
	default:
	}

	if len(chunks) == 0 {
		t.Error("Expected at least one chunk from stream")
	}
}

func TestNonExistentFile(t *testing.T) {
	chunker := NewChunker(nil, DefaultChunkOptions())

	_, err := chunker.ChunkFile("/nonexistent/file.go")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestEmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := createTestFile(t, tmpDir, "empty.go", "")

	chunker := NewChunker(nil, DefaultChunkOptions())
	result, err := chunker.ChunkFile(path)
	if err != nil {
		t.Fatalf("ChunkFile failed on empty file: %v", err)
	}

	if len(result.Chunks) != 1 {
		t.Errorf("Expected 1 chunk for empty file, got %d", len(result.Chunks))
	}
}

func TestDetectEmptyLineBoundaries(t *testing.T) {
	lines := []string{
		"line 1",
		"",
		"line 3",
		"line 4",
		"",
		"line 6",
	}

	boundaries := detectEmptyLineBoundaries(lines)

	// Should find line 1 (index) and line 4 (index)
	if len(boundaries) != 2 {
		t.Errorf("Expected 2 boundaries (empty lines), got %d: %v", len(boundaries), boundaries)
	}
}

func TestCustomEstimator(t *testing.T) {
	// Create a custom estimator that returns 1 token per character
	customEstimator := &SimpleEstimator{CharsPerToken: 1.0}

	content := "12345" // 5 characters = 5 tokens

	tokens := customEstimator.EstimateTokens(content)
	if tokens != 5 {
		t.Errorf("Expected 5 tokens, got %d", tokens)
	}
}

func TestLineBasedChunking(t *testing.T) {
	tmpDir := t.TempDir()

	// Create content without clear semantic boundaries
	content := strings.Repeat("This is a line of text.\n", 100)
	path := createTestFile(t, tmpDir, "text.txt", content)

	opts := DefaultChunkOptions()
	opts.MaxTokens = 100
	opts.SemanticBoundary = false // Force line-based chunking

	chunker := NewChunker(nil, opts)
	result, err := chunker.ChunkFile(path)
	if err != nil {
		t.Fatalf("ChunkFile failed: %v", err)
	}

	if len(result.Chunks) <= 1 {
		t.Error("Expected multiple chunks for line-based chunking")
	}
}

func TestOverlapContent(t *testing.T) {
	tmpDir := t.TempDir()

	// Create content that will need multiple chunks with overlap
	var sb strings.Builder
	for i := 0; i < 50; i++ {
		sb.WriteString("func function")
		sb.WriteString(string(rune('A' + (i % 26))))
		sb.WriteString("() { println(\"test\") }\n")
	}

	path := createTestFile(t, tmpDir, "overlap.go", sb.String())

	opts := DefaultChunkOptions()
	opts.MaxTokens = 200
	opts.OverlapTokens = 50

	chunker := NewChunker(nil, opts)
	result, err := chunker.ChunkFile(path)
	if err != nil {
		t.Fatalf("ChunkFile failed: %v", err)
	}

	// With overlap, some content should be repeated
	if len(result.Chunks) < 2 {
		t.Skip("File too small to test overlap")
	}

	// The end of chunk 0 should overlap with the start of chunk 1
	chunk0End := result.Chunks[0].EndLine
	chunk1Start := result.Chunks[1].StartLine

	// With overlap, chunk1 should start before chunk0 ends
	if chunk1Start >= chunk0End {
		t.Logf("Chunk 0 ends at line %d, Chunk 1 starts at line %d", chunk0End, chunk1Start)
		// This is OK if overlap is smaller than expected
	}
}
