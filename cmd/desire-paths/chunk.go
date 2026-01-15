package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/chunk"
)

var (
	// Flags for chunk commands
	chunkMaxTokens     int
	chunkOverlap       int
	chunkExtensions    string
	chunkSemanticSplit bool
	chunkIncludeCtx    bool
	chunkOutputJSON    bool
	chunkContextSize   int
)

// chunkCmd represents the chunk command group
var chunkCmd = &cobra.Command{
	Use:   "chunk",
	Short: "Token-aware file chunking for AI context windows",
	Long: `Split files into token-limited chunks optimized for AI context windows.

This tool intelligently splits files at semantic boundaries (functions, classes, etc.)
while respecting token limits. Useful for:
- Fitting large files into limited context windows
- Processing files in batches for AI analysis
- Creating overlapping chunks for better context continuity

Supports Go, TypeScript, JavaScript, and Python semantic chunking.`,
}

// chunkFileCmd chunks a single file
var chunkFileCmd = &cobra.Command{
	Use:   "file <path>",
	Short: "Chunk a single file",
	Long: `Split a single file into token-limited chunks.

The file is split at semantic boundaries (functions, classes, etc.) when possible.
Each chunk includes context headers showing the file path and line range.

Examples:
  desire-paths chunk file main.go
  desire-paths chunk file src/app.ts --max-tokens 2000
  desire-paths chunk file handler.go --json`,
	Args: cobra.ExactArgs(1),
	RunE: runChunkFile,
}

// chunkDirCmd chunks all files in a directory
var chunkDirCmd = &cobra.Command{
	Use:   "dir <path>",
	Short: "Chunk all files in a directory",
	Long: `Split all matching files in a directory into token-limited chunks.

By default, processes Go, TypeScript, and JavaScript files.
Use --ext to specify custom extensions.

Examples:
  desire-paths chunk dir ./src
  desire-paths chunk dir ./pkg --ext ".go"
  desire-paths chunk dir . --max-tokens 2000 --json`,
	Args: cobra.ExactArgs(1),
	RunE: runChunkDir,
}

// chunkEstimateCmd estimates context window usage
var chunkEstimateCmd = &cobra.Command{
	Use:   "estimate <path>",
	Short: "Estimate context window usage",
	Long: `Estimate how much of a context window files will consume.

Provides statistics about total tokens, number of chunks needed,
and context window utilization percentage.

Examples:
  desire-paths chunk estimate ./src
  desire-paths chunk estimate main.go --context-size 100000
  desire-paths chunk estimate ./pkg --json`,
	Args: cobra.ExactArgs(1),
	RunE: runChunkEstimate,
}

func init() {
	// Add flags to file command
	chunkFileCmd.Flags().IntVar(&chunkMaxTokens, "max-tokens", 4000, "maximum tokens per chunk")
	chunkFileCmd.Flags().IntVar(&chunkOverlap, "overlap", 200, "overlap tokens between chunks")
	chunkFileCmd.Flags().BoolVar(&chunkSemanticSplit, "semantic", true, "split at semantic boundaries")
	chunkFileCmd.Flags().BoolVar(&chunkIncludeCtx, "context", true, "include file path and line numbers in chunks")
	chunkFileCmd.Flags().BoolVar(&chunkOutputJSON, "json", false, "output in JSON format")

	// Add flags to dir command
	chunkDirCmd.Flags().IntVar(&chunkMaxTokens, "max-tokens", 4000, "maximum tokens per chunk")
	chunkDirCmd.Flags().IntVar(&chunkOverlap, "overlap", 200, "overlap tokens between chunks")
	chunkDirCmd.Flags().StringVar(&chunkExtensions, "ext", ".go,.ts,.tsx,.js,.jsx,.py", "file extensions to process (comma-separated)")
	chunkDirCmd.Flags().BoolVar(&chunkSemanticSplit, "semantic", true, "split at semantic boundaries")
	chunkDirCmd.Flags().BoolVar(&chunkIncludeCtx, "context", true, "include file path and line numbers in chunks")
	chunkDirCmd.Flags().BoolVar(&chunkOutputJSON, "json", false, "output in JSON format")

	// Add flags to estimate command
	chunkEstimateCmd.Flags().IntVar(&chunkMaxTokens, "max-tokens", 4000, "maximum tokens per chunk")
	chunkEstimateCmd.Flags().IntVar(&chunkContextSize, "context-size", 128000, "context window size for percentage calculation")
	chunkEstimateCmd.Flags().StringVar(&chunkExtensions, "ext", ".go,.ts,.tsx,.js,.jsx,.py", "file extensions to process (comma-separated)")
	chunkEstimateCmd.Flags().BoolVar(&chunkOutputJSON, "json", false, "output in JSON format")

	// Add subcommands to chunk
	chunkCmd.AddCommand(chunkFileCmd)
	chunkCmd.AddCommand(chunkDirCmd)
	chunkCmd.AddCommand(chunkEstimateCmd)

	// Add chunk to root
	rootCmd.AddCommand(chunkCmd)
}

