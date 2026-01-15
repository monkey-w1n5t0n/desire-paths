package diff

import (
	"strings"
	"testing"
)

func TestParseDiff_Empty(t *testing.T) {
	result, err := parseDiff("", DefaultDiffOptions())
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result.Files) != 0 {
		t.Errorf("Expected 0 files, got %d", len(result.Files))
	}

	if result.Summary != "No changes detected" {
		t.Errorf("Expected 'No changes detected', got '%s'", result.Summary)
	}
}

func TestParseDiff_SimpleAddition(t *testing.T) {
	diffOutput := `diff --git a/test.go b/test.go
index abc123..def456 100644
--- a/test.go
+++ b/test.go
@@ -10,6 +10,8 @@ func main() {
 	fmt.Println("Hello")
+	fmt.Println("World")
+	fmt.Println("!")
 }
`
	result, err := parseDiff(diffOutput, DefaultDiffOptions())
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result.Files) != 1 {
		t.Fatalf("Expected 1 file, got %d", len(result.Files))
	}

	if result.Files[0].Path != "test.go" {
		t.Errorf("Expected path 'test.go', got '%s'", result.Files[0].Path)
	}

	if result.Files[0].LinesAdded != 2 {
		t.Errorf("Expected 2 lines added, got %d", result.Files[0].LinesAdded)
	}
}

func TestParseDiff_SimpleDeletion(t *testing.T) {
	diffOutput := `diff --git a/test.go b/test.go
index abc123..def456 100644
--- a/test.go
+++ b/test.go
@@ -10,8 +10,6 @@ func main() {
 	fmt.Println("Hello")
-	fmt.Println("World")
-	fmt.Println("!")
 }
`
	result, err := parseDiff(diffOutput, DefaultDiffOptions())
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result.Files) != 1 {
		t.Fatalf("Expected 1 file, got %d", len(result.Files))
	}

	if result.Files[0].LinesRemoved != 2 {
		t.Errorf("Expected 2 lines removed, got %d", result.Files[0].LinesRemoved)
	}
}

func TestParseDiff_Modification(t *testing.T) {
	diffOutput := `diff --git a/test.go b/test.go
index abc123..def456 100644
--- a/test.go
+++ b/test.go
@@ -10,7 +10,7 @@ func main() {
-	fmt.Println("Hello")
+	fmt.Println("Hello, World!")
 }
`
	result, err := parseDiff(diffOutput, DefaultDiffOptions())
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result.Files) != 1 {
		t.Fatalf("Expected 1 file, got %d", len(result.Files))
	}

	if result.Files[0].LinesAdded != 1 {
		t.Errorf("Expected 1 line added, got %d", result.Files[0].LinesAdded)
	}

	if result.Files[0].LinesRemoved != 1 {
		t.Errorf("Expected 1 line removed, got %d", result.Files[0].LinesRemoved)
	}
}

func TestParseDiff_NewFile(t *testing.T) {
	diffOutput := `diff --git a/new_file.go b/new_file.go
new file mode 100644
index 0000000..abc123
--- /dev/null
+++ b/new_file.go
@@ -0,0 +1,5 @@
+package main
+
+func hello() {
+	fmt.Println("New file!")
+}
`
	result, err := parseDiff(diffOutput, DefaultDiffOptions())
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result.Files) != 1 {
		t.Fatalf("Expected 1 file, got %d", len(result.Files))
	}

	if !result.Files[0].IsNew {
		t.Error("Expected file to be marked as new")
	}

	if result.Files[0].LinesAdded != 5 {
		t.Errorf("Expected 5 lines added, got %d", result.Files[0].LinesAdded)
	}
}

func TestParseDiff_DeletedFile(t *testing.T) {
	diffOutput := `diff --git a/old_file.go b/old_file.go
deleted file mode 100644
index abc123..0000000
--- a/old_file.go
+++ /dev/null
@@ -1,3 +0,0 @@
-package main
-
-func goodbye() {}
`
	result, err := parseDiff(diffOutput, DefaultDiffOptions())
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result.Files) != 1 {
		t.Fatalf("Expected 1 file, got %d", len(result.Files))
	}

	if !result.Files[0].IsDeleted {
		t.Error("Expected file to be marked as deleted")
	}

	if result.Files[0].LinesRemoved != 3 {
		t.Errorf("Expected 3 lines removed, got %d", result.Files[0].LinesRemoved)
	}
}

