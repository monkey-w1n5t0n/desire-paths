package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/nav"
)

var (
	navInPath   string
	navRootPath string
	navFormat   string
)

// navCmd represents the nav command group
var navCmd = &cobra.Command{
	Use:   "nav",
	Short: "Navigate and understand code relationships",
	Long: `Navigate and understand code relationships in your codebase.

The nav command provides tools to analyze function calls, dependencies,
and code structure across Go and TypeScript/JavaScript projects.`,
}

// navCallsCmd finds what a function calls
var navCallsCmd = &cobra.Command{
	Use:   "calls <function> [--in <path>]",
	Short: "Show what functions a given function calls",
	Long: `Show what functions a given function calls.

This command parses the function body and identifies all direct function
calls within it. It supports both Go and TypeScript/JavaScript.

Examples:
  desire-paths nav calls AuthService.Validate --in ./pkg/api/handlers.go
  desire-paths nav calls processRequest --in ./src/server.ts`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		functionName := args[0]

		if navInPath == "" {
			return fmt.Errorf("--in flag is required: specify the file containing the function")
		}

		// Resolve path
		absPath, err := filepath.Abs(navInPath)
		if err != nil {
			return fmt.Errorf("failed to resolve path: %w", err)
		}

		// Check if file exists
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", absPath)
		}

		// Find calls
		calls, err := nav.FindCalls(absPath, functionName)
		if err != nil {
			return fmt.Errorf("failed to find calls: %w", err)
		}

		// Display results
		if len(calls) == 0 {
			fmt.Printf("No function calls found in %s\n", functionName)
			return nil
		}

		fmt.Printf("Function %s calls:\n", functionName)
		for _, call := range calls {
			fmt.Printf("  - %s\n", call)
		}
		fmt.Printf("\nTotal: %d function(s)\n", len(calls))

		return nil
	},
}

// navCallersCmd finds what calls a function
var navCallersCmd = &cobra.Command{
	Use:   "callers <function> [--in <path>]",
	Short: "Show what calls a given function",
	Long: `Show all locations where a function is called.

This command searches through your codebase to find all invocations
of a specified function. It shows the file, line number, and code
for each call site.

Examples:
  desire-paths nav callers AuthService.Validate --in ./
  desire-paths nav callers processRequest --in ./src`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		functionName := args[0]

		searchPath := navInPath
		if searchPath == "" {
			searchPath = "."
		}

		// Resolve path
		absPath, err := filepath.Abs(searchPath)
		if err != nil {
			return fmt.Errorf("failed to resolve path: %w", err)
		}

		if cfg.Verbose {
			fmt.Printf("Searching for callers of %s in %s...\n", functionName, absPath)
		}

		// Find callers
		callSites, err := nav.FindCallers(functionName, absPath)
		if err != nil {
			return fmt.Errorf("failed to find callers: %w", err)
		}

		// Display results
		if len(callSites) == 0 {
			fmt.Printf("No callers found for %s\n", functionName)
			return nil
		}

		fmt.Printf("Callers of %s:\n\n", functionName)
		for _, site := range callSites {
			fmt.Printf("%s:%d: %s\n", site.File, site.Line, site.Code)
		}
		fmt.Printf("\nTotal: %d caller(s)\n", len(callSites))

		return nil
	},
}

// navDepsCmd shows dependencies of a file
var navDepsCmd = &cobra.Command{
	Use:   "deps <file>",
	Short: "Show dependencies of a file",
	Long: `Show all imports and dependencies of a file.

This command analyzes import statements and categorizes them as
internal (project-local) or external (libraries, standard library).

Examples:
  desire-paths nav deps pkg/api/handlers.go
  desire-paths nav deps src/components/App.tsx`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		filePath := args[0]

		// Resolve path
		absPath, err := filepath.Abs(filePath)
		if err != nil {
			return fmt.Errorf("failed to resolve path: %w", err)
		}

		// Check if file exists
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", absPath)
		}

		// Get dependencies
		deps, err := nav.GetDependencies(absPath)
		if err != nil {
			return fmt.Errorf("failed to get dependencies: %w", err)
		}

		// Categorize dependencies
		var internal, external []nav.Dependency
		for _, dep := range deps {
			if dep.IsExternal {
				external = append(external, dep)
			} else {
				internal = append(internal, dep)
			}
		}

		// Display results
		fmt.Printf("Dependencies of %s:\n\n", filePath)

		if len(internal) > 0 {
			fmt.Println("Internal:")
			for _, dep := range internal {
				fmt.Printf("  %s\n", dep.Path)
			}
		}

		if len(external) > 0 {
			fmt.Println("External:")
			for _, dep := range external {
				fmt.Printf("  %s\n", dep.Path)
			}
		}

		if len(deps) == 0 {
			fmt.Println("No dependencies found")
		} else {
			fmt.Printf("\nTotal: %d internal, %d external\n", len(internal), len(external))
		}

		return nil
	},
}

