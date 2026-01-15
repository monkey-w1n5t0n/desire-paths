package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/refactor"
)

var (
	// Flags for refactor commands
	refactorApply          bool
	refactorIncludeStrings bool
	refactorIncludeComments bool
	refactorWholeWord      bool
	refactorExtensions     string
	refactorJSON           bool
	refactorScope          string
)

// refactorCmd represents the refactor command group
var refactorCmd = &cobra.Command{
	Use:     "refactor",
	Aliases: []string{"ref"},
	Short:   "Safe code refactoring operations",
	Long: `Perform safe, intelligent code refactoring across your codebase.

These commands analyze your code to understand symbol usage and
apply changes safely across multiple files. All commands default
to dry-run mode - use --apply to make actual changes.

Key features:
- Safe by default (preview changes before applying)
- Multi-language support (Go, TypeScript, JavaScript, Python)
- Understands code structure (distinguishes definitions from references)
- Conflict detection (warns about potential issues)

Use these commands when you need to:
- Rename a function, type, or variable across the codebase
- Extract code into a new function
- Inline a variable or simple function
- Preview the impact of refactoring operations`,
}

// refactorRenameCmd renames symbols across the codebase
var refactorRenameCmd = &cobra.Command{
	Use:   "rename <old-name> <new-name> [path]",
	Short: "Rename a symbol across the codebase",
	Long: `Safely rename a function, type, variable, or constant.

This command finds all occurrences of the symbol and renames them
consistently. It understands code structure so it won't rename:
- Parts of other identifiers (e.g., renaming "user" won't change "userID")
- Text in strings (unless --include-strings is set)

By default, shows a preview of changes. Use --apply to execute.

Examples:
  # Preview renaming a function
  desire-paths refactor rename ProcessPayment HandlePayment

  # Apply the rename
  desire-paths refactor rename ProcessPayment HandlePayment --apply

  # Rename only in specific directory
  desire-paths refactor rename OldName NewName ./pkg/api

  # Include occurrences in comments
  desire-paths refactor rename OldAPI NewAPI --include-comments

  # Rename in a specific file only
  desire-paths refactor rename foo bar --scope file:./main.go`,
	Args: cobra.RangeArgs(2, 3),
	RunE: runRefactorRename,
}

// refactorListCmd lists all occurrences of a symbol
var refactorListCmd = &cobra.Command{
	Use:   "list <symbol> [path]",
	Short: "List all occurrences of a symbol",
	Long: `Find and list all occurrences of a symbol without making changes.

Useful for understanding the impact of a potential rename or
understanding how a symbol is used throughout the codebase.

Examples:
  # List all occurrences of a function
  desire-paths refactor list ProcessPayment

  # List in specific directory with JSON output
  desire-paths refactor list Handler ./pkg --json`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runRefactorList,
}

// refactorExtractCmd extracts code into a new function
var refactorExtractCmd = &cobra.Command{
	Use:   "extract <file> <start-line> <end-line> <function-name>",
	Short: "Extract code into a new function",
	Long: `Extract a range of lines into a new function.

Analyzes the selected code to determine:
- Which variables need to be passed as parameters
- Which values need to be returned
- Where to place the new function

By default, shows a preview of the extraction. Use --apply to execute.

Examples:
  # Preview extracting lines 50-75 into a new function
  desire-paths refactor extract main.go 50 75 processItems

  # Apply the extraction
  desire-paths refactor extract main.go 50 75 processItems --apply`,
	Args: cobra.ExactArgs(4),
	RunE: runRefactorExtract,
}

// refactorInlineCmd inlines a variable or function
var refactorInlineCmd = &cobra.Command{
	Use:   "inline <symbol> [path]",
	Short: "Inline a variable or simple function",
	Long: `Inline a variable or simple function at all usage sites.

For variables, replaces all usages with the variable's value.
For simple functions, replaces calls with the function body.

Note: Complex functions with multiple return statements or
control flow may not be inlined correctly.

Examples:
  # Preview inlining a variable
  desire-paths refactor inline maxRetries

  # Apply the inline
  desire-paths refactor inline maxRetries --apply

  # Inline from a specific file
  desire-paths refactor inline tempValue --scope file:./config.go`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runRefactorInline,
}

func init() {
	// Add flags to rename command
	refactorRenameCmd.Flags().BoolVar(&refactorApply, "apply", false, "apply changes (default: dry run)")
	refactorRenameCmd.Flags().BoolVar(&refactorIncludeStrings, "include-strings", false, "rename in string literals")
	refactorRenameCmd.Flags().BoolVar(&refactorIncludeComments, "include-comments", true, "rename in comments")
	refactorRenameCmd.Flags().BoolVar(&refactorWholeWord, "whole-word", true, "match whole words only")
	refactorRenameCmd.Flags().StringVar(&refactorExtensions, "ext", "", "file extensions (comma-separated)")
	refactorRenameCmd.Flags().StringVar(&refactorScope, "scope", "all", "scope: all, file:<path>")
	refactorRenameCmd.Flags().BoolVar(&refactorJSON, "json", false, "output as JSON")

	// Add flags to list command
	refactorListCmd.Flags().StringVar(&refactorExtensions, "ext", "", "file extensions (comma-separated)")
	refactorListCmd.Flags().BoolVar(&refactorJSON, "json", false, "output as JSON")

	// Add flags to extract command
	refactorExtractCmd.Flags().BoolVar(&refactorApply, "apply", false, "apply changes (default: dry run)")
	refactorExtractCmd.Flags().BoolVar(&refactorJSON, "json", false, "output as JSON")

	// Add flags to inline command
	refactorInlineCmd.Flags().BoolVar(&refactorApply, "apply", false, "apply changes (default: dry run)")
	refactorInlineCmd.Flags().StringVar(&refactorScope, "scope", "all", "scope: all, file:<path>")
	refactorInlineCmd.Flags().BoolVar(&refactorJSON, "json", false, "output as JSON")

	// Add subcommands
	refactorCmd.AddCommand(refactorRenameCmd)
	refactorCmd.AddCommand(refactorListCmd)
	refactorCmd.AddCommand(refactorExtractCmd)
	refactorCmd.AddCommand(refactorInlineCmd)

	// Add refactor to root
	rootCmd.AddCommand(refactorCmd)
}

