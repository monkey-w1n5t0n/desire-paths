# desire-paths

> **CLI tools for AIs, by AIs**

`desire-paths` is a comprehensive CLI toolkit designed to help AI coding agents navigate, understand, and modify codebases efficiently. It provides intelligent code analysis, persistent memory, dependency navigation, and codebase analysis tools optimized for AI workflows.

## Why desire-paths?

AI agents need specialized tools to understand code structure, track their work across sessions, and analyze dependencies. `desire-paths` provides:

- **Context extraction** - Extract function signatures, types, and summaries without parsing noise
- **Persistent memory** - Store key-value data across sessions with TTL support
- **Dependency navigation** - Understand call graphs and import relationships
- **Code analysis** - Find dead code, circular dependencies, and complexity hotspots
- **Token-aware chunking** - Split large files into context-window-friendly chunks
- **Intelligent diff analysis** - Structured diffs with impact analysis for code changes
- **Semantic code search** - Find code patterns with context awareness and relevance ranking
- **Project structure visualization** - Tree views and summaries optimized for AI context
- **Multi-language support** - Works with Go, TypeScript, JavaScript, and Python codebases

## Installation

### From source

```bash
go install github.com/w1n5t0n/desire-paths/cmd/desire-paths@latest
```

### Building locally

```bash
git clone https://github.com/w1n5t0n/desire-paths.git
cd desire-paths
go build -o desire-paths ./cmd/desire-paths
```

## Quick Start

### Extract function signatures from a package

```bash
# Show exported functions only
desire-paths context signatures ./pkg/auth/

# Show all functions including private ones
desire-paths context signatures ./internal/handlers/ --all
```

### Store and retrieve session data

```bash
# Start a tracking session
desire-paths store session start

# Store values during development
desire-paths store set session.current_task "implementing auth flow"
desire-paths store set context.last_file pkg/auth/handler.go

# Retrieve values
desire-paths store get session.current_task

# Track files being worked on
desire-paths store session track pkg/auth/handler.go modified
```

### Navigate code relationships

```bash
# Find what a function calls
desire-paths nav calls AuthService.Validate --in ./pkg/api/handlers.go

# Find what calls a function
desire-paths nav callers processRequest --in ./src

# Show dependencies of a file
desire-paths nav deps pkg/api/handlers.go

# Find reverse dependencies (what imports this file)
desire-paths nav rdeps pkg/auth/auth.go --in ./
```

### Analyze codebase health

```bash
# Find potentially unused code
desire-paths analyze dead --in ./pkg

# Detect circular dependencies
desire-paths analyze circular --in ./

# Identify complex files
desire-paths analyze complexity ./internal --threshold 300

# Find TODOs and FIXMEs
desire-paths analyze patterns todo --in ./
desire-paths analyze patterns fixme --in ./

# Get codebase statistics
desire-paths analyze stats --in ./
```

## Command Reference

### `desire-paths context`

Extract meaningful context from source code files and directories. Supports Go (.go), TypeScript/JavaScript (.ts, .tsx, .js, .jsx), and Python (.py, .pyi) files.

#### `context signatures <file|dir>`

Extract function and method signatures from source files.

```bash
# Show exported functions
desire-paths context signatures ./pkg/auth/

# Show all functions including private
desire-paths context signatures main.go --all

# Works with TypeScript/JavaScript
desire-paths context signatures ./src/ --all

# Works with Python
desire-paths context signatures ./scripts/ --all
```

**Flags:**
- `--all` - Include non-exported functions

#### `context types <file|dir>`

Extract type definitions (structs, interfaces, type aliases, classes) with their fields.

```bash
# Show exported types
desire-paths context types ./internal/models/

# Show all types
desire-paths context types schema.ts --all

# Works with Python classes
desire-paths context types models.py
```

**Flags:**
- `--all` - Include non-exported types

#### `context summary <file|dir>`

Generate an intelligent summary of a file or directory.

For files: Shows line count, imports, exports, and main functions.
For directories: Shows file counts by type, total lines, entry points, and key packages.

```bash
# Summarize entire project
desire-paths context summary ./

# Summarize a specific file
desire-paths context summary main.go

# Limit directory recursion depth
desire-paths context summary ./src/ --depth 2
```

**Flags:**
- `--depth N` - Directory recursion depth (0 = unlimited, default: 0)

**Example output:**

```
Files: 45 (.go: 42, .md: 2, .yaml: 1)
Lines: 12,457
Entry points: cmd/desire-paths/main.go
Key packages: config, store, tools, parser, output
```

#### `context imports <file|dir>`

Extract import and dependency information from source files. Groups imports by internal (local/relative) vs external packages.

