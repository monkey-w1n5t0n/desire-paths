package context

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetFileType(t *testing.T) {
	tests := []struct {
		path     string
		expected FileType
	}{
		{"main.go", FileTypeGo},
		{"script.ts", FileTypeTypeScript},
		{"component.tsx", FileTypeTSX},
		{"app.js", FileTypeJavaScript},
		{"App.jsx", FileTypeJSX},
		{"readme.md", FileTypeUnknown},
		{"", FileTypeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := GetFileType(tt.path)
			if result != tt.expected {
				t.Errorf("GetFileType(%s) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

func TestIsSupportedFile(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"main.go", true},
		{"script.ts", true},
		{"app.js", true},
		{"readme.md", false},
		{"config.json", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := IsSupportedFile(tt.path)
			if result != tt.expected {
				t.Errorf("IsSupportedFile(%s) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

func createTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	return path
}

func TestExtractGoSignatures(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name       string
		content    string
		includeAll bool
		expected   int
		checkName  string
	}{
		{
			name: "exported functions only",
			content: `package main

func Add(a, b int) int {
	return a + b
}

func helper() {
	// unexported
}`,
			includeAll: false,
			expected:   1,
			checkName:  "Add",
		},
		{
			name: "all functions",
			content: `package main

func Add(a, b int) int {
	return a + b
}

func helper() {
	// unexported
}`,
			includeAll: true,
			expected:   2,
		},
		{
			name: "methods with receivers",
			content: `package main

func (s *Service) Process(data string) error {
	return nil
}

func (s *Service) handle() {
	// unexported
}`,
			includeAll: false,
			expected:   1,
			checkName:  "Process",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestFile(t, tmpDir, "test.go", tt.content)

			sigs, err := ExtractSignatures(path, tt.includeAll)
			if err != nil {
				t.Fatalf("ExtractSignatures failed: %v", err)
			}

			if len(sigs) != tt.expected {
				t.Errorf("Expected %d signatures, got %d", tt.expected, len(sigs))
			}

			if tt.checkName != "" && len(sigs) > 0 {
				if sigs[0].Name != tt.checkName {
					t.Errorf("Expected first signature name %s, got %s", tt.checkName, sigs[0].Name)
				}
			}
		})
	}
}

func TestExtractTSSignatures(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name       string
		content    string
		includeAll bool
		expected   int
	}{
		{
			name: "exported functions",
			content: `export function add(a: number, b: number): number {
	return a + b;
}

function helper() {
	// not exported
}`,
			includeAll: false,
			expected:   1,
		},
		{
			name: "all functions",
			content: `export function add(a: number, b: number): number {
	return a + b;
}

function helper() {
	// not exported
}`,
			includeAll: true,
			expected:   2,
		},
		{
			name: "arrow functions",
			content: `export const multiply = (a: number, b: number): number => {
	return a * b;
};`,
			includeAll: true,
			expected:   1,
		},
		{
			name: "class methods",
			content: `export class Calculator {
	add(a: number, b: number): number {
		return a + b;
	}

	subtract(a: number, b: number): number {
		return a - b;
	}
}`,
			includeAll: true,
			expected:   1, // Only finds exported class, not individual methods in this implementation
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestFile(t, tmpDir, "test.ts", tt.content)

			sigs, err := ExtractSignatures(path, tt.includeAll)
			if err != nil {
				t.Fatalf("ExtractSignatures failed: %v", err)
			}

			if len(sigs) != tt.expected {
				t.Errorf("Expected %d signatures, got %d", tt.expected, len(sigs))
			}
		})
	}
}

func TestSignatureString(t *testing.T) {
	tests := []struct {
		name     string
		sig      Signature
		expected string
	}{
		{
			name: "simple function",
			sig: Signature{
				Name:       "add",
				Params:     "a, b int",
				ReturnType: "int",
			},
			expected: "func add(a, b int) int",
		},
		{
			name: "method with receiver",
			sig: Signature{
				Name:       "Process",
				Receiver:   "(s *Service)",
				Params:     "data string",
				ReturnType: "error",
			},
			expected: "func (s *Service) Process(data string) error",
		},
		{
			name: "function with no return",
			sig: Signature{
				Name:   "print",
				Params: "msg string",
			},
			expected: "func print(msg string)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.sig.String()
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestExtractGoTypes(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name       string
		content    string
		includeAll bool
		expected   int
		checkType  string
	}{
		{
			name: "exported struct",
			content: `package main

type User struct {
	Name string
	Age  int
}`,
			includeAll: false,
			expected:   1,
			checkType:  "struct",
		},
		{
			name: "interface",
			content: `package main

type Reader interface {
	Read(p []byte) (n int, err error)
}`,
			includeAll: false,
			expected:   1,
			checkType:  "interface",
		},
		{
			name: "unexported types",
			content: `package main

type user struct {
	name string
}

type User struct {
	Name string
}`,
			includeAll: false,
			expected:   1,
		},
		{
			name: "all types including unexported",
			content: `package main

type user struct {
	name string
}

type User struct {
	Name string
}`,
			includeAll: true,
			expected:   2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestFile(t, tmpDir, "test.go", tt.content)

			types, err := ExtractTypes(path, tt.includeAll)
			if err != nil {
				t.Fatalf("ExtractTypes failed: %v", err)
			}

			if len(types) != tt.expected {
				t.Errorf("Expected %d types, got %d", tt.expected, len(types))
			}

			if tt.checkType != "" && len(types) > 0 {
				if types[0].Kind != tt.checkType {
					t.Errorf("Expected type kind %s, got %s", tt.checkType, types[0].Kind)
				}
			}
		})
	}
}

func TestExtractTSTypes(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		expected int
		kindCheck string
	}{
		{
			name: "interface",
			content: `export interface User {
	name: string;
	age: number;
}`,
			expected:  1,
			kindCheck: "interface",
		},
		{
			name: "type alias",
			content: `export type Status = 'active' | 'inactive';`,
			expected:  1,
			kindCheck: "type",
		},
		{
			name: "class",
			content: `export class Service {
	private data: string;
}`,
			expected:  1,
			kindCheck: "class",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestFile(t, tmpDir, "test.ts", tt.content)

			types, err := ExtractTypes(path, true)
			if err != nil {
				t.Fatalf("ExtractTypes failed: %v", err)
			}

			if len(types) != tt.expected {
				t.Errorf("Expected %d types, got %d", tt.expected, len(types))
			}

			if tt.kindCheck != "" && len(types) > 0 {
				if types[0].Kind != tt.kindCheck {
					t.Errorf("Expected kind %s, got %s", tt.kindCheck, types[0].Kind)
				}
			}
		})
	}
}

func TestExtractGoImports(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name: "single import",
			content: `package main

import "fmt"`,
			expected: 1,
		},
		{
			name: "grouped imports",
			content: `package main

import (
	"fmt"
	"os"
	"strings"
)`,
			expected: 3,
		},
		{
			name: "import with alias",
			content: `package main

import f "fmt"`,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestFile(t, tmpDir, "test.go", tt.content)

			imports, err := ExtractImports(path, "")
			if err != nil {
				t.Fatalf("ExtractImports failed: %v", err)
			}

			if len(imports) != tt.expected {
				t.Errorf("Expected %d imports, got %d", tt.expected, len(imports))
			}
		})
	}
}

