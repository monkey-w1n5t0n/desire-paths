package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/context"
)

var (
	// Flags for context commands
	contextIncludeAll bool
	contextDepth      int
	contextModulePrefix string
)

// contextCmd represents the context command group
var contextCmd = &cobra.Command{
	Use:   "context",
	Short: "Extract meaningful context from source code",
	Long: `Extract meaningful context from source code files and directories.

These tools help AI agents understand codebases by extracting:
- Function and method signatures
- Type definitions (structs, interfaces, classes)
- Import/dependency information
- File and directory summaries

Supports Go (.go) and TypeScript/JavaScript (.ts, .tsx, .js, .jsx) files.`,
}

// signaturesCmd extracts function/method signatures
var signaturesCmd = &cobra.Command{
	Use:   "signatures <file|dir>",
	Short: "Extract function/method signatures",
	Long: `Extract function and method signatures from source files.

By default, only exported functions (capitalized names in Go, exported in TS) are shown.
Use --all to include all functions.

Examples:
  desire-paths context signatures ./pkg/auth/
  desire-paths context signatures main.go --all
  desire-paths context signatures ./src/ --all`,
	Args: cobra.ExactArgs(1),
	RunE: runSignatures,
}

// typesCmd extracts type definitions
var typesCmd = &cobra.Command{
	Use:   "types <file|dir>",
	Short: "Extract type definitions",
	Long: `Extract type definitions from source files.

Lists structs, interfaces, type aliases, and classes with their fields.
By default, only exported types are shown. Use --all to include all types.

Examples:
  desire-paths context types ./internal/models/
  desire-paths context types schema.ts
  desire-paths context types ./pkg/ --all`,
	Args: cobra.ExactArgs(1),
	RunE: runTypes,
}

// summaryCmd generates file/directory summaries
var summaryCmd = &cobra.Command{
	Use:   "summary <file|dir>",
	Short: "Generate intelligent file/directory summary",
	Long: `Generate an intelligent summary of a file or directory.

For files: Shows line count, imports, exports, and main functions.
For directories: Shows file counts by type, total lines, entry points, and key packages.

Use --depth to control directory recursion depth (0 = unlimited).

Examples:
  desire-paths context summary ./
  desire-paths context summary main.go
  desire-paths context summary ./src/ --depth 2`,
	Args: cobra.ExactArgs(1),
	RunE: runSummary,
}

// importsCmd extracts import/dependency information
var importsCmd = &cobra.Command{
	Use:   "imports <file|dir>",
	Short: "List all imports/dependencies",
	Long: `Extract import and dependency information from source files.

Groups imports by internal (local/relative) vs external packages.
Use --module to specify the module prefix for identifying internal Go imports.

Examples:
  desire-paths context imports ./cmd/server/
  desire-paths context imports api.ts
  desire-paths context imports ./pkg/ --module github.com/myorg/myproject`,
	Args: cobra.ExactArgs(1),
	RunE: runImports,
}

func init() {
	// Add flags
	signaturesCmd.Flags().BoolVar(&contextIncludeAll, "all", false, "include non-exported functions")
	typesCmd.Flags().BoolVar(&contextIncludeAll, "all", false, "include non-exported types")
	summaryCmd.Flags().IntVar(&contextDepth, "depth", 0, "directory recursion depth (0 = unlimited)")
	importsCmd.Flags().StringVar(&contextModulePrefix, "module", "", "module prefix for identifying internal Go imports")

	// Add subcommands to context
	contextCmd.AddCommand(signaturesCmd)
	contextCmd.AddCommand(typesCmd)
	contextCmd.AddCommand(summaryCmd)
	contextCmd.AddCommand(importsCmd)

	// Add context to root
	rootCmd.AddCommand(contextCmd)
}

