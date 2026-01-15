package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/structure"
)

var (
	// Flags for structure commands
	structMaxDepth    int
	structShowHidden  bool
	structOnlyDirs    bool
	structCompact     bool
	structJSON        bool
	structExtensions  string
	structIgnore      string
)

// structureCmd represents the structure command group
var structureCmd = &cobra.Command{
	Use:     "structure",
	Aliases: []string{"tree", "struct"},
	Short:   "Project structure visualization",
	Long: `Generate visual representations of project structure.

Helps AI agents quickly understand codebase organization with:
- Tree view of directories and files
- Compact summaries for token-efficient context
- Entry point detection
- Language breakdown statistics

Supports filtering by depth, extension, and ignore patterns.`,
}

// structureTreeCmd shows the full tree
var structureTreeCmd = &cobra.Command{
	Use:   "tree [path]",
	Short: "Show project structure as a tree",
	Long: `Display the project structure as a visual tree.

Includes file sizes, line counts, and entry point markers.
Automatically ignores common non-essential directories like
node_modules, vendor, .git, and __pycache__.

Examples:
  desire-paths structure tree
  desire-paths structure tree ./src --depth 3
  desire-paths structure tree --ext ".go,.ts"`,
	Args: cobra.MaximumNArgs(1),
	RunE: runStructureTree,
}

// structureSummaryCmd shows a compact summary
var structureSummaryCmd = &cobra.Command{
	Use:   "summary [path]",
	Short: "Show compact project summary",
	Long: `Generate a token-efficient summary of the project structure.

Includes:
- Entry points (main.go, index.ts, etc.)
- Language breakdown with file/line counts
- Key directory overview

Examples:
  desire-paths structure summary
  desire-paths structure summary ./pkg`,
	Args: cobra.MaximumNArgs(1),
	RunE: runStructureSummary,
}

// structureFindCmd searches for files
var structureFindCmd = &cobra.Command{
	Use:   "find <pattern> [path]",
	Short: "Find files matching a pattern",
	Long: `Search for files matching a name pattern.

Supports partial matches and glob patterns.

Examples:
  desire-paths structure find "test"
  desire-paths structure find "*.go"
  desire-paths structure find "handler" ./pkg`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runStructureFind,
}

// structureLargestCmd shows largest files
var structureLargestCmd = &cobra.Command{
	Use:   "largest [path]",
	Short: "Show the largest files by line count",
	Long: `List the largest files in the project by line count.

Useful for identifying complex files that might need refactoring.

Examples:
  desire-paths structure largest
  desire-paths structure largest ./pkg -n 10`,
	Args: cobra.MaximumNArgs(1),
	RunE: runStructureLargest,
}

var structureLargestN int

func init() {
	// Add flags to tree command
	structureTreeCmd.Flags().IntVar(&structMaxDepth, "depth", 0, "maximum depth (0 = unlimited)")
	structureTreeCmd.Flags().BoolVar(&structShowHidden, "hidden", false, "show hidden files")
	structureTreeCmd.Flags().BoolVar(&structOnlyDirs, "dirs", false, "show only directories")
	structureTreeCmd.Flags().BoolVar(&structJSON, "json", false, "output as JSON")
	structureTreeCmd.Flags().StringVar(&structExtensions, "ext", "", "filter by extensions (comma-separated)")
	structureTreeCmd.Flags().StringVar(&structIgnore, "ignore", "", "additional ignore patterns (comma-separated)")

	// Add flags to summary command
	structureSummaryCmd.Flags().IntVar(&structMaxDepth, "depth", 3, "maximum depth for directory listing")
	structureSummaryCmd.Flags().BoolVar(&structJSON, "json", false, "output as JSON")

	// Add flags to find command
	structureFindCmd.Flags().BoolVar(&structJSON, "json", false, "output as JSON")

	// Add flags to largest command
	structureLargestCmd.Flags().IntVarP(&structureLargestN, "count", "n", 10, "number of files to show")
	structureLargestCmd.Flags().BoolVar(&structJSON, "json", false, "output as JSON")

	// Add subcommands to structure
	structureCmd.AddCommand(structureTreeCmd)
	structureCmd.AddCommand(structureSummaryCmd)
	structureCmd.AddCommand(structureFindCmd)
	structureCmd.AddCommand(structureLargestCmd)

	// Add structure to root
	rootCmd.AddCommand(structureCmd)
}

func getTreeOptions() structure.TreeOptions {
	options := structure.DefaultTreeOptions()
	options.MaxDepth = structMaxDepth
	options.ShowHidden = structShowHidden
	options.OnlyDirs = structOnlyDirs
	options.IncludeMetrics = true

	if structExtensions != "" {
		exts := strings.Split(structExtensions, ",")
		for i, ext := range exts {
			ext = strings.TrimSpace(ext)
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			exts[i] = ext
		}
		options.Extensions = exts
	}

	if structIgnore != "" {
		additional := strings.Split(structIgnore, ",")
		for _, pattern := range additional {
			options.IgnorePatterns = append(options.IgnorePatterns, strings.TrimSpace(pattern))
		}
	}

	return options
}