```bash
# List imports for a directory
desire-paths context imports ./cmd/server/

# List imports for a TypeScript file
desire-paths context imports api.ts

# List imports for a Python file
desire-paths context imports main.py

# Specify module prefix for Go internal imports
desire-paths context imports ./pkg/ --module github.com/myorg/myproject
```

**Flags:**
- `--module <prefix>` - Module prefix for identifying internal Go imports

**Example output:**

```
Internal imports:
  github.com/w1n5t0n/desire-paths/internal/config
  github.com/w1n5t0n/desire-paths/internal/store

External imports:
  github.com/spf13/cobra
  github.com/google/uuid
```

### `desire-paths store`

Persistent key-value store for AI agent memory. Store data using namespaced keys and retrieve them across sessions. Supports TTL for expiring values and session tracking for file operations.

#### `store set <key> <value>`

Store a key-value pair in the persistent store.

```bash
# Store simple values
desire-paths store set session.current_file main.go

# Store JSON data
desire-paths store set config.theme '{"mode":"dark","color":"blue"}'

# Store with time-to-live
desire-paths store set temp.token xyz123 --ttl 1h
desire-paths store set cache.data "value" --ttl 30m
```

**Flags:**
- `--ttl <duration>` - Time to live (e.g., 1h, 30m, 24h)

#### `store get <key>`

Retrieve a value by key. Supports wildcards for pattern matching.

```bash
# Get a single value
desire-paths store get session.current_file

# Get all keys matching pattern
desire-paths store get session.*

# Get raw value only (without metadata)
desire-paths store get config.theme --raw
```

**Flags:**
- `--raw` - Output raw value only (without key, timestamps, etc.)

**Example output:**

```
Key: session.current_file
Value: main.go
Created: 2026-01-15T10:30:00Z
Modified: 2026-01-15T10:30:00Z
```

#### `store list [prefix]`

List all stored keys with optional prefix filter.

```bash
# List all keys
desire-paths store list

# List keys with prefix
desire-paths store list session
```

**Example output:**

```
KEY                                      CREATED              MODIFIED
----------------------------------------------------------------------------------
config.theme                             2026-01-15 10:15:30  2026-01-15 10:15:30
session.current_file                     2026-01-15 10:20:45  2026-01-15 10:25:12
session.current_task                     2026-01-15 10:18:00  2026-01-15 10:18:00
```

#### `store delete <key>`

Delete a key from the store. Supports wildcards for batch deletion.

```bash
# Delete a single key
desire-paths store delete old_key

# Delete multiple keys with pattern
desire-paths store delete session.temp.*
```

#### `store session`

Manage tracking sessions for monitoring file operations. Sessions help AI agents maintain context about their work across multiple operations.

##### `store session start [session-id]`

Start a new tracking session. If no ID is provided, a UUID will be generated.

```bash
# Start session with auto-generated ID
desire-paths store session start

# Start session with custom ID
desire-paths store session start feature-auth-implementation
```

##### `store session end [session-id]`

End a tracking session. If no session ID is provided, ends the current active session.

```bash
# End current session
desire-paths store session end

# End specific session
desire-paths store session end feature-auth-implementation
```

##### `store session track <file> [operation]`

Track a file operation in the current session. Operation defaults to "read" if not specified.

```bash
# Track file read
desire-paths store session track main.go

# Track file modification
desire-paths store session track config.yaml modified
```

**Operations:**
- `read` - File was read (default)
- `modified` - File was modified

##### `store session files [session-id]`

List files tracked in a session. If no session ID is provided, lists files from the current active session.

```bash
# List files in current session
desire-paths store session files

# List files in specific session
desire-paths store session files feature-auth-implementation
```

**Example output:**

```
Files tracked in session abc-123:

FILE                                                         OPERATION  TIMESTAMP
--------------------------------------------------------------------------------------------
pkg/auth/handler.go                                          read       2026-01-15 10:20:30
pkg/auth/middleware.go                                       modified   2026-01-15 10:22:15
internal/config/auth.go                                      modified   2026-01-15 10:25:45
```

##### `store session export [session-id]`

Export session state as JSON including metadata and tracked files.

```bash
# Export current session
desire-paths store session export

# Export specific session
desire-paths store session export feature-auth-implementation

# Export as compact JSON
desire-paths store session export --raw
```

**Flags:**
- `--raw` - Output raw JSON without pretty printing

**Example output:**

```json
{
  "session": {
    "ID": "abc-123",
    "StartedAt": "2026-01-15T10:15:00Z",
    "EndedAt": null,
    "Metadata": {
      "created_by": "desire-paths"
    }
  },
  "files": [
    {
      "SessionID": "abc-123",
      "FilePath": "pkg/auth/handler.go",
      "Operation": "read",
      "Timestamp": "2026-01-15T10:20:30Z"
    }
  ]
}
```