func runSignatures(cmd *cobra.Command, args []string) error {
	path := args[0]

	// Resolve to absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to access path: %w", err)
	}

	// Group signatures by file
	signaturesByFile := make(map[string][]context.Signature)

	if info.IsDir() {
		err = context.WalkSourceFiles(absPath, func(filePath string) error {
			sigs, err := context.ExtractSignatures(filePath, contextIncludeAll)
			if err != nil {
				if cfg.Verbose {
					fmt.Fprintf(os.Stderr, "Warning: %s: %v\n", filePath, err)
				}
				return nil
			}
			if len(sigs) > 0 {
				signaturesByFile[filePath] = sigs
			}
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		sigs, err := context.ExtractSignatures(absPath, contextIncludeAll)
		if err != nil {
			return err
		}
		signaturesByFile[absPath] = sigs
	}

	// Sort files for consistent output
	var files []string
	for f := range signaturesByFile {
		files = append(files, f)
	}
	sort.Strings(files)

	// Output
	for _, file := range files {
		relPath, _ := filepath.Rel(absPath, file)
		if relPath == "" || strings.HasPrefix(relPath, "..") {
			relPath = file
		}

		fmt.Printf("%s:\n", relPath)
		for _, sig := range signaturesByFile[file] {
			fmt.Printf("  %s\n", sig.String())
		}
		fmt.Println()
	}

	return nil
}

func runTypes(cmd *cobra.Command, args []string) error {
	path := args[0]

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to access path: %w", err)
	}

	typesByFile := make(map[string][]context.TypeDef)

	if info.IsDir() {
		err = context.WalkSourceFiles(absPath, func(filePath string) error {
			types, err := context.ExtractTypes(filePath, contextIncludeAll)
			if err != nil {
				if cfg.Verbose {
					fmt.Fprintf(os.Stderr, "Warning: %s: %v\n", filePath, err)
				}
				return nil
			}
			if len(types) > 0 {
				typesByFile[filePath] = types
			}
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		types, err := context.ExtractTypes(absPath, contextIncludeAll)
		if err != nil {
			return err
		}
		typesByFile[absPath] = types
	}

	var files []string
	for f := range typesByFile {
		files = append(files, f)
	}
	sort.Strings(files)

	for _, file := range files {
		relPath, _ := filepath.Rel(absPath, file)
		if relPath == "" || strings.HasPrefix(relPath, "..") {
			relPath = file
		}

		fmt.Printf("%s:\n", relPath)
		for _, t := range typesByFile[file] {
			fmt.Printf("  %s %s\n", t.Kind, t.Name)
			for _, field := range t.Fields {
				if field.Tags != "" {
					fmt.Printf("    %s %s `%s`\n", field.Name, field.Type, field.Tags)
				} else {
					fmt.Printf("    %s %s\n", field.Name, field.Type)
				}
			}
		}
		fmt.Println()
	}

	return nil
}

func runSummary(cmd *cobra.Command, args []string) error {
	path := args[0]

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to access path: %w", err)
	}

	if info.IsDir() {
		summary, err := context.GetDirSummary(absPath, contextDepth)
		if err != nil {
			return err
		}

		// Format file counts
		var fileTypes []string
		for ft, count := range summary.FilesByType {
			fileTypes = append(fileTypes, fmt.Sprintf(".%s: %d", ft, count))
		}
		sort.Strings(fileTypes)

		fmt.Printf("Files: %d (%s)\n", summary.TotalFiles, strings.Join(fileTypes, ", "))
		fmt.Printf("Lines: %s\n", formatNumber(summary.TotalLines))

		if len(summary.EntryPoints) > 0 {
			fmt.Printf("Entry points: %s\n", strings.Join(summary.EntryPoints, ", "))
		}

		if len(summary.KeyPackages) > 0 {
			fmt.Printf("Key packages: %s\n", strings.Join(summary.KeyPackages, ", "))
		}
	} else {
		summary, err := context.GetFileSummary(absPath)
		if err != nil {
			return err
		}

		fmt.Printf("File: %s\n", filepath.Base(absPath))
		fmt.Printf("Type: %s\n", summary.FileType)
		fmt.Printf("Lines: %d\n", summary.LineCount)

		if summary.Package != "" {
			fmt.Printf("Package: %s\n", summary.Package)
		}

		fmt.Printf("Imports: %d\n", summary.ImportCount)
		fmt.Printf("Functions: %d\n", summary.FunctionCount)
		fmt.Printf("Types: %d\n", summary.TypeCount)

		if summary.MainFunction {
			fmt.Println("Has main function: yes")
		}

		if len(summary.Exports) > 0 {
			fmt.Printf("Exports: %s\n", strings.Join(summary.Exports, ", "))
		}
	}

	return nil
}

func runImports(cmd *cobra.Command, args []string) error {
	path := args[0]

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("failed to access path: %w", err)
	}

	var allImports []context.ImportInfo

	if info.IsDir() {
		err = context.WalkSourceFiles(absPath, func(filePath string) error {
			imports, err := context.ExtractImports(filePath, contextModulePrefix)
			if err != nil {
				if cfg.Verbose {
					fmt.Fprintf(os.Stderr, "Warning: %s: %v\n", filePath, err)
				}
				return nil
			}
			allImports = append(allImports, imports...)
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		imports, err := context.ExtractImports(absPath, contextModulePrefix)
		if err != nil {
			return err
		}
		allImports = imports
	}

	// Group by type
	internal, external := context.GroupImportsByType(allImports)

	// Deduplicate and count
	internalPaths := deduplicateImports(internal)
	externalPaths := deduplicateImports(external)

	if len(internalPaths) > 0 {
		fmt.Println("Internal imports:")
		for _, path := range internalPaths {
			fmt.Printf("  %s\n", path)
		}
		fmt.Println()
	}

	if len(externalPaths) > 0 {
		fmt.Println("External imports:")
		for _, path := range externalPaths {
			fmt.Printf("  %s\n", path)
		}
	}

	return nil
}

// deduplicateImports returns unique import paths sorted
func deduplicateImports(imports []context.ImportInfo) []string {
	seen := make(map[string]bool)
	var paths []string

	for _, imp := range imports {
		if !seen[imp.Path] {
			seen[imp.Path] = true
			paths = append(paths, imp.Path)
		}
	}

	sort.Strings(paths)
	return paths
}


