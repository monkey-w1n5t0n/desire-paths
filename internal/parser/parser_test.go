package parser

import (
	"reflect"
	"testing"
)

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		filename string
		expected Language
	}{
		{"main.go", LanguageGo},
		{"script.js", LanguageJavaScript},
		{"component.jsx", LanguageJavaScript},
		{"types.ts", LanguageTypeScript},
		{"App.tsx", LanguageTypeScript},
		{"readme.md", LanguageUnknown},
		{"config.json", LanguageUnknown},
		{"", LanguageUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := DetectLanguage(tt.filename)
			if result != tt.expected {
				t.Errorf("DetectLanguage(%s) = %v, want %v", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestGetParser(t *testing.T) {
	t.Run("Go parser", func(t *testing.T) {
		parser, err := GetParser(LanguageGo)
		if err != nil {
			t.Fatalf("Failed to get Go parser: %v", err)
		}
		if parser.Language() != LanguageGo {
			t.Error("Parser language mismatch")
		}
	})

	t.Run("JavaScript parser", func(t *testing.T) {
		parser, err := GetParser(LanguageJavaScript)
		if err != nil {
			t.Fatalf("Failed to get JavaScript parser: %v", err)
		}
		if parser.Language() != LanguageJavaScript {
			t.Error("Parser language mismatch")
		}
	})

	t.Run("TypeScript parser", func(t *testing.T) {
		parser, err := GetParser(LanguageTypeScript)
		if err != nil {
			t.Fatalf("Failed to get TypeScript parser: %v", err)
		}
		if parser.Language() != LanguageTypeScript {
			t.Error("Parser language mismatch")
		}
	})

	t.Run("Unknown language", func(t *testing.T) {
		_, err := GetParser(LanguageUnknown)
		if err == nil {
			t.Error("Expected error for unknown language")
		}
	})
}

func TestGoParser_ExtractFunctions(t *testing.T) {
	parser := &GoParser{}

	tests := []struct {
		name     string
		content  string
		expected []Function
	}{
		{
			name: "simple function",
			content: `package main

func add(a, b int) int {
	return a + b
}`,
			expected: []Function{
				{Name: "add", Parameters: []string{"a, b int"}, ReturnType: "int", Line: 3, IsExported: false},
			},
		},
		{
			name: "exported function",
			content: `package main

func Add(a, b int) int {
	return a + b
}`,
			expected: []Function{
				{Name: "Add", Parameters: []string{"a, b int"}, ReturnType: "int", Line: 3, IsExported: true},
			},
		},
		{
			name: "method with receiver",
			content: `package main

func (s *Service) Process(data string) error {
	return nil
}`,
			expected: []Function{
				{Name: "Process", Receiver: "s *Service", Parameters: []string{"data string"}, ReturnType: "error", Line: 3, IsExported: true},
			},
		},
		{
			name: "function with no parameters",
			content: `package main

func Hello() {
	println("hello")
}`,
			expected: []Function{
				{Name: "Hello", Parameters: []string{}, Line: 3, IsExported: true},
			},
		},
		{
			name: "multiple return values",
			content: `package main

func Divide(a, b int) (int, error) {
	return a / b, nil
}`,
			expected: []Function{
				{Name: "Divide", Parameters: []string{"a, b int"}, ReturnType: "(int, error)", Line: 3, IsExported: true},
			},
		},
		{
			name: "function with doc comment",
			content: `package main

// Add adds two numbers
func Add(a, b int) int {
	return a + b
}`,
			expected: []Function{
				{Name: "Add", Parameters: []string{"a, b int"}, ReturnType: "int", Line: 4, IsExported: true, DocComment: "// Add adds two numbers"},
			},
		},
		{
			name:     "empty file",
			content:  `package main`,
			expected: []Function{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractFunctions(tt.content)
			if err != nil {
				t.Fatalf("ExtractFunctions failed: %v", err)
			}

			if len(result) != len(tt.expected) {
				t.Fatalf("Expected %d functions, got %d", len(tt.expected), len(result))
			}

			for i := range result {
				if result[i].Name != tt.expected[i].Name {
					t.Errorf("Function %d: expected name %s, got %s", i, tt.expected[i].Name, result[i].Name)
				}
				if result[i].IsExported != tt.expected[i].IsExported {
					t.Errorf("Function %s: expected IsExported %v, got %v", result[i].Name, tt.expected[i].IsExported, result[i].IsExported)
				}
				if result[i].Line != tt.expected[i].Line {
					t.Errorf("Function %s: expected line %d, got %d", result[i].Name, tt.expected[i].Line, result[i].Line)
				}
			}
		})
	}
}

func TestGoParser_ExtractClasses(t *testing.T) {
	parser := &GoParser{}

	tests := []struct {
		name     string
		content  string
		expected []Class
	}{
		{
			name: "struct definition",
			content: `package main

type User struct {
	Name string
	Age  int
}`,
			expected: []Class{
				{Name: "User", Type: "struct", Line: 3, IsExported: true},
			},
		},
		{
			name: "interface definition",
			content: `package main

type Reader interface {
	Read(p []byte) (n int, err error)
}`,
			expected: []Class{
				{Name: "Reader", Type: "interface", Line: 3, IsExported: true},
			},
		},
		{
			name: "unexported struct",
			content: `package main

type user struct {
	name string
}`,
			expected: []Class{
				{Name: "user", Type: "struct", Line: 3, IsExported: false},
			},
		},
		{
			name: "struct with doc comment",
			content: `package main

// User represents a user
type User struct {
	Name string
}`,
			expected: []Class{
				{Name: "User", Type: "struct", Line: 4, IsExported: true, DocComment: "// User represents a user"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractClasses(tt.content)
			if err != nil {
				t.Fatalf("ExtractClasses failed: %v", err)
			}

			if len(result) != len(tt.expected) {
				t.Fatalf("Expected %d classes, got %d", len(tt.expected), len(result))
			}

			for i := range result {
				if result[i].Name != tt.expected[i].Name {
					t.Errorf("Class %d: expected name %s, got %s", i, tt.expected[i].Name, result[i].Name)
				}
				if result[i].Type != tt.expected[i].Type {
					t.Errorf("Class %s: expected type %s, got %s", result[i].Name, tt.expected[i].Type, result[i].Type)
				}
			}
		})
	}
}

func TestGoParser_ExtractImports(t *testing.T) {
	parser := &GoParser{}

	tests := []struct {
		name     string
		content  string
		expected []Import
	}{
		{
			name: "single import",
			content: `package main

import "fmt"`,
			expected: []Import{
				{Path: "fmt", Line: 3},
			},
		},
		{
			name: "import with alias",
			content: `package main

import f "fmt"`,
			expected: []Import{
				{Path: "fmt", Alias: "f", Line: 3},
			},
		},
		{
			name: "grouped imports",
			content: `package main

import (
	"fmt"
	"os"
	json "encoding/json"
)`,
			expected: []Import{
				{Path: "fmt", Line: 4},
				{Path: "os", Line: 5},
				{Path: "encoding/json", Alias: "json", Line: 6},
			},
		},
		{
			name:     "no imports",
			content:  `package main`,
			expected: []Import{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractImports(tt.content)
			if err != nil {
				t.Fatalf("ExtractImports failed: %v", err)
			}

			if len(result) != len(tt.expected) {
				t.Fatalf("Expected %d imports, got %d", len(tt.expected), len(result))
			}

			for i := range result {
				if result[i].Path != tt.expected[i].Path {
					t.Errorf("Import %d: expected path %s, got %s", i, tt.expected[i].Path, result[i].Path)
				}
				if result[i].Alias != tt.expected[i].Alias {
					t.Errorf("Import %d: expected alias %s, got %s", i, tt.expected[i].Alias, result[i].Alias)
				}
			}
		})
	}
}

func TestGoParser_ExtractExports(t *testing.T) {
	parser := &GoParser{}

	content := `package main

func Add(a, b int) int {
	return a + b
}

func helper() {
}

type User struct {
	Name string
}

type internal struct {
}`

	result, err := parser.ExtractExports(content)
	if err != nil {
		t.Fatalf("ExtractExports failed: %v", err)
	}

	expectedCount := 2 // Add and User
	if len(result) != expectedCount {
		t.Errorf("Expected %d exports, got %d", expectedCount, len(result))
	}

	exportMap := make(map[string]string)
	for _, exp := range result {
		exportMap[exp.Name] = exp.Type
	}

	if exportMap["Add"] != "function" {
		t.Error("Expected Add to be exported as function")
	}

	if exportMap["User"] != "struct" {
		t.Error("Expected User to be exported as struct")
	}

	if _, exists := exportMap["helper"]; exists {
		t.Error("helper should not be exported")
	}

	if _, exists := exportMap["internal"]; exists {
		t.Error("internal should not be exported")
	}
}

func TestJSParser_ExtractFunctions(t *testing.T) {
	parser := &JSParser{lang: LanguageJavaScript}

	tests := []struct {
		name     string
		content  string
		expected []Function
	}{
		{
			name: "function declaration",
			content: `function add(a, b) {
	return a + b;
}`,
			expected: []Function{
				{Name: "add", Parameters: []string{"a, b"}, Line: 1, IsExported: false},
			},
		},
		{
			name: "exported function",
			content: `export function add(a, b) {
	return a + b;
}`,
			expected: []Function{
				{Name: "add", Parameters: []string{"a, b"}, Line: 1, IsExported: true},
			},
		},
		{
			name: "arrow function",
			content: `const add = (a, b) => {
	return a + b;
}`,
			expected: []Function{
				{Name: "add", Parameters: []string{"a, b"}, Line: 1, IsExported: false},
			},
		},
		{
			name: "async function",
			content: `async function fetchData() {
	return await fetch('/api');
}`,
			expected: []Function{
				{Name: "fetchData", Parameters: []string{}, Line: 1, IsExported: false},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractFunctions(tt.content)
			if err != nil {
				t.Fatalf("ExtractFunctions failed: %v", err)
			}

			if len(result) != len(tt.expected) {
				t.Fatalf("Expected %d functions, got %d", len(tt.expected), len(result))
			}

			for i := range result {
				if result[i].Name != tt.expected[i].Name {
					t.Errorf("Function %d: expected name %s, got %s", i, tt.expected[i].Name, result[i].Name)
				}
			}
		})
	}
}

func TestJSParser_ExtractClasses(t *testing.T) {
	parser := &JSParser{lang: LanguageJavaScript}

	tests := []struct {
		name     string
		content  string
		expected []Class
	}{
		{
			name: "class declaration",
			content: `class User {
	constructor(name) {
		this.name = name;
	}
}`,
			expected: []Class{
				{Name: "User", Type: "class", Line: 1, IsExported: false},
			},
		},
		{
			name: "exported class",
			content: `export class User {
	constructor(name) {
		this.name = name;
	}
}`,
			expected: []Class{
				{Name: "User", Type: "class", Line: 1, IsExported: true},
			},
		},
		{
			name: "export default class",
			content: `export default class User {
}`,
			expected: []Class{
				{Name: "User", Type: "class", Line: 1, IsExported: true},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractClasses(tt.content)
			if err != nil {
				t.Fatalf("ExtractClasses failed: %v", err)
			}

			if len(result) != len(tt.expected) {
				t.Fatalf("Expected %d classes, got %d", len(tt.expected), len(result))
			}

			for i := range result {
				if result[i].Name != tt.expected[i].Name {
					t.Errorf("Class %d: expected name %s, got %s", i, tt.expected[i].Name, result[i].Name)
				}
				if result[i].IsExported != tt.expected[i].IsExported {
					t.Errorf("Class %s: expected IsExported %v, got %v", result[i].Name, tt.expected[i].IsExported, result[i].IsExported)
				}
			}
		})
	}
}

func TestJSParser_ExtractImports(t *testing.T) {
	parser := &JSParser{lang: LanguageJavaScript}

	tests := []struct {
		name     string
		content  string
		expected []Import
	}{
		{
			name:     "default import",
			content:  `import React from 'react';`,
			expected: []Import{{Path: "react", Alias: "React", Line: 1}},
		},
		{
			name:     "named imports",
			content:  `import { useState, useEffect } from 'react';`,
			expected: []Import{{Path: "react", Line: 1}},
		},
		{
			name:     "require",
			content:  `const fs = require('fs');`,
			expected: []Import{{Path: "fs", Line: 1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractImports(tt.content)
			if err != nil {
				t.Fatalf("ExtractImports failed: %v", err)
			}

			if len(result) != len(tt.expected) {
				t.Fatalf("Expected %d imports, got %d", len(tt.expected), len(result))
			}

			for i := range result {
				if result[i].Path != tt.expected[i].Path {
					t.Errorf("Import %d: expected path %s, got %s", i, tt.expected[i].Path, result[i].Path)
				}
			}
		})
	}
}

func TestJSParser_ExtractExports(t *testing.T) {
	parser := &JSParser{lang: LanguageJavaScript}

	tests := []struct {
		name     string
		content  string
		expected []Export
	}{
		{
			name:     "export default",
			content:  `export default function App() {}`,
			expected: []Export{{Name: "App", Type: "default", Line: 1}},
		},
		{
			name:     "export function",
			content:  `export function add(a, b) { return a + b; }`,
			expected: []Export{{Name: "add", Type: "function", Line: 1}},
		},
		{
			name:     "export const",
			content:  `export const API_URL = 'https://api.example.com';`,
			expected: []Export{{Name: "API_URL", Type: "variable", Line: 1}},
		},
		{
			name:     "export class",
			content:  `export class User {}`,
			expected: []Export{{Name: "User", Type: "class", Line: 1}},
		},
		{
			name:     "export list",
			content:  `export { foo, bar };`,
			expected: []Export{{Name: "foo", Type: "variable", Line: 1}, {Name: "bar", Type: "variable", Line: 1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractExports(tt.content)
			if err != nil {
				t.Fatalf("ExtractExports failed: %v", err)
			}

			if len(result) != len(tt.expected) {
				t.Fatalf("Expected %d exports, got %d", len(tt.expected), len(result))
			}

			for i := range result {
				if result[i].Name != tt.expected[i].Name {
					t.Errorf("Export %d: expected name %s, got %s", i, tt.expected[i].Name, result[i].Name)
				}
				if result[i].Type != tt.expected[i].Type {
					t.Errorf("Export %s: expected type %s, got %s", result[i].Name, tt.expected[i].Type, result[i].Type)
				}
			}
		})
	}
}

func TestGoParser_ParseFile(t *testing.T) {
	parser := &GoParser{}

	content := `package main

import "fmt"

type User struct {
	Name string
}

func main() {
	fmt.Println("Hello")
}`

	result, err := parser.ParseFile(content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if result.Language != LanguageGo {
		t.Errorf("Expected language Go, got %v", result.Language)
	}

	if len(result.Functions) == 0 {
		t.Error("Expected at least one function")
	}

	if len(result.Classes) == 0 {
		t.Error("Expected at least one class/type")
	}

	if len(result.Imports) == 0 {
		t.Error("Expected at least one import")
	}
}

func TestJSParser_ParseFile(t *testing.T) {
	parser := &JSParser{lang: LanguageJavaScript}

	content := `import React from 'react';

export class App extends React.Component {
	render() {
		return <div>Hello</div>;
	}
}

export function helper() {
	return true;
}`

	result, err := parser.ParseFile(content)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if result.Language != LanguageJavaScript {
		t.Errorf("Expected language JavaScript, got %v", result.Language)
	}

	if len(result.Imports) == 0 {
		t.Error("Expected at least one import")
	}

	if len(result.Exports) == 0 {
		t.Error("Expected at least one export")
	}
}

func TestEdgeCases(t *testing.T) {
	t.Run("empty content", func(t *testing.T) {
		parser := &GoParser{}
		result, err := parser.ParseFile("")
		if err != nil {
			t.Fatalf("ParseFile failed on empty content: %v", err)
		}

		if len(result.Functions) != 0 {
			t.Error("Expected no functions in empty file")
		}
	})

	t.Run("malformed code", func(t *testing.T) {
		parser := &GoParser{}
		content := `package main

func incomplete(`

		// Should not panic
		result, err := parser.ParseFile(content)
		if err != nil {
			t.Fatalf("ParseFile should handle malformed code: %v", err)
		}

		// May or may not find functions, but shouldn't crash
		_ = result
	})

	t.Run("only comments", func(t *testing.T) {
		parser := &GoParser{}
		content := `package main

// This is a comment
// Another comment`

		result, err := parser.ParseFile(content)
		if err != nil {
			t.Fatalf("ParseFile failed: %v", err)
		}

		if len(result.Functions) != 0 {
			t.Error("Expected no functions in comment-only file")
		}
	})
}

func TestFunctionParameters(t *testing.T) {
	parser := &GoParser{}

	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name:     "no parameters",
			content:  `func foo() {}`,
			expected: []string{},
		},
		{
			name:     "single parameter",
			content:  `func foo(x int) {}`,
			expected: []string{"x int"},
		},
		{
			name:     "multiple parameters",
			content:  `func foo(x int, y string, z bool) {}`,
			expected: []string{"x int", "y string", "z bool"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, _ := parser.ExtractFunctions(tt.content)
			if len(result) == 0 {
				t.Fatal("No functions extracted")
			}

			if !reflect.DeepEqual(result[0].Parameters, tt.expected) {
				t.Errorf("Expected parameters %v, got %v", tt.expected, result[0].Parameters)
			}
		})
	}
}

func TestDetectLanguage_Python(t *testing.T) {
	tests := []struct {
		filename string
		expected Language
	}{
		{"main.py", LanguagePython},
		{"types.pyi", LanguagePython},
		{"test_module.py", LanguagePython},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := DetectLanguage(tt.filename)
			if result != tt.expected {
				t.Errorf("Expected %v for %s, got %v", tt.expected, tt.filename, result)
			}
		})
	}
}

func TestPythonParser_ExtractFunctions(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name: "simple function",
			content: `def hello():
    pass`,
			expected: []string{"hello"},
		},
		{
			name: "function with params",
			content: `def greet(name: str, age: int) -> str:
    return f"Hello {name}"`,
			expected: []string{"greet"},
		},
		{
			name: "async function",
			content: `async def fetch_data(url: str) -> dict:
    async with aiohttp.get(url) as resp:
        return await resp.json()`,
			expected: []string{"fetch_data"},
		},
		{
			name: "private function",
			content: `def _private_helper():
    pass

def public_func():
    pass`,
			expected: []string{"_private_helper", "public_func"},
		},
	}

	parser := &PythonParser{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractFunctions(tt.content)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			funcNames := make([]string, len(result))
			for i, f := range result {
				funcNames[i] = f.Name
			}

			if !reflect.DeepEqual(funcNames, tt.expected) {
				t.Errorf("Expected functions %v, got %v", tt.expected, funcNames)
			}
		})
	}
}

