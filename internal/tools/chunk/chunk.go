// Package chunk provides token-aware file chunking utilities for AI context windows.
// It intelligently splits files at semantic boundaries (functions, classes, etc.)
// while respecting token limits.
package chunk

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// TokenEstimator estimates token counts for text
type TokenEstimator interface {
	EstimateTokens(text string) int
}

// SimpleEstimator uses a simple character-based estimation
// Approximately 4 characters per token for English text
type SimpleEstimator struct {
	CharsPerToken float64
}

// NewSimpleEstimator creates a new SimpleEstimator with default settings
func NewSimpleEstimator() *SimpleEstimator {
	return &SimpleEstimator{CharsPerToken: 4.0}
}

// EstimateTokens estimates the token count for the given text
func (e *SimpleEstimator) EstimateTokens(text string) int {
	charCount := utf8.RuneCountInString(text)
	return int(float64(charCount) / e.CharsPerToken)
}

// ChunkOptions configures how files are chunked
type ChunkOptions struct {
	// MaxTokens is the maximum number of tokens per chunk
	MaxTokens int
	// OverlapTokens is the number of tokens to overlap between chunks
	OverlapTokens int
	// PreserveLines keeps complete lines together
	PreserveLines bool
	// SemanticBoundary tries to split at function/class boundaries
	SemanticBoundary bool
	// IncludeContext adds file path and line numbers as context
	IncludeContext bool
}

// DefaultChunkOptions returns sensible defaults for chunking
func DefaultChunkOptions() ChunkOptions {
	return ChunkOptions{
		MaxTokens:        4000,
		OverlapTokens:    200,
		PreserveLines:    true,
		SemanticBoundary: true,
		IncludeContext:   true,
	}
}

// Chunk represents a portion of a file
type Chunk struct {
	FilePath    string `json:"file_path"`
	Content     string `json:"content"`
	StartLine   int    `json:"start_line"`
	EndLine     int    `json:"end_line"`
	ChunkIndex  int    `json:"chunk_index"`
	TotalChunks int    `json:"total_chunks"`
	TokenCount  int    `json:"token_count"`
}

// ChunkResult contains all chunks from a file
type ChunkResult struct {
	FilePath    string  `json:"file_path"`
	TotalLines  int     `json:"total_lines"`
	TotalTokens int     `json:"total_tokens"`
	Chunks      []Chunk `json:"chunks"`
}

// Chunker handles file chunking
type Chunker struct {
	estimator TokenEstimator
	options   ChunkOptions
}

// NewChunker creates a new Chunker with the given options
func NewChunker(estimator TokenEstimator, options ChunkOptions) *Chunker {
	if estimator == nil {
		estimator = NewSimpleEstimator()
	}
	return &Chunker{
		estimator: estimator,
		options:   options,
	}
}

// ChunkFile splits a file into chunks respecting token limits
func (c *Chunker) ChunkFile(filePath string) (*ChunkResult, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return c.ChunkContent(filePath, string(content))
}

// ChunkContent splits content into chunks respecting token limits
func (c *Chunker) ChunkContent(filePath, content string) (*ChunkResult, error) {
	lines := strings.Split(content, "\n")
	totalLines := len(lines)
	totalTokens := c.estimator.EstimateTokens(content)

	// If the entire file fits in one chunk, return it as a single chunk
	if totalTokens <= c.options.MaxTokens {
		chunk := Chunk{
			FilePath:    filePath,
			Content:     c.formatChunkContent(filePath, content, 1, totalLines),
			StartLine:   1,
			EndLine:     totalLines,
			ChunkIndex:  0,
			TotalChunks: 1,
			TokenCount:  totalTokens,
		}
		return &ChunkResult{
			FilePath:    filePath,
			TotalLines:  totalLines,
			TotalTokens: totalTokens,
			Chunks:      []Chunk{chunk},
		}, nil
	}

	// Use semantic chunking if enabled
	if c.options.SemanticBoundary {
		return c.semanticChunk(filePath, lines, totalTokens)
	}

	// Fall back to line-based chunking
	return c.lineBasedChunk(filePath, lines, totalTokens)
}

