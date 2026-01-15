package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/w1n5t0n/desire-paths/internal/tools/search"
)

var (
	// Flags for search commands
	searchCaseSensitive bool
	searchRegex         bool
	searchContext       int
	searchMax           int
	searchExtensions    string
	searchTypes         string
	searchJSON          bool
	searchSummaryOnly   bool
)

// searchCmd represents the search command group
var searchCmd = &cobra.Command{
	Use:     "search",
	Aliases: []string{"find", "grep"},
	Short:   "Intelligent code search with semantic context",
	Long: `Search code with understanding of programming constructs.

Unlike grep, this search understands:
- Function and class definitions vs usages
- Semantic context (which function contains the match)
- Code structure (comments, strings, imports, etc.)
- Language-specific patterns

Results are ranked by relevance and include contextual information
to help you quickly understand the code.

Supports Go, TypeScript, JavaScript, Python, and more.`,
}

// searchCodeCmd searches for arbitrary patterns
var searchCodeCmd = &cobra.Command{
	Use:   "code <query> [path]",
	Short: "Search for code patterns",
	Long: `Search for text or regex patterns in code.

Results include semantic context showing which function or class
contains each match, making it easier to understand the code.

Examples:
  desire-paths search code "handleError"
  desire-paths search code "TODO:" --types comment
  desire-paths search code "func.*Handler" --regex
  desire-paths search code "authenticate" ./pkg --case-sensitive`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runSearchCode,
}

// searchDefCmd searches for symbol definitions
var searchDefCmd = &cobra.Command{
	Use:   "def <symbol> [path]",
	Short: "Find symbol definitions",
	Long: `Find where a symbol (function, type, variable) is defined.

Filters results to only show actual definitions, not usages.
Useful for quickly jumping to where something is declared.

Examples:
  desire-paths search def ProcessPayment
  desire-paths search def UserService ./pkg
  desire-paths search def "Handler" --types function,type`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runSearchDef,
}

// searchRefsCmd searches for symbol references
var searchRefsCmd = &cobra.Command{
	Use:   "refs <symbol> [path]",
	Short: "Find symbol references/usages",
	Long: `Find all places where a symbol is used (not defined).

Useful for understanding the impact of changing a function
or understanding how something is used throughout the codebase.

Examples:
  desire-paths search refs ProcessPayment
  desire-paths search refs "userID" ./internal
  desire-paths search refs Handler --summary`,
	Args: cobra.RangeArgs(1, 2),
	RunE: runSearchRefs,
}

// searchTodoCmd searches for TODO/FIXME/etc patterns
var searchTodoCmd = &cobra.Command{
	Use:   "todo [path]",
	Short: "Find TODO, FIXME, HACK, and similar markers",
	Long: `Search for common code markers that indicate work to be done.

Finds TODO, FIXME, HACK, XXX, BUG, and DEPRECATED markers.

Examples:
  desire-paths search todo
  desire-paths search todo ./pkg
  desire-paths search todo --summary`,
	Args: cobra.MaximumNArgs(1),
	RunE: runSearchTodo,
}