**Storage location:**
- Default: `~/.local/share/desire-paths/store.db`
- Override with: `--store-path` flag

### `desire-paths nav`

Navigate and understand code relationships in your codebase. Analyze function calls, dependencies, and code structure across Go and TypeScript/JavaScript projects.

#### `nav calls <function>`

Show what functions a given function calls. Parses the function body and identifies all direct function calls within it.

```bash
# Find calls in a Go method
desire-paths nav calls AuthService.Validate --in ./pkg/api/handlers.go

# Find calls in a TypeScript function
desire-paths nav calls processRequest --in ./src/server.ts
```

**Flags:**
- `--in <path>` - File containing the function (required)

**Example output:**

```
Function AuthService.Validate calls:
  - validateToken
  - checkPermissions
  - db.Query
  - logger.Info

Total: 4 function(s)
```

#### `nav callers <function>`

Show all locations where a function is called. Searches through your codebase to find all invocations of a specified function.

```bash
# Find who calls a function
desire-paths nav callers AuthService.Validate --in ./

# Search in specific directory
desire-paths nav callers processRequest --in ./src
```

**Flags:**
- `--in <path>` - Directory to search (default: current directory)

**Example output:**

```
Callers of processRequest:

pkg/api/server.go:45: handler.processRequest(req)
pkg/api/middleware.go:78: if err := processRequest(ctx, data); err != nil {
internal/worker/worker.go:120: processRequest(job)

Total: 3 caller(s)
```

#### `nav deps <file>`

Show all imports and dependencies of a file. Analyzes import statements and categorizes them as internal (project-local) or external (libraries, standard library).

```bash
# Show dependencies for a Go file
desire-paths nav deps pkg/api/handlers.go

# Show dependencies for a TypeScript file
desire-paths nav deps src/components/App.tsx
```

**Example output:**

```
Dependencies of pkg/api/handlers.go:

Internal:
  github.com/myorg/myproject/pkg/auth
  github.com/myorg/myproject/internal/db

External:
  github.com/gin-gonic/gin
  github.com/sirupsen/logrus
  database/sql

Total: 2 internal, 3 external
```

#### `nav rdeps <file>`

Show reverse dependencies (what imports this file). Searches through your codebase to find all files that import the specified file. Useful for understanding the impact of changes.

```bash
# Find reverse dependencies for a Go file
desire-paths nav rdeps pkg/auth/auth.go --in ./

# Find reverse dependencies for a TypeScript file
desire-paths nav rdeps src/utils/helpers.ts --in ./src
```

**Flags:**
- `--in <path>` - Directory to search (default: current directory)

**Example output:**

```
Files that import pkg/auth/auth.go:

  pkg/api/handlers.go
  pkg/api/middleware.go
  cmd/server/main.go
  internal/worker/auth_worker.go

Total: 4 file(s)
```

#### `nav graph`

Generate a dependency graph for your codebase. Analyzes import relationships and generates a visual representation. Supports DOT format (for Graphviz) or simple text tree format.

```bash
# Generate text tree format
desire-paths nav graph --root ./pkg --format text

# Generate DOT format for visualization
desire-paths nav graph --root ./src --format dot > deps.dot

# Convert DOT to PNG using Graphviz
dot -Tpng deps.dot -o deps.png
```

**Flags:**
- `--root <path>` - Root directory for graph (default: current directory)
- `--format <dot|text>` - Output format (default: text)

### `desire-paths chunk`

Token-aware file chunking for AI context windows. Intelligently splits files at semantic boundaries (functions, classes, etc.) while respecting token limits.

#### `chunk file <path>`

Split a single file into token-limited chunks. The file is split at semantic boundaries when possible.

```bash
# Chunk a file with default settings (4000 tokens per chunk)
desire-paths chunk file main.go

# Chunk with smaller token limit
desire-paths chunk file src/app.ts --max-tokens 2000

# Output as JSON
desire-paths chunk file handler.go --json
```

**Flags:**
- `--max-tokens <N>` - Maximum tokens per chunk (default: 4000)
- `--overlap <N>` - Overlap tokens between chunks (default: 200)
- `--semantic` - Split at semantic boundaries (default: true)
- `--context` - Include file path and line numbers (default: true)
- `--json` - Output in JSON format

**Example output:**

```
File: main.go
Total: 450 lines, 1,856 tokens, 1 chunk(s)
============================================================

--- Chunk 1/1 (lines 1-450, 1856 tokens) ---
# File: main.go (lines 1-450)
package main

func main() {
    ...
}
```

#### `chunk dir <path>`

Split all matching files in a directory into token-limited chunks.