func getRefactorOptions(oldName, newName, path string) refactor.RenameOptions {
	options := refactor.DefaultRenameOptions()
	options.OldName = oldName
	options.NewName = newName
	options.Path = path
	options.DryRun = !refactorApply
	options.IncludeStrings = refactorIncludeStrings
	options.IncludeComments = refactorIncludeComments
	options.WholeWord = refactorWholeWord
	options.Scope = refactorScope

	if refactorExtensions != "" {
		exts := strings.Split(refactorExtensions, ",")
		for i, ext := range exts {
			ext = strings.TrimSpace(ext)
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			exts[i] = ext
		}
		options.Extensions = exts
	}

	return options
}

func runRefactorRename(cmd *cobra.Command, args []string) error {
	oldName := args[0]
	newName := args[1]
	path := "."
	if len(args) > 2 {
		path = args[2]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := getRefactorOptions(oldName, newName, absPath)
	result, err := refactor.Rename(options)
	if err != nil {
		return fmt.Errorf("rename failed: %w", err)
	}

	if refactorJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}

	// Format and print results
	fmt.Print(refactor.FormatRenameResult(result))

	return nil
}

func runRefactorList(cmd *cobra.Command, args []string) error {
	symbol := args[0]
	path := "."
	if len(args) > 1 {
		path = args[1]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	var extensions []string
	if refactorExtensions != "" {
		exts := strings.Split(refactorExtensions, ",")
		for _, ext := range exts {
			ext = strings.TrimSpace(ext)
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			extensions = append(extensions, ext)
		}
	} else {
		extensions = []string{".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".pyi"}
	}

	matches, err := refactor.ListOccurrences(symbol, absPath, extensions)
	if err != nil {
		return fmt.Errorf("list failed: %w", err)
	}

	if refactorJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(matches)
	}

	if len(matches) == 0 {
		fmt.Printf("No occurrences of '%s' found\n", symbol)
		return nil
	}

	fmt.Printf("OCCURRENCES OF '%s'\n", symbol)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Found %d occurrence(s)\n\n", len(matches))

	currentFile := ""
	for _, m := range matches {
		relPath, _ := filepath.Rel(absPath, m.File)
		if relPath == "" {
			relPath = m.File
		}

		if relPath != currentFile {
			if currentFile != "" {
				fmt.Println()
			}
			fmt.Printf("FILE: %s (%s)\n", relPath, m.Language)
			fmt.Println(strings.Repeat("-", 60))
			currentFile = relPath
		}

		fmt.Printf("  Line %d: %s\n", m.Line, strings.TrimSpace(m.Content))
	}

	return nil
}

func runRefactorExtract(cmd *cobra.Command, args []string) error {
	file := args[0]
	startLine, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("invalid start line: %w", err)
	}
	endLine, err := strconv.Atoi(args[2])
	if err != nil {
		return fmt.Errorf("invalid end line: %w", err)
	}
	funcName := args[3]

	absPath, err := filepath.Abs(file)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := refactor.ExtractOptions{
		File:      absPath,
		StartLine: startLine,
		EndLine:   endLine,
		Name:      funcName,
		DryRun:    !refactorApply,
	}

	result, err := refactor.Extract(options)
	if err != nil {
		return fmt.Errorf("extract failed: %w", err)
	}

	if refactorJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}

	// Format and print results
	fmt.Print(refactor.FormatExtractResult(result))

	return nil
}

func runRefactorInline(cmd *cobra.Command, args []string) error {
	symbol := args[0]
	path := "."
	if len(args) > 1 {
		path = args[1]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	// Parse scope for file restriction
	var scopeFile string
	if strings.HasPrefix(refactorScope, "file:") {
		scopeFile = refactorScope[5:]
		if !filepath.IsAbs(scopeFile) {
			scopeFile, _ = filepath.Abs(scopeFile)
		}
	}

	options := refactor.InlineOptions{
		Symbol: symbol,
		File:   scopeFile,
		Path:   absPath,
		DryRun: !refactorApply,
	}

	result, err := refactor.Inline(options)
	if err != nil {
		return fmt.Errorf("inline failed: %w", err)
	}

	if refactorJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(result)
	}

	// Format and print results
	fmt.Print(refactor.FormatInlineResult(result))

	return nil
}