func TestExtractTSImports(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name:     "default import",
			content:  `import React from 'react';`,
			expected: 1,
		},
		{
			name:     "named imports",
			content:  `import { useState, useEffect } from 'react';`,
			expected: 1,
		},
		{
			name:     "namespace import",
			content:  `import * as fs from 'fs';`,
			expected: 1,
		},
		{
			name:     "require",
			content:  `const fs = require('fs');`,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestFile(t, tmpDir, "test.ts", tt.content)

			imports, err := ExtractImports(path, "")
			if err != nil {
				t.Fatalf("ExtractImports failed: %v", err)
			}

			if len(imports) != tt.expected {
				t.Errorf("Expected %d imports, got %d", tt.expected, len(imports))
			}
		})
	}
}

func TestGetFileSummary(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("Go file summary", func(t *testing.T) {
		content := `package main

import "fmt"

func main() {
	fmt.Println("Hello")
}`

		path := createTestFile(t, tmpDir, "main.go", content)

		summary, err := GetFileSummary(path)
		if err != nil {
			t.Fatalf("GetFileSummary failed: %v", err)
		}

		if summary.FileType != FileTypeGo {
			t.Errorf("Expected FileType Go, got %v", summary.FileType)
		}

		if summary.Package != "main" {
			t.Errorf("Expected package 'main', got %s", summary.Package)
		}

		if !summary.MainFunction {
			t.Error("Expected MainFunction to be true")
		}

		if summary.LineCount == 0 {
			t.Error("Expected LineCount > 0")
		}
	})

	t.Run("TypeScript file summary", func(t *testing.T) {
		content := `export const API_URL = 'http://api.example.com';
export function fetchData() {
	return fetch(API_URL);
}`

		path := createTestFile(t, tmpDir, "api.ts", content)

		summary, err := GetFileSummary(path)
		if err != nil {
			t.Fatalf("GetFileSummary failed: %v", err)
		}

		if summary.FileType != FileTypeTypeScript {
			t.Errorf("Expected FileType TypeScript, got %v", summary.FileType)
		}

		if summary.ExportCount == 0 {
			t.Error("Expected ExportCount > 0")
		}
	})
}

