package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/history"
)

var (
	// Flags for history commands
	historyMaxCommits int
	historySince      string
	historyAuthor     string
	historyJSON       bool
	historyStartLine  int
	historyEndLine    int
)

// historyCmd represents the history command group
var historyCmd = &cobra.Command{
	Use:     "history",
	Aliases: []string{"hist", "git"},
	Short:   "Git history analysis and blame information",
	Long: `Analyze git history to understand code evolution and attribution.

These commands help AI agents understand:
- Who changed what and when
- How code has evolved over time
- Which areas of the codebase change frequently
- Attribution for specific lines of code

Use these commands when you need to:
- Understand the history of a file or function
- Find who wrote specific code
- Identify frequently changed (risky) areas
- Track down when bugs were introduced`,
}

// historyFileCmd shows the history of a file
var historyFileCmd = &cobra.Command{
	Use:   "file <file>",
	Short: "Show the commit history of a file",
	Long: `Show the complete commit history of a file.

Tracks the file across renames and shows:
- All commits that touched the file
- Author statistics and contributions
- Timeline of activity
- Lines added/removed over time

Examples:
  desire-paths history file main.go
  desire-paths history file ./pkg/api/handler.go --max 50
  desire-paths history file service.ts --since 2024-01-01`,
	Args: cobra.ExactArgs(1),
	RunE: runHistoryFile,
}

// historyBlameCmd shows blame information for a file
var historyBlameCmd = &cobra.Command{
	Use:   "blame <file>",
	Short: "Show line-by-line attribution for a file",
	Long: `Show which commit and author is responsible for each line.

Analyzes every line in the file and shows:
- Who wrote each line
- When each line was last changed
- The commit that introduced each line
- Most recently changed and oldest unchanged lines

Examples:
  desire-paths history blame main.go
  desire-paths history blame handler.go --json`,
	Args: cobra.ExactArgs(1),
	RunE: runHistoryBlame,
}

// historyFunctionCmd shows the history of a specific function
var historyFunctionCmd = &cobra.Command{
	Use:   "function <file> <function-name>",
	Short: "Show the history of a specific function",
	Long: `Track how a specific function has changed over time.

Uses git's function tracking to show:
- All commits that modified the function
- Who has worked on it most
- How stable it is (change frequency)
- The actual diffs of each change

Examples:
  desire-paths history function main.go ProcessData
  desire-paths history function ./pkg/handler.go HandleRequest
  desire-paths history function service.py process_data --max 20`,
	Args: cobra.ExactArgs(2),
	RunE: runHistoryFunction,
}

// historyChangesCmd shows recent changes to the codebase
var historyChangesCmd = &cobra.Command{
	Use:   "changes [path]",
	Short: "Show recent changes and hot spots",
	Long: `Analyze recent changes to identify active areas of the codebase.

Shows:
- Recent commits with their scope
- Files that have changed frequently (hot spots)
- Contributors and their activity
- Risk assessment for frequently changed areas

Examples:
  desire-paths history changes
  desire-paths history changes ./pkg
  desire-paths history changes --since 2024-01-01
  desire-paths history changes --since 7d  # Last 7 days`,
	Args: cobra.MaximumNArgs(1),
	RunE: runHistoryChanges,
}

func init() {
	// Add flags to file command
	historyFileCmd.Flags().IntVar(&historyMaxCommits, "max", 100, "maximum commits to show")
	historyFileCmd.Flags().StringVar(&historySince, "since", "", "show commits since date (YYYY-MM-DD or Nd for N days)")
	historyFileCmd.Flags().StringVar(&historyAuthor, "author", "", "filter by author name/email")
	historyFileCmd.Flags().BoolVar(&historyJSON, "json", false, "output as JSON")

	// Add flags to blame command
	historyBlameCmd.Flags().BoolVar(&historyJSON, "json", false, "output as JSON")
	historyBlameCmd.Flags().IntVar(&historyStartLine, "start", 0, "start line (0 = beginning)")
	historyBlameCmd.Flags().IntVar(&historyEndLine, "end", 0, "end line (0 = end of file)")

	// Add flags to function command
	historyFunctionCmd.Flags().IntVar(&historyMaxCommits, "max", 50, "maximum commits to show")
	historyFunctionCmd.Flags().BoolVar(&historyJSON, "json", false, "output as JSON")

	// Add flags to changes command
	historyChangesCmd.Flags().StringVar(&historySince, "since", "7d", "show changes since date (YYYY-MM-DD or Nd for N days)")
	historyChangesCmd.Flags().BoolVar(&historyJSON, "json", false, "output as JSON")

	// Add subcommands
	historyCmd.AddCommand(historyFileCmd)
	historyCmd.AddCommand(historyBlameCmd)
	historyCmd.AddCommand(historyFunctionCmd)
	historyCmd.AddCommand(historyChangesCmd)

	// Add history to root
	rootCmd.AddCommand(historyCmd)
}