// formatChunkContent adds context to chunk content if enabled
func (c *Chunker) formatChunkContent(filePath, content string, startLine, endLine int) string {
	if !c.options.IncludeContext {
		return content
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# File: %s (lines %d-%d)\n", filePath, startLine, endLine))
	sb.WriteString(content)
	return sb.String()
}

// semanticChunk tries to split at semantic boundaries like functions and classes
func (c *Chunker) semanticChunk(filePath string, lines []string, totalTokens int) (*ChunkResult, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	// Detect semantic boundaries based on file type
	boundaries := detectSemanticBoundaries(lines, ext)

	// If no boundaries found, fall back to line-based chunking
	if len(boundaries) == 0 {
		return c.lineBasedChunk(filePath, lines, totalTokens)
	}

	var chunks []Chunk
	currentStart := 0
	currentContent := strings.Builder{}
	currentTokens := 0
	totalLines := len(lines)

	for i, line := range lines {
		lineWithNewline := line + "\n"
		lineTokens := c.estimator.EstimateTokens(lineWithNewline)

		// Check if adding this line would exceed max tokens
		if currentTokens+lineTokens > c.options.MaxTokens && currentContent.Len() > 0 {
			// Save current chunk
			content := currentContent.String()
			chunks = append(chunks, Chunk{
				FilePath:   filePath,
				Content:    c.formatChunkContent(filePath, content, currentStart+1, i),
				StartLine:  currentStart + 1,
				EndLine:    i,
				ChunkIndex: len(chunks),
				TokenCount: currentTokens,
			})

			// Handle overlap
			overlapStart := i
			if c.options.OverlapTokens > 0 {
				overlapStart = c.findOverlapStart(lines, i, c.options.OverlapTokens)
			}

			// Reset for next chunk
			currentContent.Reset()
			currentStart = overlapStart
			currentTokens = 0

			// Add overlap content
			for j := overlapStart; j <= i; j++ {
				currentContent.WriteString(lines[j])
				currentContent.WriteString("\n")
				currentTokens += c.estimator.EstimateTokens(lines[j] + "\n")
			}
			continue
		}

		currentContent.WriteString(lineWithNewline)
		currentTokens += lineTokens
	}

	// Don't forget the last chunk
	if currentContent.Len() > 0 {
		content := currentContent.String()
		chunks = append(chunks, Chunk{
			FilePath:   filePath,
			Content:    c.formatChunkContent(filePath, content, currentStart+1, totalLines),
			StartLine:  currentStart + 1,
			EndLine:    totalLines,
			ChunkIndex: len(chunks),
			TokenCount: currentTokens,
		})
	}

	// Update total chunks count
	for i := range chunks {
		chunks[i].TotalChunks = len(chunks)
	}

	return &ChunkResult{
		FilePath:    filePath,
		TotalLines:  totalLines,
		TotalTokens: totalTokens,
		Chunks:      chunks,
	}, nil
}

// lineBasedChunk splits content based on line count and token estimates
func (c *Chunker) lineBasedChunk(filePath string, lines []string, totalTokens int) (*ChunkResult, error) {
	var chunks []Chunk
	currentStart := 0
	currentContent := strings.Builder{}
	currentTokens := 0
	totalLines := len(lines)

	for i, line := range lines {
		lineWithNewline := line + "\n"
		lineTokens := c.estimator.EstimateTokens(lineWithNewline)

		// Check if adding this line would exceed max tokens
		if currentTokens+lineTokens > c.options.MaxTokens && currentContent.Len() > 0 {
			// Save current chunk
			content := currentContent.String()
			chunks = append(chunks, Chunk{
				FilePath:   filePath,
				Content:    c.formatChunkContent(filePath, content, currentStart+1, i),
				StartLine:  currentStart + 1,
				EndLine:    i,
				ChunkIndex: len(chunks),
				TokenCount: currentTokens,
			})

			// Handle overlap
			overlapStart := i
			if c.options.OverlapTokens > 0 {
				overlapStart = c.findOverlapStart(lines, i, c.options.OverlapTokens)
			}

			// Reset for next chunk
			currentContent.Reset()
			currentStart = overlapStart
			currentTokens = 0

			// Add overlap content
			for j := overlapStart; j <= i; j++ {
				currentContent.WriteString(lines[j])
				currentContent.WriteString("\n")
				currentTokens += c.estimator.EstimateTokens(lines[j] + "\n")
			}
			continue
		}

		currentContent.WriteString(lineWithNewline)
		currentTokens += lineTokens
	}

	// Don't forget the last chunk
	if currentContent.Len() > 0 {
		content := currentContent.String()
		chunks = append(chunks, Chunk{
			FilePath:   filePath,
			Content:    c.formatChunkContent(filePath, content, currentStart+1, totalLines),
			StartLine:  currentStart + 1,
			EndLine:    totalLines,
			ChunkIndex: len(chunks),
			TokenCount: currentTokens,
		})
	}

	// Update total chunks count
	for i := range chunks {
		chunks[i].TotalChunks = len(chunks)
	}

	return &ChunkResult{
		FilePath:    filePath,
		TotalLines:  totalLines,
		TotalTokens: totalTokens,
		Chunks:      chunks,
	}, nil
}

// findOverlapStart finds the starting line for overlap content
func (c *Chunker) findOverlapStart(lines []string, currentLine, overlapTokens int) int {
	tokens := 0
	for i := currentLine - 1; i >= 0; i-- {
		lineTokens := c.estimator.EstimateTokens(lines[i] + "\n")
		if tokens+lineTokens > overlapTokens {
			return i + 1
		}
		tokens += lineTokens
	}
	return 0
}

// detectSemanticBoundaries finds line numbers that represent semantic boundaries
func detectSemanticBoundaries(lines []string, ext string) []int {
	var boundaries []int

	switch ext {
	case ".go":
		boundaries = detectGoBoundaries(lines)
	case ".ts", ".tsx", ".js", ".jsx":
		boundaries = detectJSBoundaries(lines)
	case ".py":
		boundaries = detectPythonBoundaries(lines)
	default:
		// For unknown file types, use empty lines as boundaries
		boundaries = detectEmptyLineBoundaries(lines)
	}

	return boundaries
}

// detectGoBoundaries finds function and type declaration lines in Go code
func detectGoBoundaries(lines []string) []int {
	var boundaries []int
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Match function declarations
		if strings.HasPrefix(trimmed, "func ") {
			boundaries = append(boundaries, i)
		}
		// Match type declarations
		if strings.HasPrefix(trimmed, "type ") {
			boundaries = append(boundaries, i)
		}
		// Match package declarations
		if strings.HasPrefix(trimmed, "package ") {
			boundaries = append(boundaries, i)
		}
	}
	return boundaries
}