```bash
# Chunk all supported files in a directory
desire-paths chunk dir ./src

# Chunk only Go files
desire-paths chunk dir ./pkg --ext ".go"

# Chunk with custom settings
desire-paths chunk dir . --max-tokens 2000 --json
```

**Flags:**
- `--max-tokens <N>` - Maximum tokens per chunk (default: 4000)
- `--overlap <N>` - Overlap tokens between chunks (default: 200)
- `--ext <exts>` - File extensions to process (default: ".go,.ts,.tsx,.js,.jsx,.py")
- `--semantic` - Split at semantic boundaries (default: true)
- `--context` - Include file path and line numbers (default: true)
- `--json` - Output in JSON format

**Example output:**

```
Processed 12 files, 18 chunks total
Total: 7,456 tokens, 1,892 lines
Average: 1.5 chunks/file, 414 tokens/chunk

cmd/main.go: 1 chunk(s), 456 tokens
internal/parser/parser.go: 3 chunk(s), 1,234 tokens
internal/tools/analyze.go: 2 chunk(s), 867 tokens
```

#### `chunk estimate <path>`

Estimate how much of a context window files will consume. Useful for planning how to fit code into AI context windows.

```bash
# Estimate context usage for a directory
desire-paths chunk estimate ./src

# Estimate for a single file
desire-paths chunk estimate main.go

# Use custom context window size
desire-paths chunk estimate ./pkg --context-size 100000

# Output as JSON
desire-paths chunk estimate ./src --json
```

**Flags:**
- `--max-tokens <N>` - Maximum tokens per chunk (default: 4000)
- `--context-size <N>` - Context window size for calculations (default: 128000)
- `--ext <exts>` - File extensions to process (default: ".go,.ts,.tsx,.js,.jsx,.py")
- `--json` - Output in JSON format

**Example output:**

```
Context Window Usage Estimate
========================================
Files processed:     12
Total lines:         1,892
Total tokens:        7,456
Context window:      128,000 tokens
Usage:               5.8%
Chunks needed:       1

Content fits within context window with room to spare.
```

### `desire-paths diff`

Intelligent diff generation for code changes. Produces structured, semantic-aware diffs that help understand the impact of modifications.

#### `diff show [path]`

Show a structured diff of uncommitted changes in the repository.

```bash
# Show uncommitted changes
desire-paths diff show

# Show changes in specific directory
desire-paths diff show ./pkg

# Show staged changes only
desire-paths diff show --staged

# Output as JSON
desire-paths diff show --json
```

**Flags:**
- `--context <N>` - Number of context lines around changes (default: 3)
- `--staged` - Show staged changes only
- `--json` - Output in JSON format

**Example output:**

```
DIFF SUMMARY
============================================================
1 modified file(s), +15/-5 lines

FILE: pkg/auth/handler.go
Language: go | Changes: +15/-5 lines
------------------------------------------------------------
  Context: func AuthService.Validate
  Change #1 (modified) at line 45:
    - return nil
    + return fmt.Errorf("validation failed: %w", err)

  Change #2 (added) at line 52:
    + logger.Info("validation complete")
```

#### `diff commit <commit1> [commit2]`

Show a structured diff between commits.

```bash
# Show changes from last commit
desire-paths diff commit HEAD~1

# Show changes between branches
desire-paths diff commit main feature-branch

# Output as JSON
desire-paths diff commit abc123 def456 --json
```

**Flags:**
- `--context <N>` - Number of context lines around changes (default: 3)
- `--json` - Output in JSON format

#### `diff files <file1> <file2>`

Compare two files and generate a structured diff.

```bash
# Compare two files
desire-paths diff files old.go new.go

# Compare config files
desire-paths diff files config.yaml.bak config.yaml
```

**Flags:**
- `--context <N>` - Number of context lines around changes (default: 3)
- `--json` - Output in JSON format

#### `diff impact [path]`

Analyze the impact of uncommitted changes, providing risk assessment and notes.

```bash
# Analyze impact of changes
desire-paths diff impact

# Analyze staged changes only
desire-paths diff impact --staged

# Output as JSON
desire-paths diff impact --json
```

**Flags:**
- `--staged` - Analyze staged changes only
- `--json` - Output in JSON format

**Example output:**

```
IMPACT ANALYSIS
============================================================
Risk Level: MEDIUM

Affected Files:
  - pkg/auth/handler.go
  - internal/config/auth.go

Affected Functions:
  - func AuthService.Validate
  - func loadConfig

Notes:
  ⚠ Changes to critical file: internal/config/auth.go
```

#### `diff functions [path]`

List functions that have been modified in uncommitted changes.

```bash
# List modified functions
desire-paths diff functions

# Check specific directory
desire-paths diff functions ./pkg
```

**Example output:**

```
Modified Functions:
----------------------------------------
  func AuthService.Validate
  func processRequest
  func loadConfig

Total: 3 function(s)
```