func parseHistoryOptions() history.HistoryOptions {
	options := history.DefaultHistoryOptions()
	options.MaxCommits = historyMaxCommits
	options.Author = historyAuthor

	if historySince != "" {
		options.Since = parseSinceDate(historySince)
	}

	return options
}

func parseSinceDate(s string) time.Time {
	// Try parsing as "Nd" (N days ago)
	if len(s) > 1 && s[len(s)-1] == 'd' {
		days := 0
		fmt.Sscanf(s[:len(s)-1], "%d", &days)
		if days > 0 {
			return time.Now().AddDate(0, 0, -days)
		}
	}

	// Try parsing as "Nw" (N weeks ago)
	if len(s) > 1 && s[len(s)-1] == 'w' {
		weeks := 0
		fmt.Sscanf(s[:len(s)-1], "%d", &weeks)
		if weeks > 0 {
			return time.Now().AddDate(0, 0, -weeks*7)
		}
	}

	// Try parsing as date
	t, err := time.Parse("2006-01-02", s)
	if err == nil {
		return t
	}

	return time.Time{}
}

func runHistoryFile(cmd *cobra.Command, args []string) error {
	file := args[0]

	absFile, err := filepath.Abs(file)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := parseHistoryOptions()
	options.Path = filepath.Dir(absFile)

	result, err := history.GetFileHistory(absFile, options)
	if err != nil {
		return fmt.Errorf("failed to get history: %w", err)
	}

	if historyJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}

	fmt.Print(history.FormatFileHistory(result))
	return nil
}

func runHistoryBlame(cmd *cobra.Command, args []string) error {
	file := args[0]

	absFile, err := filepath.Abs(file)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := parseHistoryOptions()
	options.Path = filepath.Dir(absFile)

	result, err := history.GetBlame(absFile, options)
	if err != nil {
		return fmt.Errorf("failed to get blame: %w", err)
	}

	// Filter by line range if specified
	if historyStartLine > 0 || historyEndLine > 0 {
		var filteredLines []history.BlameLine
		for _, line := range result.Lines {
			if historyStartLine > 0 && line.Line < historyStartLine {
				continue
			}
			if historyEndLine > 0 && line.Line > historyEndLine {
				continue
			}
			filteredLines = append(filteredLines, line)
		}
		result.Lines = filteredLines
	}

	if historyJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}

	fmt.Print(history.FormatBlameResult(result))
	return nil
}

func runHistoryFunction(cmd *cobra.Command, args []string) error {
	file := args[0]
	funcName := args[1]

	absFile, err := filepath.Abs(file)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := parseHistoryOptions()
	options.Path = filepath.Dir(absFile)

	result, err := history.GetFunctionHistory(absFile, funcName, options)
	if err != nil {
		return fmt.Errorf("failed to get function history: %w", err)
	}

	if historyJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}

	fmt.Print(history.FormatFunctionHistory(result))
	return nil
}

func runHistoryChanges(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := parseHistoryOptions()
	since := parseSinceDate(historySince)

	result, err := history.GetRecentChanges(absPath, since, options)
	if err != nil {
		return fmt.Errorf("failed to get recent changes: %w", err)
	}

	if historyJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}

	fmt.Print(history.FormatRecentChanges(result))
	return nil
}