func TestParseDiff_MultipleFiles(t *testing.T) {
	diffOutput := `diff --git a/file1.go b/file1.go
index abc..def 100644
--- a/file1.go
+++ b/file1.go
@@ -1,3 +1,4 @@
 package main
+// Comment
 func one() {}
diff --git a/file2.go b/file2.go
index ghi..jkl 100644
--- a/file2.go
+++ b/file2.go
@@ -1,3 +1,4 @@
 package main
+// Another comment
 func two() {}
`
	result, err := parseDiff(diffOutput, DefaultDiffOptions())
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result.Files) != 2 {
		t.Fatalf("Expected 2 files, got %d", len(result.Files))
	}

	if result.TotalAdded != 2 {
		t.Errorf("Expected 2 total added, got %d", result.TotalAdded)
	}
}

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"main.go", "go"},
		{"app.ts", "typescript"},
		{"app.tsx", "typescript"},
		{"script.js", "javascript"},
		{"script.jsx", "javascript"},
		{"main.py", "python"},
		{"types.pyi", "python"},
		{"main.rs", "rust"},
		{"App.java", "java"},
		{"main.c", "c"},
		{"main.cpp", "cpp"},
		{"script.rb", "ruby"},
		{"index.php", "php"},
		{"README.md", "markdown"},
		{"config.json", "json"},
		{"config.yaml", "yaml"},
		{"config.yml", "yaml"},
		{"unknown.xyz", "text"},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := detectLanguage(tt.path)
			if result != tt.expected {
				t.Errorf("Expected %s for %s, got %s", tt.expected, tt.path, result)
			}
		})
	}
}

func TestDescribeChange(t *testing.T) {
	tests := []struct {
		change   Change
		expected string
	}{
		{
			Change{Type: ChangeTypeAdded, NewLines: []string{"line"}},
			"Added 1 line",
		},
		{
			Change{Type: ChangeTypeAdded, NewLines: []string{"line1", "line2"}},
			"Added 2 lines",
		},
		{
			Change{Type: ChangeTypeRemoved, OldLines: []string{"line"}},
			"Removed 1 line",
		},
		{
			Change{Type: ChangeTypeRemoved, OldLines: []string{"line1", "line2", "line3"}},
			"Removed 3 lines",
		},
		{
			Change{Type: ChangeTypeModified, OldLines: []string{"old"}, NewLines: []string{"new1", "new2"}},
			"Modified: -1/+2 lines",
		},
	}

	for i, tt := range tests {
		result := describeChange(tt.change)
		if result != tt.expected {
			t.Errorf("Test %d: Expected '%s', got '%s'", i, tt.expected, result)
		}
	}
}

func TestAnalyzeImpact(t *testing.T) {
	result := &DiffResult{
		Files: []FileDiff{
			{
				Path:         "main.go",
				LinesAdded:   10,
				LinesRemoved: 5,
				Changes: []Change{
					{Context: "func main()"},
				},
			},
			{
				Path:         "config.yaml",
				LinesAdded:   2,
				LinesRemoved: 0,
			},
		},
		TotalAdded:   12,
		TotalRemoved: 5,
	}

	analysis := AnalyzeImpact(result)

	if len(analysis.AffectedFiles) != 2 {
		t.Errorf("Expected 2 affected files, got %d", len(analysis.AffectedFiles))
	}

	if len(analysis.AffectedFunctions) != 1 {
		t.Errorf("Expected 1 affected function, got %d", len(analysis.AffectedFunctions))
	}

	// Should have notes about main.go and config.yaml
	if len(analysis.Notes) < 2 {
		t.Errorf("Expected at least 2 notes, got %d", len(analysis.Notes))
	}
}