// navRdepsCmd shows reverse dependencies (what imports this file)
var navRdepsCmd = &cobra.Command{
	Use:   "rdeps <file> [--in <path>]",
	Short: "Show reverse dependencies (what imports this file)",
	Long: `Show all files that import or depend on a given file.

This command searches through your codebase to find all files that
import the specified file. Useful for understanding the impact of
changes to a particular file.

Examples:
  desire-paths nav rdeps pkg/auth/auth.go --in ./
  desire-paths nav rdeps src/utils/helpers.ts --in ./src`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetFile := args[0]

		searchPath := navInPath
		if searchPath == "" {
			searchPath = "."
		}

		// Resolve paths
		absTarget, err := filepath.Abs(targetFile)
		if err != nil {
			return fmt.Errorf("failed to resolve target path: %w", err)
		}

		absSearch, err := filepath.Abs(searchPath)
		if err != nil {
			return fmt.Errorf("failed to resolve search path: %w", err)
		}

		// Check if file exists
		if _, err := os.Stat(absTarget); os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", absTarget)
		}

		if cfg.Verbose {
			fmt.Printf("Finding reverse dependencies of %s in %s...\n", absTarget, absSearch)
		}

		// Find reverse dependencies
		importers, err := nav.FindReverseDeps(absTarget, absSearch)
		if err != nil {
			return fmt.Errorf("failed to find reverse dependencies: %w", err)
		}

		// Display results
		if len(importers) == 0 {
			fmt.Printf("No files import %s\n", targetFile)
			return nil
		}

		fmt.Printf("Files that import %s:\n\n", targetFile)
		for _, importer := range importers {
			fmt.Printf("  %s\n", importer)
		}
		fmt.Printf("\nTotal: %d file(s)\n", len(importers))

		return nil
	},
}

// navGraphCmd generates a dependency graph
var navGraphCmd = &cobra.Command{
	Use:   "graph [--root <path>] [--format <dot|text>]",
	Short: "Generate a dependency graph",
	Long: `Generate a dependency graph for your codebase.

This command analyzes import relationships and generates a visual
representation of dependencies. Supports DOT format (for Graphviz)
or simple text tree format.

Examples:
  desire-paths nav graph --root ./pkg --format dot > deps.dot
  desire-paths nav graph --root ./src --format text
  dot -Tpng deps.dot -o deps.png  # Convert DOT to PNG`,
	RunE: func(cmd *cobra.Command, args []string) error {
		rootPath := navRootPath
		if rootPath == "" {
			rootPath = "."
		}

		// Resolve path
		absPath, err := filepath.Abs(rootPath)
		if err != nil {
			return fmt.Errorf("failed to resolve path: %w", err)
		}

		// Check if path exists
		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			return fmt.Errorf("path does not exist: %s", absPath)
		}

		if cfg.Verbose {
			fmt.Printf("Generating %s dependency graph for %s...\n", navFormat, absPath)
		}

		// Generate graph
		output, err := nav.GenerateDependencyGraph(absPath, navFormat)
		if err != nil {
			return fmt.Errorf("failed to generate graph: %w", err)
		}

		fmt.Print(output)
		return nil
	},
}

func init() {
	// Add nav command to root
	rootCmd.AddCommand(navCmd)

	// Add subcommands
	navCmd.AddCommand(navCallsCmd)
	navCmd.AddCommand(navCallersCmd)
	navCmd.AddCommand(navDepsCmd)
	navCmd.AddCommand(navRdepsCmd)
	navCmd.AddCommand(navGraphCmd)

	// Flags for calls command
	navCallsCmd.Flags().StringVar(&navInPath, "in", "", "file containing the function")

	// Flags for callers command
	navCallersCmd.Flags().StringVar(&navInPath, "in", "", "directory to search (default: current directory)")

	// Flags for rdeps command
	navRdepsCmd.Flags().StringVar(&navInPath, "in", "", "directory to search (default: current directory)")

	// Flags for graph command
	navGraphCmd.Flags().StringVar(&navRootPath, "root", "", "root directory for graph (default: current directory)")
	navGraphCmd.Flags().StringVar(&navFormat, "format", "text", "output format: dot or text")
}