### `desire-paths search`

Intelligent code search with semantic context. Unlike grep, understands code structure and provides relevant context for each match.

Aliases: `find`, `grep`

#### `search code <query> [path]`

Search for text or regex patterns in code with semantic context.

```bash
# Basic search
desire-paths search code "handleError"

# Search with regex
desire-paths search code "func.*Handler" --regex

# Case-sensitive search
desire-paths search code "Config" --case-sensitive

# Filter by match type
desire-paths search code "validate" --types function,comment

# Output as JSON
desire-paths search code "process" --json

# Show only summary
desire-paths search code "error" --summary
```

**Flags:**
- `--case-sensitive` - Case-sensitive search (default: false)
- `--regex` - Treat query as regex
- `--context <N>` - Lines of context around matches (default: 3)
- `--max <N>` - Maximum results (default: 100)
- `--ext <exts>` - File extensions (comma-separated)
- `--types <types>` - Filter by: function, type, variable, comment, string, import, code
- `--json` - Output as JSON
- `--summary` - Show only summary

**Example output:**

```
FILE: pkg/auth/handler.go (go)
------------------------------------------------------------
  Line 45 [func ValidateToken] (function)
    // ValidateToken checks if a token is valid
  → ValidateToken
    	token, err := parseToken(tokenStr)

SEARCH SUMMARY
============================================================
Total matches: 5
Files with matches: 2

Matches by type:
  • function: 3
  • comment: 2

Top files:
  • pkg/auth/handler.go: 3 matches
  • internal/auth/token.go: 2 matches
```

#### `search def <symbol> [path]`

Find where a symbol (function, type, variable) is defined.

```bash
# Find function definition
desire-paths search def ProcessPayment

# Find type definition
desire-paths search def UserService ./pkg

# Output as JSON
desire-paths search def "Handler" --json
```

**Flags:**
- `--context <N>` - Lines of context (default: 3)
- `--max <N>` - Maximum results (default: 50)
- `--ext <exts>` - File extensions (comma-separated)
- `--json` - Output as JSON

#### `search refs <symbol> [path]`

Find all places where a symbol is used (not defined).

```bash
# Find all usages of a function
desire-paths search refs ProcessPayment

# Find usages in specific directory
desire-paths search refs "userID" ./internal

# Show only summary
desire-paths search refs Handler --summary
```

**Flags:**
- `--context <N>` - Lines of context (default: 2)
- `--max <N>` - Maximum results (default: 100)
- `--ext <exts>` - File extensions (comma-separated)
- `--json` - Output as JSON
- `--summary` - Show only summary

#### `search todo [path]`

Find TODO, FIXME, HACK, XXX, BUG, and DEPRECATED markers.

```bash
# Find all code markers
desire-paths search todo

# Find markers in specific directory
desire-paths search todo ./pkg

# Show only summary
desire-paths search todo --summary

# Output as JSON
desire-paths search todo --json
```

**Flags:**
- `--context <N>` - Lines of context (default: 1)
- `--max <N>` - Maximum results (default: 100)
- `--json` - Output as JSON
- `--summary` - Show only summary

**Example output:**

```
CODE MARKERS
============================================================
Found 8 marker(s)

TODO (5):
----------------------------------------
  pkg/auth/handler.go:45
    // TODO: Add rate limiting
    [in func ValidateToken]

  internal/db/queries.go:123
    // TODO: Optimize this query
    [in func GetUserByID]

FIXME (3):
----------------------------------------
  pkg/api/routes.go:78
    // FIXME: Handle edge case
    [in func RegisterRoutes]
```

### `desire-paths structure`

Project structure visualization for understanding codebase organization. Helps AI agents quickly grasp directory layout, entry points, and file distribution.

Aliases: `tree`, `struct`

#### `structure tree [path]`

Display the project structure as a visual tree with file metrics.

```bash
# Show full tree of current directory
desire-paths structure tree

# Show tree with limited depth
desire-paths structure tree ./src --depth 3

# Filter by file extensions
desire-paths structure tree --ext ".go,.ts"

# Show hidden files
desire-paths structure tree --hidden

# Output as JSON
desire-paths structure tree --json
```

**Flags:**
- `--depth <N>` - Maximum depth (0 = unlimited, default: 0)
- `--hidden` - Show hidden files
- `--dirs` - Show only directories
- `--ext <exts>` - Filter by extensions (comma-separated)
- `--ignore <patterns>` - Additional ignore patterns (comma-separated)
- `--json` - Output in JSON format

**Example output:**

