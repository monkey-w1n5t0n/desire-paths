package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/analyze"
)

var (
	analyzePath      string
	complexityLimit  int
	customPattern    string
	builtInPattern   bool
)

// analyzeCmd represents the analyze command
var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze code for various issues and patterns",
	Long: `Analyze code for dead code, circular dependencies, complexity, patterns, and statistics.

This command provides various analysis tools to help understand and improve codebases:
  - dead: Find unused functions and variables
  - circular: Detect circular dependencies
  - complexity: Measure code complexity
  - patterns: Find code patterns like TODO, FIXME, etc.
  - stats: Get codebase statistics`,
}

// analyzeDeadCmd finds dead/unused code
var analyzeDeadCmd = &cobra.Command{
	Use:   "dead",
	Short: "Find potentially unused code",
	Long: `Find potentially unused code in the codebase.

This command identifies unexported functions that are never called within the codebase.
It's a heuristic approach and may have false positives, but it's useful for identifying
code that might be safe to remove.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		targetPath := getAnalyzePath()

		findings, err := analyze.FindDeadCode(targetPath)
		if err != nil {
			return fmt.Errorf("failed to analyze dead code: %w", err)
		}

		if len(findings) == 0 {
			fmt.Println("No potentially unused code found.")
			return nil
		}

		fmt.Println("Potentially unused:")
		for _, finding := range findings {
			relPath := getRelativePath(finding.File)
			fmt.Printf("  %s:%d: func %s() - no callers found\n",
				relPath, finding.Line, finding.FuncName)
		}

		return nil
	},
}

// analyzeCircularCmd detects circular dependencies
var analyzeCircularCmd = &cobra.Command{
	Use:   "circular",
	Short: "Detect circular dependencies",
	Long: `Detect circular dependencies in Go packages.

Circular dependencies can cause compilation issues and make code harder to maintain.
This command builds an import graph and identifies any cycles.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		targetPath := getAnalyzePath()

		cycles, err := analyze.FindCircularDependencies(targetPath)
		if err != nil {
			return fmt.Errorf("failed to analyze circular dependencies: %w", err)
		}

		if len(cycles) == 0 {
			fmt.Println("No circular dependencies detected.")
			return nil
		}

		for i, cycle := range cycles {
			fmt.Printf("Circular dependency detected (#%d):\n", i+1)
			for j, pkg := range cycle.Cycle {
				if j > 0 {
					fmt.Print(" → ")
				}
				fmt.Print(pkg)
			}
			fmt.Println()
			fmt.Println()
		}

		return nil
	},
}

// analyzeComplexityCmd estimates code complexity
var analyzeComplexityCmd = &cobra.Command{
	Use:   "complexity [file|dir]",
	Short: "Estimate code complexity",
	Long: `Estimate code complexity by counting lines, functions, and nesting depth.

This command provides simple heuristics to identify potentially complex files that
might benefit from refactoring. It's not full cyclomatic complexity, but it's fast
and provides useful signals.`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetPath := args[0]

		// Convert to absolute path
		absPath, err := filepath.Abs(targetPath)
		if err != nil {
			return fmt.Errorf("failed to resolve path: %w", err)
		}

		results, err := analyze.AnalyzeComplexity(absPath, complexityLimit)
		if err != nil {
			return fmt.Errorf("failed to analyze complexity: %w", err)
		}

		if len(results) == 0 {
			fmt.Println("No files to analyze.")
			return nil
		}

		// Show summary
		totalLines := 0
		totalFunctions := 0
		overLimit := 0

		for _, result := range results {
			totalLines += result.Lines
			totalFunctions += result.Functions
			if result.IsOverLimit {
				overLimit++
			}
		}

		fmt.Printf("Analyzed %d files\n\n", len(results))

		// Show files over limit
		if overLimit > 0 {
			fmt.Printf("Files over %d lines:\n", complexityLimit)
			for _, result := range results {
				if result.IsOverLimit {
					relPath := getRelativePath(result.Path)
					fmt.Printf("  %s: %d lines, %d functions, max nesting: %d\n",
						relPath, result.Lines, result.Functions, result.MaxNesting)
				}
			}
			fmt.Println()
		}

		// Show top 5 most complex
		fmt.Println("Top 5 largest files:")
		limit := 5
		if len(results) < limit {
			limit = len(results)
		}
		for i := 0; i < limit; i++ {
			result := results[i]
			relPath := getRelativePath(result.Path)
			fmt.Printf("  %s: %d lines, %d functions, max nesting: %d\n",
				relPath, result.Lines, result.Functions, result.MaxNesting)
		}

		fmt.Printf("\nTotal: %d lines, %d functions\n", totalLines, totalFunctions)

		return nil
	},
}

