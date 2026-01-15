package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/diff"
)

var (
	// Flags for diff commands
	diffContextLines int
	diffJSON         bool
	diffStaged       bool
	diffCommit1      string
	diffCommit2      string
)

// diffCmd represents the diff command group
var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Intelligent diff generation for code changes",
	Long: `Generate structured, semantic-aware diffs that help understand code changes.

This tool provides:
- Structured diff output with change categorization
- Semantic context (function/class containing changes)
- Impact analysis for understanding risk
- Support for git diffs and file comparisons

Designed to help AI agents understand what changed and why.`,
}

// diffShowCmd shows current git diff
var diffShowCmd = &cobra.Command{
	Use:   "show [path]",
	Short: "Show structured diff of uncommitted changes",
	Long: `Show a structured diff of uncommitted changes in the repository.

The diff is organized by file and change type, with semantic context
showing which functions or classes contain the changes.

Examples:
  desire-paths diff show
  desire-paths diff show ./pkg
  desire-paths diff show --staged
  desire-paths diff show --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: runDiffShow,
}

// diffCommitCmd shows diff between commits
var diffCommitCmd = &cobra.Command{
	Use:   "commit <commit1> [commit2]",
	Short: "Show diff between commits",
	Long: `Show a structured diff between two commits.

If only one commit is provided, shows the diff of that commit.
If two commits are provided, shows the diff between them.

Examples:
  desire-paths diff commit HEAD~1
  desire-paths diff commit main feature-branch
  desire-paths diff commit abc123 def456 --json`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runDiffCommit,
}

// diffFilesCmd compares two files
var diffFilesCmd = &cobra.Command{
	Use:   "files <file1> <file2>",
	Short: "Compare two files",
	Long: `Generate a structured diff between two files.

Useful for comparing different versions of a file or understanding
the differences between similar files.

Examples:
  desire-paths diff files old.go new.go
  desire-paths diff files config.yaml.bak config.yaml`,
	Args: cobra.ExactArgs(2),
	RunE: runDiffFiles,
}

// diffImpactCmd analyzes impact of changes
var diffImpactCmd = &cobra.Command{
	Use:   "impact [path]",
	Short: "Analyze the impact of uncommitted changes",
	Long: `Analyze the impact of uncommitted changes in the repository.

Provides:
- List of affected files and functions
- Risk level assessment (low/medium/high)
- Notes about potentially risky changes

Examples:
  desire-paths diff impact
  desire-paths diff impact ./pkg
  desire-paths diff impact --staged`,
	Args: cobra.MaximumNArgs(1),
	RunE: runDiffImpact,
}

// diffFunctionsCmd lists modified functions
var diffFunctionsCmd = &cobra.Command{
	Use:   "functions [path]",
	Short: "List functions modified in uncommitted changes",
	Long: `Extract a list of functions that have been modified.

Uses git diff context to identify which functions contain changes.
Useful for understanding what functionality has been affected.

Examples:
  desire-paths diff functions
  desire-paths diff functions ./pkg`,
	Args: cobra.MaximumNArgs(1),
	RunE: runDiffFunctions,
}

func init() {
	// Add flags to show command
	diffShowCmd.Flags().IntVar(&diffContextLines, "context", 3, "number of context lines around changes")
	diffShowCmd.Flags().BoolVar(&diffJSON, "json", false, "output in JSON format")
	diffShowCmd.Flags().BoolVar(&diffStaged, "staged", false, "show staged changes only")

	// Add flags to commit command
	diffCommitCmd.Flags().IntVar(&diffContextLines, "context", 3, "number of context lines around changes")
	diffCommitCmd.Flags().BoolVar(&diffJSON, "json", false, "output in JSON format")

	// Add flags to files command
	diffFilesCmd.Flags().IntVar(&diffContextLines, "context", 3, "number of context lines around changes")
	diffFilesCmd.Flags().BoolVar(&diffJSON, "json", false, "output in JSON format")

	// Add flags to impact command
	diffImpactCmd.Flags().BoolVar(&diffJSON, "json", false, "output in JSON format")
	diffImpactCmd.Flags().BoolVar(&diffStaged, "staged", false, "analyze staged changes only")

	// Add subcommands to diff
	diffCmd.AddCommand(diffShowCmd)
	diffCmd.AddCommand(diffCommitCmd)
	diffCmd.AddCommand(diffFilesCmd)
	diffCmd.AddCommand(diffImpactCmd)
	diffCmd.AddCommand(diffFunctionsCmd)

	// Add diff to root
	rootCmd.AddCommand(diffCmd)
}

func getDiffOptions() diff.DiffOptions {
	return diff.DiffOptions{
		ContextLines:     diffContextLines,
		IncludeUnchanged: false,
		SemanticContext:  true,
	}
}

func runDiffShow(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	options := getDiffOptions()
	var result *diff.DiffResult
	var err error

	if diffStaged {
		result, err = diff.GenerateGitDiffStaged(path, options)
	} else {
		result, err = diff.GenerateGitDiff(path, options)
	}

	if err != nil {
		return fmt.Errorf("failed to generate diff: %w", err)
	}

	if diffJSON {
		return outputDiffJSON(result)
	}

	return outputDiffText(result)
}

func runDiffCommit(cmd *cobra.Command, args []string) error {
	path := "."
	commit1 := args[0]
	commit2 := "HEAD"
	if len(args) > 1 {
		commit2 = args[1]
	}

	options := getDiffOptions()
	result, err := diff.GenerateGitDiffCommit(path, commit1, commit2, options)
	if err != nil {
		return fmt.Errorf("failed to generate commit diff: %w", err)
	}

	if diffJSON {
		return outputDiffJSON(result)
	}

	return outputDiffText(result)
}

func runDiffFiles(cmd *cobra.Command, args []string) error {
	file1 := args[0]
	file2 := args[1]

	options := getDiffOptions()
	result, err := diff.GenerateFileDiff(file1, file2, options)
	if err != nil {
		return fmt.Errorf("failed to generate file diff: %w", err)
	}

	if diffJSON {
		return outputDiffJSON(result)
	}

	return outputDiffText(result)
}

func runDiffImpact(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	options := getDiffOptions()
	var result *diff.DiffResult
	var err error

	if diffStaged {
		result, err = diff.GenerateGitDiffStaged(path, options)
	} else {
		result, err = diff.GenerateGitDiff(path, options)
	}

	if err != nil {
		return fmt.Errorf("failed to generate diff: %w", err)
	}

	analysis := diff.AnalyzeImpact(result)

	if diffJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(analysis)
	}

	fmt.Println("IMPACT ANALYSIS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Risk Level: %s\n\n", strings.ToUpper(analysis.RiskLevel))

	if len(analysis.AffectedFiles) > 0 {
		fmt.Println("Affected Files:")
		for _, f := range analysis.AffectedFiles {
			fmt.Printf("  - %s\n", f)
		}
		fmt.Println()
	}

	if len(analysis.AffectedFunctions) > 0 {
		fmt.Println("Affected Functions:")
		for _, f := range analysis.AffectedFunctions {
			fmt.Printf("  - %s\n", f)
		}
		fmt.Println()
	}

	if len(analysis.Notes) > 0 {
		fmt.Println("Notes:")
		for _, note := range analysis.Notes {
			fmt.Printf("  ⚠ %s\n", note)
		}
		fmt.Println()
	}

	return nil
}

func runDiffFunctions(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	functions, err := diff.GetChangedFunctions(path)
	if err != nil {
		return fmt.Errorf("failed to get changed functions: %w", err)
	}

	if len(functions) == 0 {
		fmt.Println("No function-level changes detected")
		return nil
	}

	fmt.Println("Modified Functions:")
	fmt.Println(strings.Repeat("-", 40))
	for _, f := range functions {
		fmt.Printf("  %s\n", f)
	}
	fmt.Printf("\nTotal: %d function(s)\n", len(functions))

	return nil
}

func outputDiffJSON(result *diff.DiffResult) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

func outputDiffText(result *diff.DiffResult) error {
	fmt.Print(diff.FormatDiffText(result))
	return nil
}