func getChunkOptions() chunk.ChunkOptions {
	return chunk.ChunkOptions{
		MaxTokens:        chunkMaxTokens,
		OverlapTokens:    chunkOverlap,
		PreserveLines:    true,
		SemanticBoundary: chunkSemanticSplit,
		IncludeContext:   chunkIncludeCtx,
	}
}

func getExtensions() []string {
	if chunkExtensions == "" {
		return nil
	}

	exts := strings.Split(chunkExtensions, ",")
	for i, ext := range exts {
		ext = strings.TrimSpace(ext)
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		exts[i] = ext
	}
	return exts
}

func runChunkFile(cmd *cobra.Command, args []string) error {
	path := args[0]

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to access file: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("expected a file, got directory: %s", path)
	}

	chunker := chunk.NewChunker(nil, getChunkOptions())
	result, err := chunker.ChunkFile(absPath)
	if err != nil {
		return fmt.Errorf("failed to chunk file: %w", err)
	}

	if chunkOutputJSON {
		return outputJSON(result)
	}

	return outputTextChunks(result)
}

func runChunkDir(cmd *cobra.Command, args []string) error {
	path := args[0]

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to access directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("expected a directory, got file: %s", path)
	}

	chunker := chunk.NewChunker(nil, getChunkOptions())
	results, err := chunker.ChunkDirectory(absPath, getExtensions())
	if err != nil {
		return fmt.Errorf("failed to chunk directory: %w", err)
	}

	if chunkOutputJSON {
		return outputJSON(results)
	}

	// Output summary
	summary := chunk.SummarizeChunks(results)
	fmt.Printf("Processed %d files, %d chunks total\n", summary.TotalFiles, summary.TotalChunks)
	fmt.Printf("Total: %s tokens, %s lines\n", formatNumber(summary.TotalTokens), formatNumber(summary.TotalLines))
	fmt.Printf("Average: %.1f chunks/file, %.0f tokens/chunk\n\n", summary.AvgChunksPerFile, summary.AvgTokensPerChunk)

	// Output each file's chunks
	for _, result := range results {
		relPath, _ := filepath.Rel(absPath, result.FilePath)
		if relPath == "" {
			relPath = result.FilePath
		}

		fmt.Printf("%s: %d chunk(s), %d tokens\n", relPath, len(result.Chunks), result.TotalTokens)
	}

	return nil
}

func runChunkEstimate(cmd *cobra.Command, args []string) error {
	path := args[0]

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to access path: %w", err)
	}

	chunker := chunk.NewChunker(nil, getChunkOptions())

	var results []*chunk.ChunkResult

	if info.IsDir() {
		results, err = chunker.ChunkDirectory(absPath, getExtensions())
		if err != nil {
			return fmt.Errorf("failed to chunk directory: %w", err)
		}
	} else {
		result, err := chunker.ChunkFile(absPath)
		if err != nil {
			return fmt.Errorf("failed to chunk file: %w", err)
		}
		results = []*chunk.ChunkResult{result}
	}

	usage := chunk.EstimateContextUsage(results, chunkContextSize)
	summary := chunk.SummarizeChunks(results)

	if chunkOutputJSON {
		output := struct {
			Summary chunk.ChunkSummary `json:"summary"`
			Usage   chunk.ContextUsage `json:"context_usage"`
		}{
			Summary: summary,
			Usage:   usage,
		}
		return outputJSON(output)
	}

	fmt.Println("Context Window Usage Estimate")
	fmt.Println(strings.Repeat("=", 40))
	fmt.Printf("Files processed:     %d\n", summary.TotalFiles)
	fmt.Printf("Total lines:         %s\n", formatNumber(summary.TotalLines))
	fmt.Printf("Total tokens:        %s\n", formatNumber(usage.TotalTokens))
	fmt.Printf("Context window:      %s tokens\n", formatNumber(usage.ContextWindowSize))
	fmt.Printf("Usage:               %.1f%%\n", usage.UsagePercent)
	fmt.Printf("Chunks needed:       %d\n", usage.ChunksNeeded)
	fmt.Println()

	if usage.UsagePercent > 100 {
		fmt.Println("Warning: Content exceeds context window size!")
		fmt.Printf("  You'll need to process in %d separate batches.\n", usage.ChunksNeeded)
	} else if usage.UsagePercent > 80 {
		fmt.Println("Warning: Content uses more than 80% of context window.")
		fmt.Println("  Consider leaving room for prompts and responses.")
	} else {
		fmt.Println("Content fits within context window with room to spare.")
	}

	return nil
}

func outputJSON(data interface{}) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func outputTextChunks(result *chunk.ChunkResult) error {
	relPath, _ := filepath.Rel(".", result.FilePath)
	if relPath == "" {
		relPath = result.FilePath
	}

	fmt.Printf("File: %s\n", relPath)
	fmt.Printf("Total: %d lines, %d tokens, %d chunk(s)\n", result.TotalLines, result.TotalTokens, len(result.Chunks))
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println()

	for _, c := range result.Chunks {
		fmt.Printf("--- Chunk %d/%d (lines %d-%d, %d tokens) ---\n",
			c.ChunkIndex+1, c.TotalChunks, c.StartLine, c.EndLine, c.TokenCount)
		fmt.Println(c.Content)
		fmt.Println()
	}

	return nil
}