func init() {
	// Add flags to code command
	searchCodeCmd.Flags().BoolVar(&searchCaseSensitive, "case-sensitive", false, "case-sensitive search")
	searchCodeCmd.Flags().BoolVar(&searchRegex, "regex", false, "treat query as regex")
	searchCodeCmd.Flags().IntVar(&searchContext, "context", 3, "lines of context around matches")
	searchCodeCmd.Flags().IntVar(&searchMax, "max", 100, "maximum results (0 = unlimited)")
	searchCodeCmd.Flags().StringVar(&searchExtensions, "ext", "", "file extensions (comma-separated)")
	searchCodeCmd.Flags().StringVar(&searchTypes, "types", "", "filter by match type: function,type,variable,comment,string,import,code")
	searchCodeCmd.Flags().BoolVar(&searchJSON, "json", false, "output as JSON")
	searchCodeCmd.Flags().BoolVar(&searchSummaryOnly, "summary", false, "show only summary")

	// Add flags to def command
	searchDefCmd.Flags().IntVar(&searchContext, "context", 3, "lines of context around matches")
	searchDefCmd.Flags().IntVar(&searchMax, "max", 50, "maximum results")
	searchDefCmd.Flags().StringVar(&searchExtensions, "ext", "", "file extensions (comma-separated)")
	searchDefCmd.Flags().BoolVar(&searchJSON, "json", false, "output as JSON")

	// Add flags to refs command
	searchRefsCmd.Flags().IntVar(&searchContext, "context", 2, "lines of context around matches")
	searchRefsCmd.Flags().IntVar(&searchMax, "max", 100, "maximum results")
	searchRefsCmd.Flags().StringVar(&searchExtensions, "ext", "", "file extensions (comma-separated)")
	searchRefsCmd.Flags().BoolVar(&searchJSON, "json", false, "output as JSON")
	searchRefsCmd.Flags().BoolVar(&searchSummaryOnly, "summary", false, "show only summary")

	// Add flags to todo command
	searchTodoCmd.Flags().IntVar(&searchContext, "context", 1, "lines of context around matches")
	searchTodoCmd.Flags().IntVar(&searchMax, "max", 100, "maximum results")
	searchTodoCmd.Flags().BoolVar(&searchJSON, "json", false, "output as JSON")
	searchTodoCmd.Flags().BoolVar(&searchSummaryOnly, "summary", false, "show only summary")

	// Add subcommands
	searchCmd.AddCommand(searchCodeCmd)
	searchCmd.AddCommand(searchDefCmd)
	searchCmd.AddCommand(searchRefsCmd)
	searchCmd.AddCommand(searchTodoCmd)

	// Add search to root
	rootCmd.AddCommand(searchCmd)
}

func getSearchOptions(query, path string) search.SearchOptions {
	options := search.DefaultSearchOptions()
	options.Query = query
	options.Path = path
	options.CaseSensitive = searchCaseSensitive
	options.UseRegex = searchRegex
	options.ContextLines = searchContext
	options.MaxResults = searchMax
	options.SemanticSearch = true

	if searchExtensions != "" {
		exts := strings.Split(searchExtensions, ",")
		for i, ext := range exts {
			ext = strings.TrimSpace(ext)
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			exts[i] = ext
		}
		options.Extensions = exts
	}

	if searchTypes != "" {
		options.MatchTypes = strings.Split(searchTypes, ",")
		for i, t := range options.MatchTypes {
			options.MatchTypes[i] = strings.TrimSpace(t)
		}
	}

	return options
}