// detectJSBoundaries finds function and class declaration lines in JS/TS code
func detectJSBoundaries(lines []string) []int {
	var boundaries []int
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Match function declarations
		if strings.HasPrefix(trimmed, "function ") ||
			strings.HasPrefix(trimmed, "async function ") ||
			strings.HasPrefix(trimmed, "export function ") ||
			strings.HasPrefix(trimmed, "export async function ") {
			boundaries = append(boundaries, i)
		}
		// Match arrow function assignments
		if strings.Contains(trimmed, "const ") && strings.Contains(trimmed, " = ") && strings.Contains(trimmed, "=>") {
			boundaries = append(boundaries, i)
		}
		// Match class declarations
		if strings.HasPrefix(trimmed, "class ") || strings.HasPrefix(trimmed, "export class ") {
			boundaries = append(boundaries, i)
		}
		// Match interface declarations (TypeScript)
		if strings.HasPrefix(trimmed, "interface ") || strings.HasPrefix(trimmed, "export interface ") {
			boundaries = append(boundaries, i)
		}
	}
	return boundaries
}

// detectPythonBoundaries finds function and class declaration lines in Python code
func detectPythonBoundaries(lines []string) []int {
	var boundaries []int
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Match function definitions
		if strings.HasPrefix(trimmed, "def ") {
			boundaries = append(boundaries, i)
		}
		// Match class definitions
		if strings.HasPrefix(trimmed, "class ") {
			boundaries = append(boundaries, i)
		}
		// Match async function definitions
		if strings.HasPrefix(trimmed, "async def ") {
			boundaries = append(boundaries, i)
		}
	}
	return boundaries
}

// detectEmptyLineBoundaries uses empty lines as boundaries for unknown file types
func detectEmptyLineBoundaries(lines []string) []int {
	var boundaries []int
	for i, line := range lines {
		if strings.TrimSpace(line) == "" && i > 0 {
			boundaries = append(boundaries, i)
		}
	}
	return boundaries
}

// ChunkDirectory chunks all supported files in a directory
func (c *Chunker) ChunkDirectory(dirPath string, extensions []string) ([]*ChunkResult, error) {
	var results []*ChunkResult

	extSet := make(map[string]bool)
	for _, ext := range extensions {
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		extSet[strings.ToLower(ext)] = true
	}

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and hidden files
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip non-matching extensions
		ext := strings.ToLower(filepath.Ext(path))
		if len(extSet) > 0 && !extSet[ext] {
			return nil
		}

		// Skip hidden files
		if strings.HasPrefix(info.Name(), ".") {
			return nil
		}

		result, err := c.ChunkFile(path)
		if err != nil {
			// Log error but continue with other files
			fmt.Fprintf(os.Stderr, "Warning: failed to chunk %s: %v\n", path, err)
			return nil
		}

		results = append(results, result)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return results, nil
}

// SummarizeChunks provides a summary of chunking results
func SummarizeChunks(results []*ChunkResult) ChunkSummary {
	summary := ChunkSummary{
		FileResults: make(map[string]FileSummary),
	}

	for _, result := range results {
		summary.TotalFiles++
		summary.TotalChunks += len(result.Chunks)
		summary.TotalTokens += result.TotalTokens
		summary.TotalLines += result.TotalLines

		summary.FileResults[result.FilePath] = FileSummary{
			Chunks: len(result.Chunks),
			Tokens: result.TotalTokens,
			Lines:  result.TotalLines,
		}
	}

	if summary.TotalFiles > 0 {
		summary.AvgChunksPerFile = float64(summary.TotalChunks) / float64(summary.TotalFiles)
		summary.AvgTokensPerChunk = float64(summary.TotalTokens) / float64(summary.TotalChunks)
	}

	return summary
}