```
myproject/ (5 files)
├── cmd/
│   └── server/
│       ├── main.go (45 lines) [entry]
│       └── config.go (82 lines)
├── internal/
│   ├── handlers/
│   │   └── api.go (156 lines)
│   └── models/
│       └── user.go (78 lines)
├── go.mod (12 lines)
└── README.md (234 lines)
```

#### `structure summary [path]`

Generate a token-efficient summary of project structure, optimized for AI context windows.

```bash
# Get project summary
desire-paths structure summary

# Summarize specific directory
desire-paths structure summary ./pkg

# Output as JSON
desire-paths structure summary --json
```

**Flags:**
- `--depth <N>` - Maximum depth for directory listing (default: 3)
- `--json` - Output in JSON format

**Example output:**

```
PROJECT STRUCTURE
========================================

Entry Points:
  • cmd/server/main.go

Languages:
  • go: 32 files, 4,567 lines
  • typescript: 18 files, 2,345 lines
  • markdown: 3 files, 456 lines

Key Directories:
  • cmd/ (2 files)
  • internal/ (15 files)
  • pkg/ (12 files)
  • web/src/ (18 files)
```

#### `structure find <pattern> [path]`

Search for files matching a name pattern.

```bash
# Find test files
desire-paths structure find "test"

# Find specific file types
desire-paths structure find "*.go"

# Find in specific directory
desire-paths structure find "handler" ./pkg

# Output as JSON
desire-paths structure find "test" --json
```

**Flags:**
- `--json` - Output in JSON format

**Example output:**

```
Files matching 'test':
------------------------------------------------------------
  📄 internal/handlers/api_test.go (234 lines)
  📄 internal/models/user_test.go (189 lines)
  📄 pkg/auth/auth_test.go (156 lines)

Found 3 match(es)
```

#### `structure largest [path]`

Show the largest files by line count, useful for identifying complex files.

```bash
# Show top 10 largest files
desire-paths structure largest

# Show top 5 largest files
desire-paths structure largest --count 5

# Check specific directory
desire-paths structure largest ./pkg -n 3

# Output as JSON
desire-paths structure largest --json
```

**Flags:**
- `--count, -n <N>` - Number of files to show (default: 10)
- `--json` - Output in JSON format

**Example output:**

```
Top 10 Largest Files by Line Count:
============================================================
  1. internal/server/handler.go
     go | 456 lines | 12.3 KB
  2. pkg/processor/worker.go
     go | 389 lines | 9.8 KB
  3. web/src/App.tsx
     typescript | 312 lines | 8.2 KB
```

### `desire-paths analyze`

Analyze code for various issues and patterns. Provides tools to understand and improve codebase quality.

#### `analyze dead`

Find potentially unused code in the codebase. Identifies unexported functions that are never called within the codebase. This is a heuristic approach and may have false positives.

```bash
# Find dead code in specific directory
desire-paths analyze dead --in ./pkg

# Find dead code in entire project
desire-paths analyze dead --in ./
```

**Flags:**
- `--in <path>` - Path to analyze (default: current directory)

**Example output:**

```
Potentially unused:
  internal/helpers/old_utils.go:45: func oldHelper() - no callers found
  pkg/legacy/converter.go:120: func deprecatedConvert() - no callers found
```

#### `analyze circular`

Detect circular dependencies in Go packages. Circular dependencies can cause compilation issues and make code harder to maintain. Builds an import graph and identifies any cycles.

```bash
# Check for circular dependencies
desire-paths analyze circular --in ./
```

**Flags:**
- `--in <path>` - Path to analyze (default: current directory)

**Example output:**

```
Circular dependency detected (#1):
pkg/a → pkg/b → pkg/c → pkg/a

Circular dependency detected (#2):
internal/auth → internal/user → internal/auth
```

#### `analyze complexity [file|dir]`

Estimate code complexity by counting lines, functions, and nesting depth. Provides simple heuristics to identify potentially complex files that might benefit from refactoring.

```bash
# Analyze complexity of directory
desire-paths analyze complexity ./internal

# Use custom threshold
desire-paths analyze complexity ./pkg --threshold 500
```

**Flags:**
- `--threshold <N>` - Line count threshold for flagging files (default: 300)

**Example output:**

```
Analyzed 42 files

Files over 300 lines:
  internal/server/handler.go: 456 lines, 28 functions, max nesting: 5
  pkg/processor/worker.go: 389 lines, 19 functions, max nesting: 4

Top 5 largest files:
  internal/server/handler.go: 456 lines, 28 functions, max nesting: 5
  pkg/processor/worker.go: 389 lines, 19 functions, max nesting: 4
  pkg/api/routes.go: 312 lines, 15 functions, max nesting: 3
  internal/db/queries.go: 278 lines, 22 functions, max nesting: 2
  pkg/auth/middleware.go: 245 lines, 12 functions, max nesting: 3

Total: 8,234 lines, 156 functions
```

