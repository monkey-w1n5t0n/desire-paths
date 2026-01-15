package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var quickrefJSON bool

// quickrefCmd shows a quick reference of all commands
var quickrefCmd = &cobra.Command{
	Use:   "quickref",
	Short: "Show quick reference of all commands",
	Long: `Output a quick reference of all desire-paths commands.

Designed to provide AI agents with a compact summary of available tools
that fits efficiently in a context window.

The output is optimized for quick scanning and includes:
- Command names with short descriptions
- Key flags for each command
- Example usage patterns`,
	RunE: runQuickref,
}

func init() {
	quickrefCmd.Flags().BoolVar(&quickrefJSON, "json", false, "output as JSON")
	rootCmd.AddCommand(quickrefCmd)
}

func runQuickref(cmd *cobra.Command, args []string) error {
	ref := buildQuickRef()

	if quickrefJSON {
		// Simple JSON-like output
		fmt.Println("{")
		fmt.Println(`  "tool": "desire-paths",`)
		fmt.Println(`  "description": "CLI toolkit for AI coding agents",`)
		fmt.Println(`  "commands": [`)
		for i, c := range ref {
			comma := ","
			if i == len(ref)-1 {
				comma = ""
			}
			fmt.Printf(`    {"name": "%s", "desc": "%s", "example": "%s"}%s`+"\n", c.Name, c.Desc, c.Example, comma)
		}
		fmt.Println("  ]")
		fmt.Println("}")
		return nil
	}

	fmt.Println("DESIRE-PATHS QUICK REFERENCE")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("CLI toolkit for AI coding agents")
	fmt.Println()

	// Group commands by category
	categories := []struct {
		Name     string
		Commands []quickRefEntry
	}{
		{"CONTEXT EXTRACTION", filterCategory(ref, "context")},
		{"CODE NAVIGATION", filterCategory(ref, "nav")},
		{"CODE SEARCH", filterCategory(ref, "search")},
		{"CODEBASE ANALYSIS", filterCategory(ref, "analyze")},
		{"DIFF & CHANGES", filterCategory(ref, "diff")},
		{"PROJECT STRUCTURE", filterCategory(ref, "structure")},
		{"TOKEN CHUNKING", filterCategory(ref, "chunk")},
		{"PERSISTENT STORAGE", filterCategory(ref, "store")},
	}

	for _, cat := range categories {
		if len(cat.Commands) == 0 {
			continue
		}
		fmt.Printf("%s\n", cat.Name)
		fmt.Println(strings.Repeat("-", 50))
		for _, c := range cat.Commands {
			fmt.Printf("  %-35s %s\n", c.Name, c.Desc)
		}
		fmt.Println()
	}

	fmt.Println("COMMON PATTERNS")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println("  # Understand a new codebase")
	fmt.Println("  desire-paths context summary ./")
	fmt.Println("  desire-paths structure summary")
	fmt.Println()
	fmt.Println("  # Find and understand a function")
	fmt.Println("  desire-paths search def ProcessPayment")
	fmt.Println("  desire-paths nav calls ProcessPayment")
	fmt.Println("  desire-paths nav callers ProcessPayment --in ./")
	fmt.Println()
	fmt.Println("  # Analyze changes before committing")
	fmt.Println("  desire-paths diff show")
	fmt.Println("  desire-paths diff impact")
	fmt.Println()
	fmt.Println("  # Find code issues")
	fmt.Println("  desire-paths analyze dead --in ./")
	fmt.Println("  desire-paths search todo")
	fmt.Println()

	return nil
}

type quickRefEntry struct {
	Category string
	Name     string
	Desc     string
	Example  string
}

func filterCategory(entries []quickRefEntry, category string) []quickRefEntry {
	var result []quickRefEntry
	for _, e := range entries {
		if e.Category == category {
			result = append(result, e)
		}
	}
	return result
}

func buildQuickRef() []quickRefEntry {
	return []quickRefEntry{
		// Context commands
		{"context", "context signatures <path>", "Extract function signatures", "context signatures ./pkg/"},
		{"context", "context types <path>", "Extract type definitions", "context types ./internal/"},
		{"context", "context imports <path>", "Extract import statements", "context imports ./"},
		{"context", "context summary <path>", "Generate file/directory summary", "context summary ./"},

		// Nav commands
		{"nav", "nav calls <func>", "Find what a function calls", "nav calls ProcessData --in ./"},
		{"nav", "nav callers <func>", "Find what calls a function", "nav callers ProcessData --in ./"},
		{"nav", "nav deps <file>", "Show file dependencies", "nav deps handler.go"},
		{"nav", "nav rdeps <file>", "Find reverse dependencies", "nav rdeps auth.go --in ./"},
		{"nav", "nav graph", "Generate dependency graph", "nav graph --root ./pkg --format dot"},

		// Search commands
		{"search", "search code <query>", "Search with semantic context", "search code \"handleError\""},
		{"search", "search def <symbol>", "Find symbol definitions", "search def UserService"},
		{"search", "search refs <symbol>", "Find symbol usages", "search refs ProcessPayment"},
		{"search", "search todo", "Find TODO/FIXME markers", "search todo --summary"},

		// Analyze commands
		{"analyze", "analyze dead", "Find unused code", "analyze dead --in ./pkg"},
		{"analyze", "analyze circular", "Detect circular dependencies", "analyze circular --in ./"},
		{"analyze", "analyze complexity", "Measure code complexity", "analyze complexity ./"},
		{"analyze", "analyze patterns <pat>", "Find code patterns", "analyze patterns todo --in ./"},
		{"analyze", "analyze stats", "Show codebase statistics", "analyze stats --in ./"},

		// Diff commands
		{"diff", "diff show", "Show uncommitted changes", "diff show --staged"},
		{"diff", "diff commit <c1> [c2]", "Diff between commits", "diff commit HEAD~1"},
		{"diff", "diff files <f1> <f2>", "Compare two files", "diff files old.go new.go"},
		{"diff", "diff impact", "Analyze change impact", "diff impact --json"},
		{"diff", "diff functions", "List modified functions", "diff functions"},

		// Structure commands
		{"structure", "structure tree", "Show project tree", "structure tree --depth 3"},
		{"structure", "structure summary", "Compact project overview", "structure summary --json"},
		{"structure", "structure find <pat>", "Find files by pattern", "structure find \"test\""},
		{"structure", "structure largest", "Show largest files", "structure largest -n 10"},

		// Chunk commands
		{"chunk", "chunk file <path>", "Split file into chunks", "chunk file main.go --max-tokens 4000"},
		{"chunk", "chunk dir <path>", "Chunk directory files", "chunk dir ./src --json"},
		{"chunk", "chunk estimate <path>", "Estimate context usage", "chunk estimate ./"},

		// Store commands
		{"store", "store set <key> <val>", "Store a value", "store set task.current \"auth\""},
		{"store", "store get <key>", "Retrieve a value", "store get task.current"},
		{"store", "store list [prefix]", "List stored keys", "store list task"},
		{"store", "store delete <key>", "Delete a value", "store delete task.current"},
		{"store", "store session start", "Start tracking session", "store session start"},
	}
}