func TestPythonParser_ExtractClasses(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name: "simple class",
			content: `class MyClass:
    pass`,
			expected: []string{"MyClass"},
		},
		{
			name: "class with inheritance",
			content: `class Child(Parent):
    def __init__(self):
        super().__init__()`,
			expected: []string{"Child"},
		},
		{
			name: "dataclass",
			content: `@dataclass
class Point:
    x: int
    y: int`,
			expected: []string{"Point"},
		},
	}

	parser := &PythonParser{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractClasses(tt.content)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			classNames := make([]string, len(result))
			for i, c := range result {
				classNames[i] = c.Name
			}

			if !reflect.DeepEqual(classNames, tt.expected) {
				t.Errorf("Expected classes %v, got %v", tt.expected, classNames)
			}
		})
	}
}

func TestPythonParser_ExtractImports(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name:     "simple import",
			content:  `import os`,
			expected: []string{"os"},
		},
		{
			name:     "from import",
			content:  `from typing import List, Dict`,
			expected: []string{"typing.List", "typing.Dict"},
		},
		{
			name:     "import with alias",
			content:  `import numpy as np`,
			expected: []string{"numpy"},
		},
		{
			name: "multiple imports",
			content: `import os
import sys
from pathlib import Path`,
			expected: []string{"os", "sys", "pathlib.Path"},
		},
	}

	parser := &PythonParser{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractImports(tt.content)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			importPaths := make([]string, len(result))
			for i, imp := range result {
				importPaths[i] = imp.Path
			}

			if !reflect.DeepEqual(importPaths, tt.expected) {
				t.Errorf("Expected imports %v, got %v", tt.expected, importPaths)
			}
		})
	}
}