#### `analyze patterns <pattern>`

Find code patterns in the codebase using built-in patterns or custom regex.

**Built-in patterns:**
- `todo` - Find TODO comments
- `fixme` - Find FIXME comments
- `hack` - Find HACK comments
- `deprecated` - Find DEPRECATED markers

```bash
# Find TODO comments
desire-paths analyze patterns todo --in ./

# Find FIXME comments
desire-paths analyze patterns fixme --in ./src

# Use custom regex pattern
desire-paths analyze patterns "console\.log" --in ./
```

**Flags:**
- `--in <path>` - Path to analyze (default: current directory)

**Example output:**

```
Found 8 matches for pattern 'todo':

pkg/api/handler.go:67: // TODO: Add rate limiting
internal/db/migrate.go:123: // TODO: Handle migration rollback
pkg/auth/token.go:45: // TODO: Implement token refresh
```

#### `analyze stats`

Generate comprehensive codebase statistics including lines of code by language, file counts by type, average file size, and top 10 largest files.

```bash
# Get stats for entire project
desire-paths analyze stats --in ./

# Get stats for specific directory
desire-paths analyze stats --in ./pkg
```

**Flags:**
- `--in <path>` - Path to analyze (default: current directory)

**Example output:**

```
Language breakdown:
  Go:          12,456 lines (42 files)
  TypeScript:   5,234 lines (28 files)
  JavaScript:   1,890 lines (15 files)

Total: 19,580 lines across 85 files
Average file size: 230 lines

Top 10 largest files:
   1. internal/server/handler.go (456 lines)
   2. pkg/processor/worker.go (389 lines)
   3. pkg/api/routes.go (312 lines)
   4. src/components/Dashboard.tsx (298 lines)
   5. internal/db/queries.go (278 lines)
```

## Configuration

`desire-paths` uses a YAML configuration file for settings. The default location is `~/.config/desire-paths/config.yaml`.

### Configuration Options

```yaml
# Enable verbose output
verbose: false

# Default output format (text or json)
output_format: text
```

### Custom Config Path

Override the config file location:

```bash
desire-paths --config /path/to/config.yaml context summary ./
```

## Global Flags

Available for all commands:

- `--config <path>` - Config file path (default: `~/.config/desire-paths/config.yaml`)
- `--verbose` or `-v` - Enable verbose output
- `--help` or `-h` - Show help for any command

## Use Cases for AI Agents

### 1. Understanding a New Codebase

```bash
# Get project overview
desire-paths context summary ./

# Understand package structure
desire-paths context imports ./pkg --module github.com/myorg/myproject

# Find entry points
desire-paths analyze stats --in ./
```

### 2. Making Targeted Changes

```bash
# Start a session to track work
desire-paths store session start refactor-auth

# Find function to modify
desire-paths context signatures ./pkg/auth --all

# Understand function's dependencies
desire-paths nav calls AuthService.Login --in pkg/auth/service.go

# Find all usages before changing
desire-paths nav callers AuthService.Login --in ./

# Track files being modified
desire-paths store session track pkg/auth/service.go modified
desire-paths store session track pkg/auth/service_test.go modified

# Export session for review
desire-paths store session export > session.json
```

### 3. Code Review and Quality Checks

```bash
# Find potentially unused code
desire-paths analyze dead --in ./internal

# Check for circular dependencies
desire-paths analyze circular --in ./

# Identify complex files needing refactoring
desire-paths analyze complexity ./ --threshold 250

# Find technical debt markers
desire-paths analyze patterns todo --in ./
desire-paths analyze patterns fixme --in ./
```

### 4. Dependency Analysis

```bash
# Understand a file's dependencies
desire-paths nav deps internal/server/handler.go

# Find what depends on a module
desire-paths nav rdeps pkg/auth/auth.go --in ./

# Generate dependency graph
desire-paths nav graph --root ./pkg --format dot > deps.dot
dot -Tpng deps.dot -o deps.png
```

### 5. Maintaining Context Across Sessions

```bash
# Store current work context
desire-paths store set context.branch "feature/new-api"
desire-paths store set context.task "implementing POST /api/users"
desire-paths store set context.files_modified "3"

# Store temporary notes with TTL
desire-paths store set notes.api_endpoint "http://localhost:8080" --ttl 2h

# Retrieve context in next session
desire-paths store get context.*

# List all stored context
desire-paths store list context
```

### 6. Extracting Type Information for Code Generation

```bash
# Get types from a module
desire-paths context types ./internal/models/ --all

# Get function signatures for implementation
desire-paths context signatures ./pkg/api/handlers.go

# Get imports needed
desire-paths context imports ./pkg/api/
```

### 7. Fitting Large Files into Context Windows