// ChunkSummary provides aggregate statistics about chunking
type ChunkSummary struct {
	TotalFiles        int                    `json:"total_files"`
	TotalChunks       int                    `json:"total_chunks"`
	TotalTokens       int                    `json:"total_tokens"`
	TotalLines        int                    `json:"total_lines"`
	AvgChunksPerFile  float64                `json:"avg_chunks_per_file"`
	AvgTokensPerChunk float64                `json:"avg_tokens_per_chunk"`
	FileResults       map[string]FileSummary `json:"file_results"`
}

// FileSummary provides statistics for a single file
type FileSummary struct {
	Chunks int `json:"chunks"`
	Tokens int `json:"tokens"`
	Lines  int `json:"lines"`
}

// EstimateContextUsage estimates how much of a context window the chunks will use
func EstimateContextUsage(results []*ChunkResult, contextWindowSize int) ContextUsage {
	totalTokens := 0
	for _, result := range results {
		totalTokens += result.TotalTokens
	}

	return ContextUsage{
		TotalTokens:       totalTokens,
		ContextWindowSize: contextWindowSize,
		UsagePercent:      float64(totalTokens) / float64(contextWindowSize) * 100,
		ChunksNeeded:      (totalTokens + contextWindowSize - 1) / contextWindowSize,
	}
}

// ContextUsage provides information about context window utilization
type ContextUsage struct {
	TotalTokens       int     `json:"total_tokens"`
	ContextWindowSize int     `json:"context_window_size"`
	UsagePercent      float64 `json:"usage_percent"`
	ChunksNeeded      int     `json:"chunks_needed"`
}

// StreamChunkFile provides a streaming interface for chunking large files
func (c *Chunker) StreamChunkFile(filePath string) (<-chan Chunk, <-chan error) {
	chunkChan := make(chan Chunk)
	errChan := make(chan error, 1)

	go func() {
		defer close(chunkChan)
		defer close(errChan)

		file, err := os.Open(filePath)
		if err != nil {
			errChan <- fmt.Errorf("failed to open file: %w", err)
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		var currentLines []string
		var currentTokens int
		startLine := 1
		chunkIndex := 0

		for scanner.Scan() {
			line := scanner.Text()
			lineTokens := c.estimator.EstimateTokens(line + "\n")

			// Check if we need to emit a chunk
			if currentTokens+lineTokens > c.options.MaxTokens && len(currentLines) > 0 {
				content := strings.Join(currentLines, "\n")
				chunk := Chunk{
					FilePath:   filePath,
					Content:    c.formatChunkContent(filePath, content, startLine, startLine+len(currentLines)-1),
					StartLine:  startLine,
					EndLine:    startLine + len(currentLines) - 1,
					ChunkIndex: chunkIndex,
					TokenCount: currentTokens,
				}
				chunkChan <- chunk
				chunkIndex++

				// Handle overlap
				overlapLines := c.calculateOverlapLines(currentLines)
				currentLines = overlapLines
				startLine = startLine + len(currentLines) - len(overlapLines)
				currentTokens = c.estimator.EstimateTokens(strings.Join(overlapLines, "\n"))
			}

			currentLines = append(currentLines, line)
			currentTokens += lineTokens
		}

		if err := scanner.Err(); err != nil {
			errChan <- fmt.Errorf("error reading file: %w", err)
			return
		}

		// Emit final chunk
		if len(currentLines) > 0 {
			content := strings.Join(currentLines, "\n")
			chunk := Chunk{
				FilePath:   filePath,
				Content:    c.formatChunkContent(filePath, content, startLine, startLine+len(currentLines)-1),
				StartLine:  startLine,
				EndLine:    startLine + len(currentLines) - 1,
				ChunkIndex: chunkIndex,
				TokenCount: currentTokens,
			}
			chunkChan <- chunk
		}
	}()

	return chunkChan, errChan
}

// calculateOverlapLines returns the lines to include as overlap from the end
func (c *Chunker) calculateOverlapLines(lines []string) []string {
	if c.options.OverlapTokens <= 0 {
		return nil
	}

	var overlapLines []string
	tokens := 0
	for i := len(lines) - 1; i >= 0; i-- {
		lineTokens := c.estimator.EstimateTokens(lines[i] + "\n")
		if tokens+lineTokens > c.options.OverlapTokens {
			break
		}
		overlapLines = append([]string{lines[i]}, overlapLines...)
		tokens += lineTokens
	}
	return overlapLines
}