func TestGetDirSummary(t *testing.T) {
	tmpDir := t.TempDir()

	// Create test files
	createTestFile(t, tmpDir, "main.go", "package main\nfunc main() {}")
	createTestFile(t, tmpDir, "helper.go", "package main\nfunc helper() {}")
	createTestFile(t, tmpDir, "script.ts", "export const x = 1;")

	summary, err := GetDirSummary(tmpDir, 1)
	if err != nil {
		t.Fatalf("GetDirSummary failed: %v", err)
	}

	if summary.TotalFiles == 0 {
		t.Error("Expected TotalFiles > 0")
	}

	if summary.FilesByType[FileTypeGo] != 2 {
		t.Errorf("Expected 2 Go files, got %d", summary.FilesByType[FileTypeGo])
	}

	if summary.FilesByType[FileTypeTypeScript] != 1 {
		t.Errorf("Expected 1 TypeScript file, got %d", summary.FilesByType[FileTypeTypeScript])
	}

	// Check for main.go in entry points
	foundMain := false
	for _, ep := range summary.EntryPoints {
		if ep == "main.go" {
			foundMain = true
			break
		}
	}
	if !foundMain {
		t.Error("Expected main.go in entry points")
	}
}

func TestGroupImportsByType(t *testing.T) {
	imports := []ImportInfo{
		{Path: "fmt", Internal: false},
		{Path: "github.com/user/repo/pkg", Internal: true},
		{Path: "os", Internal: false},
		{Path: "./local", Internal: true},
	}

	internal, external := GroupImportsByType(imports)

	if len(internal) != 2 {
		t.Errorf("Expected 2 internal imports, got %d", len(internal))
	}

	if len(external) != 2 {
		t.Errorf("Expected 2 external imports, got %d", len(external))
	}
}

func TestWalkSourceFiles(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, tmpDir, "main.go", "package main")
	createTestFile(t, tmpDir, "script.ts", "const x = 1;")
	createTestFile(t, tmpDir, "readme.md", "# README")

	count := 0
	err := WalkSourceFiles(tmpDir, func(path string) error {
		count++
		return nil
	})

	if err != nil {
		t.Fatalf("WalkSourceFiles failed: %v", err)
	}

	// Should only process .go and .ts files, not .md
	if count != 2 {
		t.Errorf("Expected to process 2 files, got %d", count)
	}
}

func TestEdgeCases(t *testing.T) {
	t.Run("unsupported file type", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := createTestFile(t, tmpDir, "test.txt", "plain text")

		_, err := ExtractSignatures(path, true)
		if err == nil {
			t.Error("Expected error for unsupported file type")
		}
	})

	t.Run("non-existent file", func(t *testing.T) {
		_, err := ExtractSignatures("/nonexistent/file.go", true)
		if err == nil {
			t.Error("Expected error for non-existent file")
		}
	})

	t.Run("empty file", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := createTestFile(t, tmpDir, "empty.go", "")

		sigs, err := ExtractSignatures(path, true)
		if err != nil {
			t.Fatalf("ExtractSignatures failed on empty file: %v", err)
		}

		if len(sigs) != 0 {
			t.Error("Expected no signatures in empty file")
		}
	})

	t.Run("malformed Go code", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := createTestFile(t, tmpDir, "malformed.go", "func incomplete(")

		// Should not panic
		sigs, err := ExtractSignatures(path, true)
		if err != nil {
			t.Fatalf("ExtractSignatures should handle malformed code: %v", err)
		}

		// May or may not find signatures
		_ = sigs
	})
}

func TestIsExported(t *testing.T) {
	tests := []struct {
		name     string
		expected bool
	}{
		{"Add", true},
		{"Process", true},
		{"helper", false},
		{"internal", false},
		{"", false},
		{"_private", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isExported(tt.name)
			if result != tt.expected {
				t.Errorf("isExported(%s) = %v, want %v", tt.name, result, tt.expected)
			}
		})
	}
}