// analyzePatternsCmd finds code patterns
var analyzePatternsCmd = &cobra.Command{
	Use:   "patterns <pattern>",
	Short: "Find code patterns",
	Long: `Find code patterns in the codebase.

Built-in patterns:
  - todo: Find TODO comments
  - fixme: Find FIXME comments
  - hack: Find HACK comments
  - deprecated: Find DEPRECATED markers

You can also use custom regex patterns by providing a pattern string.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pattern := args[0]
		targetPath := getAnalyzePath()

		// Determine if this is a built-in pattern
		builtInPatterns := map[string]bool{
			"todo":       true,
			"fixme":      true,
			"hack":       true,
			"deprecated": true,
		}

		isBuiltIn := builtInPatterns[strings.ToLower(pattern)]

		matches, err := analyze.FindPatterns(targetPath, pattern, isBuiltIn)
		if err != nil {
			return fmt.Errorf("failed to find patterns: %w", err)
		}

		if len(matches) == 0 {
			fmt.Printf("No matches found for pattern: %s\n", pattern)
			return nil
		}

		fmt.Printf("Found %d matches for pattern '%s':\n\n", len(matches), pattern)

		for _, match := range matches {
			relPath := getRelativePath(match.File)
			fmt.Printf("%s:%d: %s\n", relPath, match.Line, match.Context)
		}

		return nil
	},
}

// analyzeStatsCmd generates codebase statistics
var analyzeStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Generate codebase statistics",
	Long: `Generate comprehensive codebase statistics.

This command provides an overview of your codebase including:
  - Lines of code by language
  - File counts by type
  - Average file size
  - Top 10 largest files`,
	RunE: func(cmd *cobra.Command, args []string) error {
		targetPath := getAnalyzePath()

		stats, err := analyze.CalculateStats(targetPath)
		if err != nil {
			return fmt.Errorf("failed to calculate stats: %w", err)
		}

		// Print language breakdown
		fmt.Println("Language breakdown:")

		// Sort languages by line count
		type langStat struct {
			name  string
			lines int
			files int
		}
		var langStats []langStat
		for lang, stat := range stats.LanguageStats {
			langStats = append(langStats, langStat{
				name:  lang,
				lines: stat.Lines,
				files: stat.Files,
			})
		}

		// Sort by lines descending
		for i := 0; i < len(langStats); i++ {
			for j := i + 1; j < len(langStats); j++ {
				if langStats[j].lines > langStats[i].lines {
					langStats[i], langStats[j] = langStats[j], langStats[i]
				}
			}
		}

		for _, ls := range langStats {
			fmt.Printf("  %-12s %7d lines (%d files)\n", ls.name+":", ls.lines, ls.files)
		}

		fmt.Printf("\nTotal: %s lines across %d files\n",
			formatNumber(stats.TotalLines), stats.TotalFiles)
		fmt.Printf("Average file size: %d lines\n", stats.AverageSize)

		// Print largest files
		if len(stats.LargestFiles) > 0 {
			fmt.Println("\nTop 10 largest files:")
			for i, file := range stats.LargestFiles {
				relPath := getRelativePath(file.Path)
				fmt.Printf("  %2d. %s (%d lines)\n", i+1, relPath, file.Lines)
			}
		}

		return nil
	},
}

func init() {
	// Add flags
	analyzeDeadCmd.Flags().StringVar(&analyzePath, "in", ".", "path to analyze (default: current directory)")
	analyzeCircularCmd.Flags().StringVar(&analyzePath, "in", ".", "path to analyze (default: current directory)")
	analyzeComplexityCmd.Flags().IntVar(&complexityLimit, "threshold", 300, "line count threshold for flagging files")
	analyzePatternsCmd.Flags().StringVar(&analyzePath, "in", ".", "path to analyze (default: current directory)")
	analyzeStatsCmd.Flags().StringVar(&analyzePath, "in", ".", "path to analyze (default: current directory)")

	// Add subcommands
	analyzeCmd.AddCommand(analyzeDeadCmd)
	analyzeCmd.AddCommand(analyzeCircularCmd)
	analyzeCmd.AddCommand(analyzeComplexityCmd)
	analyzeCmd.AddCommand(analyzePatternsCmd)
	analyzeCmd.AddCommand(analyzeStatsCmd)

	// Add to root command
	rootCmd.AddCommand(analyzeCmd)
}

// Helper functions

func getAnalyzePath() string {
	if analyzePath == "" {
		analyzePath = "."
	}

	// Convert to absolute path
	absPath, err := filepath.Abs(analyzePath)
	if err != nil {
		return analyzePath
	}

	return absPath
}

func getRelativePath(path string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return path
	}

	relPath, err := filepath.Rel(cwd, path)
	if err != nil {
		return path
	}

	return relPath
}