func runSearchCode(cmd *cobra.Command, args []string) error {
	query := args[0]
	path := "."
	if len(args) > 1 {
		path = args[1]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := getSearchOptions(query, absPath)
	results, summary, err := search.Search(options)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	if searchJSON {
		output := struct {
			Results []search.SearchResult `json:"results"`
			Summary *search.SearchSummary `json:"summary"`
		}{
			Results: results,
			Summary: summary,
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(output)
	}

	if searchSummaryOnly {
		fmt.Print(search.FormatSummary(summary))
		return nil
	}

	if len(results) == 0 {
		fmt.Printf("No matches found for '%s'\n", query)
		return nil
	}

	// Format and print results
	printSearchResults(results, options.Path)
	fmt.Println()
	fmt.Print(search.FormatSummary(summary))

	return nil
}

func runSearchDef(cmd *cobra.Command, args []string) error {
	symbol := args[0]
	path := "."
	if len(args) > 1 {
		path = args[1]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := getSearchOptions(symbol, absPath)
	results, err := search.SearchDefinition(symbol, options)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	if searchJSON {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(results)
	}

	if len(results) == 0 {
		fmt.Printf("No definition found for '%s'\n", symbol)
		return nil
	}

	fmt.Printf("DEFINITIONS OF '%s'\n", symbol)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Found %d definition(s)\n\n", len(results))

	printSearchResults(results, absPath)

	return nil
}

func runSearchRefs(cmd *cobra.Command, args []string) error {
	symbol := args[0]
	path := "."
	if len(args) > 1 {
		path = args[1]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	options := getSearchOptions(symbol, absPath)
	results, summary, err := search.SearchReferences(symbol, options)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	if searchJSON {
		output := struct {
			Results []search.SearchResult `json:"results"`
			Summary *search.SearchSummary `json:"summary"`
		}{
			Results: results,
			Summary: summary,
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(output)
	}

	if searchSummaryOnly {
		fmt.Print(search.FormatSummary(summary))
		return nil
	}

	if len(results) == 0 {
		fmt.Printf("No references found for '%s'\n", symbol)
		return nil
	}

	fmt.Printf("REFERENCES TO '%s'\n", symbol)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Found %d reference(s)\n\n", len(results))

	printSearchResults(results, absPath)
	fmt.Println()
	fmt.Print(search.FormatSummary(summary))

	return nil
}

func runSearchTodo(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	// Search for common markers
	pattern := `TODO|FIXME|HACK|XXX|BUG|DEPRECATED`
	options := getSearchOptions(pattern, absPath)
	options.UseRegex = true
	options.MatchTypes = []string{"comment"}

	results, summary, err := search.Search(options)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	if searchJSON {
		output := struct {
			Results []search.SearchResult `json:"results"`
			Summary *search.SearchSummary `json:"summary"`
		}{
			Results: results,
			Summary: summary,
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(output)
	}

	if searchSummaryOnly {
		fmt.Println("CODE MARKERS SUMMARY")
		fmt.Println(strings.Repeat("=", 60))
		fmt.Printf("Total markers: %d\n", summary.TotalMatches)
		fmt.Printf("Files with markers: %d\n\n", summary.FileCount)

		if len(summary.TopFiles) > 0 {
			fmt.Println("Files with most markers:")
			for _, fc := range summary.TopFiles {
				fmt.Printf("  • %s: %d\n", fc.File, fc.Matches)
			}
		}
		return nil
	}

	if len(results) == 0 {
		fmt.Println("No TODO/FIXME/HACK markers found")
		return nil
	}

	fmt.Println("CODE MARKERS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Found %d marker(s)\n\n", len(results))

	// Group by marker type
	byType := make(map[string][]search.SearchResult)
	for _, r := range results {
		marker := extractMarker(r.Match)
		byType[marker] = append(byType[marker], r)
	}

	for marker, items := range byType {
		fmt.Printf("%s (%d):\n", marker, len(items))
		fmt.Println(strings.Repeat("-", 40))
		for _, r := range items {
			relPath, _ := filepath.Rel(absPath, r.File)
			fmt.Printf("  %s:%d\n", relPath, r.Line)
			fmt.Printf("    %s\n", strings.TrimSpace(r.Match))
			if r.Context != "" {
				fmt.Printf("    [in %s]\n", r.Context)
			}
		}
		fmt.Println()
	}

	return nil
}

func extractMarker(line string) string {
	markers := []string{"TODO", "FIXME", "HACK", "XXX", "BUG", "DEPRECATED"}
	upper := strings.ToUpper(line)
	for _, m := range markers {
		if strings.Contains(upper, m) {
			return m
		}
	}
	return "OTHER"
}

func printSearchResults(results []search.SearchResult, basePath string) {
	currentFile := ""
	for _, r := range results {
		relPath, _ := filepath.Rel(basePath, r.File)
		if relPath == "" {
			relPath = r.File
		}

		if relPath != currentFile {
			if currentFile != "" {
				fmt.Println()
			}
			fmt.Printf("FILE: %s (%s)\n", relPath, r.Language)
			fmt.Println(strings.Repeat("-", 60))
			currentFile = relPath
		}

		fmt.Printf("  Line %s", strconv.Itoa(r.Line))
		if r.Context != "" {
			fmt.Printf(" [%s]", r.Context)
		}
		fmt.Printf(" (%s)\n", r.MatchType)

		// Context before
		for _, line := range r.BeforeCtx {
			fmt.Printf("    %s\n", line)
		}

		// Match line
		fmt.Printf("  → %s\n", strings.TrimSpace(r.Match))

		// Context after
		for _, line := range r.AfterCtx {
			fmt.Printf("    %s\n", line)
		}
	}
}