func runStructureTree(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := getTreeOptions()
	tree, err := structure.GenerateTree(absPath, options)
	if err != nil {
		return fmt.Errorf("failed to generate tree: %w", err)
	}

	if structJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(tree)
	}

	fmt.Println(structure.FormatTree(tree, options))
	return nil
}

func runStructureSummary(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := structure.DefaultTreeOptions()
	options.MaxDepth = 0 // Full scan for accurate stats
	options.IncludeMetrics = true

	tree, err := structure.GenerateTree(absPath, options)
	if err != nil {
		return fmt.Errorf("failed to generate tree: %w", err)
	}

	if structJSON {
		summary := struct {
			Path        string                    `json:"path"`
			Directories []structure.DirSummary    `json:"directories"`
			EntryPoints []string                  `json:"entry_points"`
			LargestFiles []string                 `json:"largest_files"`
		}{
			Path:        absPath,
			Directories: structure.GetDirectoryBreakdown(tree),
		}

		// Get entry point paths
		for _, ep := range structure.FindByPattern(tree, "main.go") {
			relPath, _ := filepath.Rel(absPath, ep.Path)
			summary.EntryPoints = append(summary.EntryPoints, relPath)
		}
		for _, ep := range structure.FindByPattern(tree, "index.ts") {
			relPath, _ := filepath.Rel(absPath, ep.Path)
			summary.EntryPoints = append(summary.EntryPoints, relPath)
		}

		// Get largest file paths
		for _, f := range structure.GetLargestFiles(tree, 5) {
			relPath, _ := filepath.Rel(absPath, f.Path)
			summary.LargestFiles = append(summary.LargestFiles, fmt.Sprintf("%s (%d lines)", relPath, f.LineCount))
		}

		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(summary)
	}

	fmt.Println(structure.FormatCompact(tree))
	return nil
}

func runStructureFind(cmd *cobra.Command, args []string) error {
	pattern := args[0]
	path := "."
	if len(args) > 1 {
		path = args[1]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := structure.DefaultTreeOptions()
	tree, err := structure.GenerateTree(absPath, options)
	if err != nil {
		return fmt.Errorf("failed to generate tree: %w", err)
	}

	matches := structure.FindByPattern(tree, pattern)

	if structJSON {
		var results []map[string]interface{}
		for _, m := range matches {
			relPath, _ := filepath.Rel(absPath, m.Path)
			results = append(results, map[string]interface{}{
				"name":     m.Name,
				"path":     relPath,
				"is_dir":   m.IsDir,
				"language": m.Language,
				"lines":    m.LineCount,
			})
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(results)
	}

	if len(matches) == 0 {
		fmt.Printf("No files matching '%s' found\n", pattern)
		return nil
	}

	fmt.Printf("Files matching '%s':\n", pattern)
	fmt.Println(strings.Repeat("-", 60))
	for _, m := range matches {
		relPath, _ := filepath.Rel(absPath, m.Path)
		if m.IsDir {
			fmt.Printf("  📁 %s/\n", relPath)
		} else {
			fmt.Printf("  📄 %s", relPath)
			if m.LineCount > 0 {
				fmt.Printf(" (%d lines)", m.LineCount)
			}
			fmt.Println()
		}
	}
	fmt.Printf("\nFound %d match(es)\n", len(matches))

	return nil
}

func runStructureLargest(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := structure.DefaultTreeOptions()
	options.IncludeMetrics = true
	tree, err := structure.GenerateTree(absPath, options)
	if err != nil {
		return fmt.Errorf("failed to generate tree: %w", err)
	}

	largest := structure.GetLargestFiles(tree, structureLargestN)

	if structJSON {
		var results []map[string]interface{}
		for _, f := range largest {
			relPath, _ := filepath.Rel(absPath, f.Path)
			results = append(results, map[string]interface{}{
				"path":     relPath,
				"language": f.Language,
				"lines":    f.LineCount,
				"size":     f.Size,
			})
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(results)
	}

	fmt.Printf("Top %d Largest Files by Line Count:\n", structureLargestN)
	fmt.Println(strings.Repeat("=", 60))
	for i, f := range largest {
		relPath, _ := filepath.Rel(absPath, f.Path)
		lang := f.Language
		if lang == "" {
			lang = "text"
		}
		fmt.Printf("%3d. %s\n", i+1, relPath)
		fmt.Printf("     %s | %d lines | %.1f KB\n", lang, f.LineCount, float64(f.Size)/1024)
	}

	return nil
}