func TestPythonParser_ExtractExports(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name: "__all__ definition",
			content: `__all__ = ['func1', 'func2', 'MyClass']

def func1():
    pass

def func2():
    pass

class MyClass:
    pass`,
			expected: []string{"func1", "func2", "MyClass", "func1", "func2", "MyClass"},
		},
		{
			name: "public definitions",
			content: `def public_func():
    pass

class PublicClass:
    pass`,
			expected: []string{"public_func", "PublicClass"},
		},
	}

	parser := &PythonParser{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parser.ExtractExports(tt.content)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			exportNames := make([]string, len(result))
			for i, exp := range result {
				exportNames[i] = exp.Name
			}

			if !reflect.DeepEqual(exportNames, tt.expected) {
				t.Errorf("Expected exports %v, got %v", tt.expected, exportNames)
			}
		})
	}
}

func TestPythonParser_ParseFile(t *testing.T) {
	parser := &PythonParser{}

	content := `import os
from typing import List

class MyClass:
    def __init__(self, value: int):
        self.value = value

    def get_value(self) -> int:
        return self.value

def main() -> None:
    obj = MyClass(42)
    print(obj.get_value())`

	result, err := parser.ParseFile(content)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if result.Language != LanguagePython {
		t.Errorf("Expected language Python, got %v", result.Language)
	}

	if len(result.Functions) < 3 {
		t.Errorf("Expected at least 3 functions, got %d", len(result.Functions))
	}

	if len(result.Classes) != 1 {
		t.Errorf("Expected 1 class, got %d", len(result.Classes))
	}

	if len(result.Imports) < 2 {
		t.Errorf("Expected at least 2 imports, got %d", len(result.Imports))
	}
}