func TestAnalyzeImpact_RiskLevels(t *testing.T) {
	tests := []struct {
		name     string
		result   *DiffResult
		expected string
	}{
		{
			name: "low risk",
			result: &DiffResult{
				Files:        make([]FileDiff, 3),
				TotalAdded:   50,
				TotalRemoved: 20,
			},
			expected: "low",
		},
		{
			name: "medium risk",
			result: &DiffResult{
				Files:        make([]FileDiff, 7),
				TotalAdded:   150,
				TotalRemoved: 50,
			},
			expected: "medium",
		},
		{
			name: "high risk - many files",
			result: &DiffResult{
				Files:        make([]FileDiff, 15),
				TotalAdded:   100,
				TotalRemoved: 50,
			},
			expected: "high",
		},
		{
			name: "high risk - many lines",
			result: &DiffResult{
				Files:        make([]FileDiff, 3),
				TotalAdded:   400,
				TotalRemoved: 200,
			},
			expected: "high",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysis := AnalyzeImpact(tt.result)
			if analysis.RiskLevel != tt.expected {
				t.Errorf("Expected risk level '%s', got '%s'", tt.expected, analysis.RiskLevel)
			}
		})
	}
}

func TestGenerateSummary(t *testing.T) {
	tests := []struct {
		name     string
		result   *DiffResult
		contains []string
	}{
		{
			name: "no changes",
			result: &DiffResult{
				Files: []FileDiff{},
			},
			contains: []string{"No changes detected"},
		},
		{
			name: "new file",
			result: &DiffResult{
				Files: []FileDiff{
					{IsNew: true},
				},
				TotalAdded:   10,
				TotalRemoved: 0,
			},
			contains: []string{"1 new file", "+10/-0"},
		},
		{
			name: "deleted file",
			result: &DiffResult{
				Files: []FileDiff{
					{IsDeleted: true},
				},
				TotalAdded:   0,
				TotalRemoved: 15,
			},
			contains: []string{"1 deleted file", "+0/-15"},
		},
		{
			name: "modified files",
			result: &DiffResult{
				Files: []FileDiff{
					{},
					{},
				},
				TotalAdded:   20,
				TotalRemoved: 10,
			},
			contains: []string{"2 modified file", "+20/-10"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			summary := generateSummary(tt.result)
			for _, expected := range tt.contains {
				if !strings.Contains(summary, expected) {
					t.Errorf("Expected summary to contain '%s', got '%s'", expected, summary)
				}
			}
		})
	}
}

func TestFormatDiffText(t *testing.T) {
	result := &DiffResult{
		Files: []FileDiff{
			{
				Path:         "test.go",
				Language:     "go",
				LinesAdded:   2,
				LinesRemoved: 1,
				Changes: []Change{
					{
						Type:      ChangeTypeModified,
						StartLine: 10,
						OldLines:  []string{"old line"},
						NewLines:  []string{"new line 1", "new line 2"},
						Context:   "func main()",
					},
				},
			},
		},
		TotalAdded:   2,
		TotalRemoved: 1,
		Summary:      "1 modified file(s), +2/-1 lines",
	}

	output := FormatDiffText(result)

	// Check that output contains expected sections
	expectedParts := []string{
		"DIFF SUMMARY",
		"FILE: test.go",
		"Language: go",
		"func main()",
		"- old line",
		"+ new line 1",
		"+ new line 2",
	}

	for _, part := range expectedParts {
		if !strings.Contains(output, part) {
			t.Errorf("Expected output to contain '%s'", part)
		}
	}
}

func TestDefaultDiffOptions(t *testing.T) {
	options := DefaultDiffOptions()

	if options.ContextLines != 3 {
		t.Errorf("Expected ContextLines 3, got %d", options.ContextLines)
	}

	if options.IncludeUnchanged {
		t.Error("Expected IncludeUnchanged to be false")
	}

	if !options.SemanticContext {
		t.Error("Expected SemanticContext to be true")
	}
}

func TestParseDiff_FunctionContext(t *testing.T) {
	diffOutput := `diff --git a/test.go b/test.go
index abc123..def456 100644
--- a/test.go
+++ b/test.go
@@ -10,7 +10,7 @@ func processData(data []byte) error {
-	return nil
+	return fmt.Errorf("error processing data")
 }
`
	options := DiffOptions{
		ContextLines:    3,
		SemanticContext: true,
	}

	result, err := parseDiff(diffOutput, options)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(result.Files) != 1 {
		t.Fatalf("Expected 1 file, got %d", len(result.Files))
	}

	if len(result.Files[0].Changes) != 1 {
		t.Fatalf("Expected 1 change, got %d", len(result.Files[0].Changes))
	}

	change := result.Files[0].Changes[0]
	if change.Context != "func processData(data []byte) error {" {
		t.Errorf("Expected function context, got '%s'", change.Context)
	}
}