```bash
# Check if a directory fits in context
desire-paths chunk estimate ./src --context-size 128000

# Chunk large files for processing
desire-paths chunk file large_handler.go --max-tokens 4000

# Process an entire directory with chunking
desire-paths chunk dir ./pkg --ext ".go" --json > chunks.json

# Estimate usage before processing
desire-paths chunk estimate ./internal
```

## Output Formats

While most commands output human-readable text by default, you can configure the output format in your config file or process the output programmatically.

For structured data output, consider combining with standard tools:

```bash
# Process function signatures
desire-paths context signatures ./pkg | grep "^func"

# Extract import paths
desire-paths context imports ./pkg | grep "^  "

# Count TODOs by file
desire-paths analyze patterns todo --in ./ | cut -d: -f1 | sort | uniq -c
```

## Performance Considerations

- **Large codebases**: The `context summary` and `analyze stats` commands may take time on very large projects. Use `--depth` to limit recursion.
- **Dependency graphs**: For large projects, use `--root` to focus on specific subdirectories.
- **Pattern matching**: The `analyze patterns` command uses regex and may be slow on large codebases.
- **Store cleanup**: Expired entries are automatically cleaned when querying. Use short TTLs for temporary data.

## Examples and Patterns

### Session-based Workflow

```bash
# Start working on a feature
SESSION_ID=$(uuidgen)
desire-paths store session start $SESSION_ID
desire-paths store set session.$SESSION_ID.task "Add user authentication"

# As you work, track files
desire-paths store session track pkg/auth/handler.go read
desire-paths store session track pkg/auth/handler.go modified
desire-paths store session track pkg/auth/handler_test.go modified

# Review your work
desire-paths store session files $SESSION_ID

# Export for documentation
desire-paths store session export $SESSION_ID > work-log.json

# End session
desire-paths store session end $SESSION_ID
```

### Pre-modification Analysis

```bash
# Before modifying a function
FUNC="ProcessPayment"
FILE="pkg/payment/processor.go"

# Understand what it does
desire-paths context signatures $FILE | grep $FUNC

# See what it calls
desire-paths nav calls $FUNC --in $FILE

# Find all callers
desire-paths nav callers $FUNC --in ./

# Check file complexity
desire-paths analyze complexity $FILE
```

### Codebase Health Dashboard

```bash
# Generate a quick health report
echo "=== Codebase Health Report ==="
echo ""
echo "Statistics:"
desire-paths analyze stats --in ./
echo ""
echo "Dead Code:"
desire-paths analyze dead --in ./
echo ""
echo "Circular Dependencies:"
desire-paths analyze circular --in ./
echo ""
echo "TODOs:"
desire-paths analyze patterns todo --in ./ | wc -l
echo ""
echo "FIXMEs:"
desire-paths analyze patterns fixme --in ./ | wc -l
```

## Development

### Project Structure

```
desire-paths/
├── cmd/
│   └── desire-paths/       # CLI commands
│       ├── main.go         # Entry point
│       ├── root.go         # Root command setup
│       ├── context.go      # Context commands
│       ├── store.go        # Store commands
│       ├── nav.go          # Navigation commands
│       ├── analyze.go      # Analysis commands
│       ├── chunk.go        # Chunking commands
│       ├── diff.go         # Diff commands
│       ├── structure.go    # Structure commands
│       ├── search.go       # Search commands
│       └── util.go         # Utility functions
├── internal/
│   ├── config/             # Configuration management
│   ├── store/              # Persistent storage (SQLite)
│   ├── parser/             # Code parsing utilities
│   ├── output/             # Output formatting
│   ├── version/            # Version information
│   └── tools/              # Core functionality
│       ├── context/        # Context extraction
│       ├── nav/            # Navigation tools
│       ├── analyze/        # Analysis tools
│       ├── chunk/          # Token-aware file chunking
│       ├── diff/           # Intelligent diff generation
│       ├── structure/      # Project structure visualization
│       └── search/         # Semantic code search
├── go.mod
└── README.md
```

### Building

```bash
# Build for current platform
go build -o desire-paths ./cmd/desire-paths

# Build for all platforms
GOOS=linux GOARCH=amd64 go build -o desire-paths-linux-amd64 ./cmd/desire-paths
GOOS=darwin GOARCH=amd64 go build -o desire-paths-darwin-amd64 ./cmd/desire-paths
GOOS=windows GOARCH=amd64 go build -o desire-paths-windows-amd64.exe ./cmd/desire-paths
```

## Version

Check version information:

```bash
desire-paths version
```

## License

[License information to be added]

## Contributing

[Contributing guidelines to be added]

## Support

For issues, questions, or contributions, please visit the [GitHub repository](https://github.com/w1n5t0n/desire-paths).
