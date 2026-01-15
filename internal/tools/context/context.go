// Package context provides tools for extracting meaningful context from source code files.
// It supports Go and TypeScript/JavaScript files using regex-based parsing.
package context

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// FileType represents the type of source file
type FileType string

const (
	FileTypeGo         FileType = "go"
	FileTypeTypeScript FileType = "ts"
	FileTypeJavaScript FileType = "js"
	FileTypeTSX        FileType = "tsx"
	FileTypeJSX        FileType = "jsx"
	FileTypePython     FileType = "py"
	FileTypePythonStub FileType = "pyi"
	FileTypeUnknown    FileType = "unknown"
)

// Signature represents a function or method signature
type Signature struct {
	Name       string
	Receiver   string // For methods (e.g., "(a *AuthService)")
	Params     string
	ReturnType string
	Exported   bool
	Line       int
	FilePath   string
}

// String returns the formatted signature string
func (s Signature) String() string {
	var sb strings.Builder
	if s.Receiver != "" {
		sb.WriteString("func ")
		sb.WriteString(s.Receiver)
		sb.WriteString(" ")
		sb.WriteString(s.Name)
	} else {
		sb.WriteString("func ")
		sb.WriteString(s.Name)
	}
	sb.WriteString("(")
	sb.WriteString(s.Params)
	sb.WriteString(")")
	if s.ReturnType != "" {
		sb.WriteString(" ")
		sb.WriteString(s.ReturnType)
	}
	return sb.String()
}

// TypeDef represents a type definition (struct, interface, type alias)
type TypeDef struct {
	Name     string
	Kind     string // "struct", "interface", "type", "class"
	Fields   []FieldDef
	Exported bool
	Line     int
	FilePath string
}

// FieldDef represents a field in a type definition
type FieldDef struct {
	Name string
	Type string
	Tags string // For Go struct tags
}

// ImportInfo represents import information
type ImportInfo struct {
	Path     string
	Alias    string
	Internal bool // true if it's an internal/local import
	Line     int
	FilePath string
}

// FileSummary contains summary information about a file
type FileSummary struct {
	FilePath      string
	FileType      FileType
	LineCount     int
	ImportCount   int
	ExportCount   int
	FunctionCount int
	TypeCount     int
	MainFunction  bool
	Package       string // For Go files
	Exports       []string
}

// DirSummary contains summary information about a directory
type DirSummary struct {
	Path        string
	FilesByType map[FileType]int
	TotalFiles  int
	TotalLines  int
	EntryPoints []string
	KeyPackages []string
}

// GetFileType returns the FileType based on file extension
func GetFileType(path string) FileType {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go":
		return FileTypeGo
	case ".ts":
		return FileTypeTypeScript
	case ".tsx":
		return FileTypeTSX
	case ".js":
		return FileTypeJavaScript
	case ".jsx":
		return FileTypeJSX
	case ".py":
		return FileTypePython
	case ".pyi":
		return FileTypePythonStub
	default:
		return FileTypeUnknown
	}
}

// IsSupportedFile checks if the file type is supported for parsing
func IsSupportedFile(path string) bool {
	ft := GetFileType(path)
	return ft != FileTypeUnknown
}

// ExtractSignatures extracts function/method signatures from a file
func ExtractSignatures(filePath string, includeAll bool) ([]Signature, error) {
	ft := GetFileType(filePath)
	switch ft {
	case FileTypeGo:
		return extractGoSignatures(filePath, includeAll)
	case FileTypeTypeScript, FileTypeTSX, FileTypeJavaScript, FileTypeJSX:
		return extractTSSignatures(filePath, includeAll)
	case FileTypePython, FileTypePythonStub:
		return extractPythonSignatures(filePath, includeAll)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", filepath.Ext(filePath))
	}
}

// Go function regex patterns
var (
	// Matches: func FuncName(params) returnType
	goFuncPattern = regexp.MustCompile(`^\s*func\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(([^)]*)\)\s*(.*)`)
	// Matches: func (receiver) MethodName(params) returnType
	goMethodPattern = regexp.MustCompile(`^\s*func\s+(\([^)]+\))\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(([^)]*)\)\s*(.*)`)
)

func extractGoSignatures(filePath string, includeAll bool) ([]Signature, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var signatures []Signature
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check for method first (more specific pattern)
		if matches := goMethodPattern.FindStringSubmatch(line); matches != nil {
			receiver := matches[1]
			name := matches[2]
			params := strings.TrimSpace(matches[3])
			returnType := cleanReturnType(matches[4])
			exported := isExported(name)

			if includeAll || exported {
				signatures = append(signatures, Signature{
					Name:       name,
					Receiver:   receiver,
					Params:     params,
					ReturnType: returnType,
					Exported:   exported,
					Line:       lineNum,
					FilePath:   filePath,
				})
			}
			continue
		}

		// Check for function
		if matches := goFuncPattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			params := strings.TrimSpace(matches[2])
			returnType := cleanReturnType(matches[3])
			exported := isExported(name)

			if includeAll || exported {
				signatures = append(signatures, Signature{
					Name:       name,
					Params:     params,
					ReturnType: returnType,
					Exported:   exported,
					Line:       lineNum,
					FilePath:   filePath,
				})
			}
		}
	}

	return signatures, scanner.Err()
}

// TypeScript/JavaScript patterns
var (
	// function funcName(params): returnType
	tsFuncPattern = regexp.MustCompile(`^\s*(?:export\s+)?(?:async\s+)?function\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*(?:<[^>]*>)?\s*\(([^)]*)\)(?:\s*:\s*([^{]+))?`)
	// const funcName = (params): returnType =>
	tsArrowFuncPattern = regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*(?::\s*[^=]+)?\s*=\s*(?:async\s+)?\(([^)]*)\)(?:\s*:\s*([^=]+))?\s*=>`)
	// Arrow function without parens for single param
	tsArrowSinglePattern = regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][A-Za-z0-9_$]*)\s*=\s*(?:async\s+)?([A-Za-z_$][A-Za-z0-9_$]*)\s*=>`)
	// Class method: methodName(params): returnType
	tsMethodPattern = regexp.MustCompile(`^\s*(?:public|private|protected)?\s*(?:static\s+)?(?:async\s+)?([A-Za-z_$][A-Za-z0-9_$]*)\s*\(([^)]*)\)(?:\s*:\s*([^{]+))?`)
	// Export detection
	tsExportPattern = regexp.MustCompile(`^\s*export\s+`)
)

func extractTSSignatures(filePath string, includeAll bool) ([]Signature, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var signatures []Signature
	scanner := bufio.NewScanner(file)
	lineNum := 0
	inClass := false
	classExported := false

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Track if we're inside a class
		if strings.Contains(line, "class ") {
			inClass = true
			classExported = tsExportPattern.MatchString(line)
			continue
		}

		// Simple brace tracking (not perfect but works for most cases)
		if inClass && strings.TrimSpace(line) == "}" {
			inClass = false
			classExported = false
		}

		exported := tsExportPattern.MatchString(line) || (inClass && classExported)

		// Check for function declaration
		if matches := tsFuncPattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			params := strings.TrimSpace(matches[2])
			returnType := strings.TrimSpace(matches[3])

			if includeAll || exported {
				signatures = append(signatures, Signature{
					Name:       name,
					Params:     params,
					ReturnType: returnType,
					Exported:   exported,
					Line:       lineNum,
					FilePath:   filePath,
				})
			}
			continue
		}

		// Check for arrow function with params
		if matches := tsArrowFuncPattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			params := strings.TrimSpace(matches[2])
			returnType := strings.TrimSpace(matches[3])

			if includeAll || exported {
				signatures = append(signatures, Signature{
					Name:       name,
					Params:     params,
					ReturnType: returnType,
					Exported:   exported,
					Line:       lineNum,
					FilePath:   filePath,
				})
			}
			continue
		}

		// Check for single param arrow function
		if matches := tsArrowSinglePattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			param := matches[2]

			if includeAll || exported {
				signatures = append(signatures, Signature{
					Name:     name,
					Params:   param,
					Exported: exported,
					Line:     lineNum,
					FilePath: filePath,
				})
			}
			continue
		}

		// Check for class methods
		if inClass {
			if matches := tsMethodPattern.FindStringSubmatch(line); matches != nil {
				name := matches[1]
				// Skip constructor and common keywords
				if name == "constructor" || name == "if" || name == "for" || name == "while" {
					continue
				}
				params := strings.TrimSpace(matches[2])
				returnType := strings.TrimSpace(matches[3])

				if includeAll || exported {
					signatures = append(signatures, Signature{
						Name:       name,
						Params:     params,
						ReturnType: returnType,
						Exported:   exported,
						Line:       lineNum,
						FilePath:   filePath,
					})
				}
			}
		}
	}

	return signatures, scanner.Err()
}

func isExported(name string) bool {
	if len(name) == 0 {
		return false
	}
	return name[0] >= 'A' && name[0] <= 'Z'
}

func cleanReturnType(s string) string {
	s = strings.TrimSpace(s)
	// Remove trailing { if present
	if strings.HasSuffix(s, "{") {
		s = strings.TrimSuffix(s, "{")
		s = strings.TrimSpace(s)
	}
	return s
}

// ExtractTypes extracts type definitions from a file
func ExtractTypes(filePath string, includeAll bool) ([]TypeDef, error) {
	ft := GetFileType(filePath)
	switch ft {
	case FileTypeGo:
		return extractGoTypes(filePath, includeAll)
	case FileTypeTypeScript, FileTypeTSX, FileTypeJavaScript, FileTypeJSX:
		return extractTSTypes(filePath, includeAll)
	case FileTypePython, FileTypePythonStub:
		return extractPythonTypes(filePath, includeAll)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", filepath.Ext(filePath))
	}
}

// Go type patterns
var (
	// type TypeName struct {
	goStructPattern = regexp.MustCompile(`^\s*type\s+([A-Za-z_][A-Za-z0-9_]*)\s+struct\s*\{?`)
	// type TypeName interface {
	goInterfacePattern = regexp.MustCompile(`^\s*type\s+([A-Za-z_][A-Za-z0-9_]*)\s+interface\s*\{?`)
	// type TypeName = OtherType or type TypeName OtherType
	goTypeAliasPattern = regexp.MustCompile(`^\s*type\s+([A-Za-z_][A-Za-z0-9_]*)\s+(?:=\s*)?([^{\s][^\s]*)`)
	// Field pattern: FieldName FieldType `tags`
	goFieldPattern = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s+([^\s]+(?:\s*[^\s]+)*)(?:\s*` + "`" + `([^` + "`" + `]+)` + "`" + `)?`)
)

func extractGoTypes(filePath string, includeAll bool) ([]TypeDef, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var types []TypeDef
	scanner := bufio.NewScanner(file)
	lineNum := 0
	var currentType *TypeDef
	braceCount := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check for struct definition
		if matches := goStructPattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			exported := isExported(name)

			if includeAll || exported {
				currentType = &TypeDef{
					Name:     name,
					Kind:     "struct",
					Exported: exported,
					Line:     lineNum,
					FilePath: filePath,
				}
				braceCount = strings.Count(line, "{") - strings.Count(line, "}")
				if braceCount == 0 && strings.Contains(line, "{") && strings.Contains(line, "}") {
					// Single line struct
					types = append(types, *currentType)
					currentType = nil
				}
			}
			continue
		}

		// Check for interface definition
		if matches := goInterfacePattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			exported := isExported(name)

			if includeAll || exported {
				currentType = &TypeDef{
					Name:     name,
					Kind:     "interface",
					Exported: exported,
					Line:     lineNum,
					FilePath: filePath,
				}
				braceCount = strings.Count(line, "{") - strings.Count(line, "}")
				if braceCount == 0 && strings.Contains(line, "{") && strings.Contains(line, "}") {
					types = append(types, *currentType)
					currentType = nil
				}
			}
			continue
		}

		// Check for type alias (only when not inside a struct/interface)
		if currentType == nil {
			if matches := goTypeAliasPattern.FindStringSubmatch(line); matches != nil {
				name := matches[1]
				aliasType := matches[2]
				// Skip if it's actually a struct or interface
				if aliasType == "struct" || aliasType == "interface" {
					continue
				}
				exported := isExported(name)

				if includeAll || exported {
					types = append(types, TypeDef{
						Name:     name,
						Kind:     "type",
						Exported: exported,
						Line:     lineNum,
						FilePath: filePath,
						Fields:   []FieldDef{{Name: "type", Type: aliasType}},
					})
				}
				continue
			}
		}

		// Parse fields inside struct
		if currentType != nil && currentType.Kind == "struct" {
			braceCount += strings.Count(line, "{") - strings.Count(line, "}")

			if braceCount <= 0 {
				types = append(types, *currentType)
				currentType = nil
				braceCount = 0
				continue
			}

			// Try to parse as a field
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && trimmed != "{" && !strings.HasPrefix(trimmed, "//") {
				if matches := goFieldPattern.FindStringSubmatch(line); matches != nil {
					fieldName := matches[1]
					fieldType := strings.TrimSpace(matches[2])
					tags := matches[3]

					// Skip embedded types that look like type names
					if fieldType != "" {
						currentType.Fields = append(currentType.Fields, FieldDef{
							Name: fieldName,
							Type: fieldType,
							Tags: tags,
						})
					}
				}
			}
		}

		// Track braces for interfaces
		if currentType != nil && currentType.Kind == "interface" {
			braceCount += strings.Count(line, "{") - strings.Count(line, "}")
			if braceCount <= 0 {
				types = append(types, *currentType)
				currentType = nil
				braceCount = 0
			}
		}
	}

	// Handle case where file ends inside a type
	if currentType != nil {
		types = append(types, *currentType)
	}

	return types, scanner.Err()
}

// TypeScript type patterns
var (
	// interface TypeName {
	tsInterfacePattern = regexp.MustCompile(`^\s*(?:export\s+)?interface\s+([A-Za-z_$][A-Za-z0-9_$]*)(?:<[^>]*>)?\s*(?:extends\s+[^{]+)?\s*\{?`)
	// type TypeName = {
	tsTypePattern = regexp.MustCompile(`^\s*(?:export\s+)?type\s+([A-Za-z_$][A-Za-z0-9_$]*)(?:<[^>]*>)?\s*=`)
	// class ClassName {
	tsClassPattern = regexp.MustCompile(`^\s*(?:export\s+)?(?:abstract\s+)?class\s+([A-Za-z_$][A-Za-z0-9_$]*)(?:<[^>]*>)?`)
	// TypeScript field: fieldName: type
	tsFieldPattern = regexp.MustCompile(`^\s*(?:readonly\s+)?([A-Za-z_$][A-Za-z0-9_$?]*)\s*:\s*(.+?);?\s*$`)
)

func extractTSTypes(filePath string, includeAll bool) ([]TypeDef, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var types []TypeDef
	scanner := bufio.NewScanner(file)
	lineNum := 0
	var currentType *TypeDef
	braceCount := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		exported := tsExportPattern.MatchString(line)

		// Check for interface
		if matches := tsInterfacePattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]

			if includeAll || exported {
				currentType = &TypeDef{
					Name:     name,
					Kind:     "interface",
					Exported: exported,
					Line:     lineNum,
					FilePath: filePath,
				}
				braceCount = strings.Count(line, "{") - strings.Count(line, "}")
			}
			continue
		}

		// Check for type alias
		if matches := tsTypePattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]

			if includeAll || exported {
				currentType = &TypeDef{
					Name:     name,
					Kind:     "type",
					Exported: exported,
					Line:     lineNum,
					FilePath: filePath,
				}
				braceCount = strings.Count(line, "{") - strings.Count(line, "}")
				// If no brace, it's likely a simple type alias
				if !strings.Contains(line, "{") {
					types = append(types, *currentType)
					currentType = nil
				}
			}
			continue
		}

		// Check for class
		if matches := tsClassPattern.FindStringSubmatch(line); matches != nil {
			name := matches[1]

			if includeAll || exported {
				currentType = &TypeDef{
					Name:     name,
					Kind:     "class",
					Exported: exported,
					Line:     lineNum,
					FilePath: filePath,
				}
				braceCount = strings.Count(line, "{") - strings.Count(line, "}")
			}
			continue
		}

		// Parse fields inside type definition
		if currentType != nil {
			braceCount += strings.Count(line, "{") - strings.Count(line, "}")

			if braceCount <= 0 {
				types = append(types, *currentType)
				currentType = nil
				braceCount = 0
				continue
			}

			// Try to parse as a field
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && trimmed != "{" && !strings.HasPrefix(trimmed, "//") {
				if matches := tsFieldPattern.FindStringSubmatch(line); matches != nil {
					fieldName := matches[1]
					fieldType := strings.TrimSpace(matches[2])
					fieldType = strings.TrimSuffix(fieldType, ",")

					currentType.Fields = append(currentType.Fields, FieldDef{
						Name: fieldName,
						Type: fieldType,
					})
				}
			}
		}
	}

	if currentType != nil {
		types = append(types, *currentType)
	}

	return types, scanner.Err()
}

// ExtractImports extracts import statements from a file
func ExtractImports(filePath string, modulePrefix string) ([]ImportInfo, error) {
	ft := GetFileType(filePath)
	switch ft {
	case FileTypeGo:
		return extractGoImports(filePath, modulePrefix)
	case FileTypeTypeScript, FileTypeTSX, FileTypeJavaScript, FileTypeJSX:
		return extractTSImports(filePath)
	case FileTypePython, FileTypePythonStub:
		return extractPythonImports(filePath)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", filepath.Ext(filePath))
	}
}

// Go import patterns
var (
	// Single import: import "path"
	goSingleImportPattern = regexp.MustCompile(`^\s*import\s+(?:([A-Za-z_][A-Za-z0-9_]*)\s+)?"([^"]+)"`)
	// Grouped import line: "path" or alias "path"
	goGroupedImportPattern = regexp.MustCompile(`^\s*(?:([A-Za-z_][A-Za-z0-9_]*)\s+)?"([^"]+)"`)
)

func extractGoImports(filePath string, modulePrefix string) ([]ImportInfo, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var imports []ImportInfo
	scanner := bufio.NewScanner(file)
	lineNum := 0
	inImportBlock := false

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check for single import
		if matches := goSingleImportPattern.FindStringSubmatch(line); matches != nil {
			alias := matches[1]
			path := matches[2]
			internal := isInternalImport(path, modulePrefix)

			imports = append(imports, ImportInfo{
				Path:     path,
				Alias:    alias,
				Internal: internal,
				Line:     lineNum,
				FilePath: filePath,
			})
			continue
		}

		// Check for import block start
		if strings.Contains(line, "import (") {
			inImportBlock = true
			continue
		}

		// Check for import block end
		if inImportBlock && strings.TrimSpace(line) == ")" {
			inImportBlock = false
			continue
		}

		// Parse imports inside block
		if inImportBlock {
			if matches := goGroupedImportPattern.FindStringSubmatch(line); matches != nil {
				alias := matches[1]
				path := matches[2]
				internal := isInternalImport(path, modulePrefix)

				imports = append(imports, ImportInfo{
					Path:     path,
					Alias:    alias,
					Internal: internal,
					Line:     lineNum,
					FilePath: filePath,
				})
			}
		}
	}

	return imports, scanner.Err()
}

func isInternalImport(path string, modulePrefix string) bool {
	// Standard library imports don't have a dot in the first segment
	parts := strings.Split(path, "/")
	if len(parts) > 0 && !strings.Contains(parts[0], ".") {
		return false
	}

	// Check if it starts with the module prefix
	if modulePrefix != "" && strings.HasPrefix(path, modulePrefix) {
		return true
	}

	return false
}

// TypeScript/JavaScript import patterns
var (
	// import { x } from 'path'
	tsNamedImportPattern = regexp.MustCompile(`^\s*import\s+\{([^}]+)\}\s+from\s+['"]([^'"]+)['"]`)
	// import x from 'path'
	tsDefaultImportPattern = regexp.MustCompile(`^\s*import\s+([A-Za-z_$][A-Za-z0-9_$]*)\s+from\s+['"]([^'"]+)['"]`)
	// import * as x from 'path'
	tsNamespaceImportPattern = regexp.MustCompile(`^\s*import\s+\*\s+as\s+([A-Za-z_$][A-Za-z0-9_$]*)\s+from\s+['"]([^'"]+)['"]`)
	// import 'path' (side effect import)
	tsSideEffectImportPattern = regexp.MustCompile(`^\s*import\s+['"]([^'"]+)['"]`)
	// require('path')
	tsRequirePattern = regexp.MustCompile(`require\s*\(\s*['"]([^'"]+)['"]\s*\)`)
)

func extractTSImports(filePath string) ([]ImportInfo, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var imports []ImportInfo
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check named import
		if matches := tsNamedImportPattern.FindStringSubmatch(line); matches != nil {
			path := matches[2]
			internal := isTSInternalImport(path)

			imports = append(imports, ImportInfo{
				Path:     path,
				Alias:    strings.TrimSpace(matches[1]),
				Internal: internal,
				Line:     lineNum,
				FilePath: filePath,
			})
			continue
		}

		// Check namespace import
		if matches := tsNamespaceImportPattern.FindStringSubmatch(line); matches != nil {
			path := matches[2]
			internal := isTSInternalImport(path)

			imports = append(imports, ImportInfo{
				Path:     path,
				Alias:    "* as " + matches[1],
				Internal: internal,
				Line:     lineNum,
				FilePath: filePath,
			})
			continue
		}

		// Check default import
		if matches := tsDefaultImportPattern.FindStringSubmatch(line); matches != nil {
			path := matches[2]
			internal := isTSInternalImport(path)

			imports = append(imports, ImportInfo{
				Path:     path,
				Alias:    matches[1],
				Internal: internal,
				Line:     lineNum,
				FilePath: filePath,
			})
			continue
		}

		// Check side effect import
		if matches := tsSideEffectImportPattern.FindStringSubmatch(line); matches != nil {
			path := matches[1]
			internal := isTSInternalImport(path)

			imports = append(imports, ImportInfo{
				Path:     path,
				Internal: internal,
				Line:     lineNum,
				FilePath: filePath,
			})
			continue
		}

		// Check require
		if matches := tsRequirePattern.FindAllStringSubmatch(line, -1); matches != nil {
			for _, match := range matches {
				path := match[1]
				internal := isTSInternalImport(path)

				imports = append(imports, ImportInfo{
					Path:     path,
					Internal: internal,
					Line:     lineNum,
					FilePath: filePath,
				})
			}
		}
	}

	return imports, scanner.Err()
}

func isTSInternalImport(path string) bool {
	// Relative imports are internal
	return strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../") || strings.HasPrefix(path, "@/")
}

// GetFileSummary generates a summary for a single file
func GetFileSummary(filePath string) (*FileSummary, error) {
	ft := GetFileType(filePath)

	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	summary := &FileSummary{
		FilePath: filePath,
		FileType: ft,
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		summary.LineCount++
		line := scanner.Text()

		// Check for package declaration (Go)
		if ft == FileTypeGo && strings.HasPrefix(strings.TrimSpace(line), "package ") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				summary.Package = parts[1]
			}
		}

		// Check for main function (more precise - must be the start of the declaration)
		trimmedLine := strings.TrimSpace(line)
		if strings.HasPrefix(trimmedLine, "func main()") || strings.HasPrefix(trimmedLine, "function main(") {
			summary.MainFunction = true
		}

		// Count imports
		if strings.HasPrefix(strings.TrimSpace(line), "import") {
			summary.ImportCount++
		}

		// Count exports (TypeScript/JavaScript)
		if ft != FileTypeGo && strings.HasPrefix(strings.TrimSpace(line), "export") {
			summary.ExportCount++

			// Try to capture export name
			exportMatch := regexp.MustCompile(`export\s+(?:default\s+)?(?:const|let|var|function|class|interface|type)\s+([A-Za-z_$][A-Za-z0-9_$]*)`)
			if matches := exportMatch.FindStringSubmatch(line); matches != nil {
				summary.Exports = append(summary.Exports, matches[1])
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Count functions and types
	signatures, _ := ExtractSignatures(filePath, true)
	summary.FunctionCount = len(signatures)

	types, _ := ExtractTypes(filePath, true)
	summary.TypeCount = len(types)

	return summary, nil
}

// GetDirSummary generates a summary for a directory
func GetDirSummary(dirPath string, maxDepth int) (*DirSummary, error) {
	summary := &DirSummary{
		Path:        dirPath,
		FilesByType: make(map[FileType]int),
	}

	packageSet := make(map[string]bool)

	err := walkDir(dirPath, maxDepth, 0, func(path string, info os.FileInfo) error {
		if info.IsDir() {
			return nil
		}

		ft := GetFileType(path)
		if ft == FileTypeUnknown {
			// Count other file types by extension
			ext := strings.ToLower(filepath.Ext(path))
			if ext != "" {
				summary.FilesByType[FileType(ext[1:])]++
			}
		} else {
			summary.FilesByType[ft]++
		}
		summary.TotalFiles++

		// Count lines
		if file, err := os.Open(path); err == nil {
			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				summary.TotalLines++
			}
			file.Close()
		}

		// Check for entry points
		baseName := filepath.Base(path)
		if baseName == "main.go" || baseName == "index.ts" || baseName == "index.js" || baseName == "main.ts" || baseName == "main.js" {
			relPath, _ := filepath.Rel(dirPath, path)
			if relPath == "" {
				relPath = baseName
			}
			summary.EntryPoints = append(summary.EntryPoints, relPath)
		}

		// Collect package names for Go files
		if ft == FileTypeGo {
			if fileSummary, err := GetFileSummary(path); err == nil && fileSummary.Package != "" {
				if fileSummary.Package != "main" {
					packageSet[fileSummary.Package] = true
				}
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Convert package set to slice
	for pkg := range packageSet {
		summary.KeyPackages = append(summary.KeyPackages, pkg)
	}
	sort.Strings(summary.KeyPackages)

	return summary, nil
}

func walkDir(path string, maxDepth, currentDepth int, fn func(string, os.FileInfo) error) error {
	if maxDepth > 0 && currentDepth >= maxDepth {
		return nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		// Skip hidden files and directories
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		// Skip common non-source directories
		if entry.IsDir() {
			if entry.Name() == "node_modules" || entry.Name() == "vendor" || entry.Name() == "dist" || entry.Name() == "build" {
				continue
			}
		}

		fullPath := filepath.Join(path, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		if err := fn(fullPath, info); err != nil {
			return err
		}

		if entry.IsDir() {
			if err := walkDir(fullPath, maxDepth, currentDepth+1, fn); err != nil {
				return err
			}
		}
	}

	return nil
}

// WalkSourceFiles walks through source files in a directory/file
func WalkSourceFiles(path string, fn func(string) error) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		if IsSupportedFile(path) {
			return fn(path)
		}
		return nil
	}

	return walkDir(path, 0, 0, func(p string, info os.FileInfo) error {
		if !info.IsDir() && IsSupportedFile(p) {
			return fn(p)
		}
		return nil
	})
}

// GroupImportsByType groups imports into internal and external
func GroupImportsByType(imports []ImportInfo) (internal, external []ImportInfo) {
	for _, imp := range imports {
		if imp.Internal {
			internal = append(internal, imp)
		} else {
			external = append(external, imp)
		}
	}
	return
}

// Python regex patterns
var (
	// def function_name(params) -> return_type:
	// async def function_name(params) -> return_type:
	pythonFuncPattern = regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(([^)]*)\)(?:\s*->\s*([^:]+))?:`)
	// class ClassName(BaseClass):
	pythonClassPattern = regexp.MustCompile(`^class\s+([A-Za-z_][A-Za-z0-9_]*)(?:\s*\([^)]*\))?\s*:`)
	// import module
	pythonImportPattern = regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*(?:\s*,\s*[A-Za-z_][A-Za-z0-9_.]*)*)(?:\s+as\s+([A-Za-z_][A-Za-z0-9_]*))?`)
	// from module import name
	pythonFromImportPattern = regexp.MustCompile(`^\s*from\s+([A-Za-z_][A-Za-z0-9_.]*)\s+import\s+(.+)`)
)

func extractPythonSignatures(filePath string, includeAll bool) ([]Signature, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var signatures []Signature
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		if matches := pythonFuncPattern.FindStringSubmatch(line); matches != nil {
			indent := matches[1]
			name := matches[2]
			params := strings.TrimSpace(matches[3])
			returnType := strings.TrimSpace(matches[4])

			// Determine if it's a method (indented inside a class)
			isMethod := len(indent) > 0

			// Python convention: names starting with _ are private
			exported := !strings.HasPrefix(name, "_")

			if includeAll || (exported && !isMethod) {
				signatures = append(signatures, Signature{
					Name:       name,
					Params:     params,
					ReturnType: returnType,
					Exported:   exported && !isMethod,
					Line:       lineNum,
					FilePath:   filePath,
				})
			}
		}
	}

	return signatures, scanner.Err()
}

func extractPythonTypes(filePath string, includeAll bool) ([]TypeDef, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var types []TypeDef
	scanner := bufio.NewScanner(file)
	lineNum := 0
	var currentClass *TypeDef
	currentIndent := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Check for class definition at module level
		if matches := pythonClassPattern.FindStringSubmatch(line); matches != nil {
			// Save previous class if any
			if currentClass != nil {
				types = append(types, *currentClass)
			}

			name := matches[1]
			exported := !strings.HasPrefix(name, "_")

			if includeAll || exported {
				currentClass = &TypeDef{
					Name:     name,
					Kind:     "class",
					Exported: exported,
					Line:     lineNum,
					FilePath: filePath,
				}
				currentIndent = len(line) - len(strings.TrimLeft(line, " \t"))
			} else {
				currentClass = nil
			}
			continue
		}

		// Track class fields (instance variables in __init__ or class attributes)
		if currentClass != nil {
			lineIndent := len(line) - len(strings.TrimLeft(line, " \t"))

			// If we're back at the same or lower indentation, the class is done
			if lineIndent <= currentIndent && trimmed != "" && !strings.HasPrefix(trimmed, "#") {
				types = append(types, *currentClass)
				currentClass = nil
				continue
			}

			// Look for self.field = in __init__ or class-level attributes
			selfFieldPattern := regexp.MustCompile(`^\s*self\.([A-Za-z_][A-Za-z0-9_]*)\s*(?::\s*([^=]+))?\s*=`)
			classAttrPattern := regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*:\s*([^=]+)(?:\s*=)?`)

			if matches := selfFieldPattern.FindStringSubmatch(line); matches != nil {
				fieldName := matches[1]
				fieldType := strings.TrimSpace(matches[2])
				currentClass.Fields = append(currentClass.Fields, FieldDef{
					Name: fieldName,
					Type: fieldType,
				})
			} else if matches := classAttrPattern.FindStringSubmatch(line); matches != nil {
				fieldName := matches[1]
				fieldType := strings.TrimSpace(matches[2])
				// Skip methods
				if !strings.HasPrefix(trimmed, "def ") && !strings.HasPrefix(trimmed, "async def ") {
					currentClass.Fields = append(currentClass.Fields, FieldDef{
						Name: fieldName,
						Type: fieldType,
					})
				}
			}
		}
	}

	// Save last class
	if currentClass != nil {
		types = append(types, *currentClass)
	}

	return types, scanner.Err()
}

func extractPythonImports(filePath string) ([]ImportInfo, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var imports []ImportInfo
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check import statement
		if matches := pythonImportPattern.FindStringSubmatch(line); matches != nil {
			modules := strings.Split(matches[1], ",")
			alias := strings.TrimSpace(matches[2])

			for _, module := range modules {
				module = strings.TrimSpace(module)
				internal := isPythonInternalImport(module)

				imports = append(imports, ImportInfo{
					Path:     module,
					Alias:    alias,
					Internal: internal,
					Line:     lineNum,
					FilePath: filePath,
				})
			}
			continue
		}

		// Check from ... import statement
		if matches := pythonFromImportPattern.FindStringSubmatch(line); matches != nil {
			module := matches[1]
			importList := matches[2]
			internal := isPythonInternalImport(module)

			// Handle multiple imports from same module
			importParts := splitPythonImportList(importList)
			for _, part := range importParts {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}

				alias := ""
				name := part

				// Handle "name as alias" syntax
				if strings.Contains(part, " as ") {
					parts := strings.SplitN(part, " as ", 2)
					name = strings.TrimSpace(parts[0])
					alias = strings.TrimSpace(parts[1])
				}

				imports = append(imports, ImportInfo{
					Path:     module + "." + name,
					Alias:    alias,
					Internal: internal,
					Line:     lineNum,
					FilePath: filePath,
				})
			}
		}
	}

	return imports, scanner.Err()
}

func isPythonInternalImport(path string) bool {
	// Relative imports start with .
	if strings.HasPrefix(path, ".") {
		return true
	}
	// Standard library modules don't have dots
	if !strings.Contains(path, ".") {
		return false
	}
	return false
}

// splitPythonImportList handles Python's import list syntax including parentheses
func splitPythonImportList(importList string) []string {
	var result []string
	depth := 0
	current := ""

	// Remove surrounding parentheses if present
	importList = strings.TrimSpace(importList)
	if strings.HasPrefix(importList, "(") {
		importList = strings.TrimPrefix(importList, "(")
		importList = strings.TrimSuffix(strings.TrimSpace(importList), ")")
	}

	for _, ch := range importList {
		switch ch {
		case '(':
			depth++
			current += string(ch)
		case ')':
			depth--
			current += string(ch)
		case ',':
			if depth == 0 {
				result = append(result, strings.TrimSpace(current))
				current = ""
			} else {
				current += string(ch)
			}
		default:
			current += string(ch)
		}
	}

	if strings.TrimSpace(current) != "" {
		result = append(result, strings.TrimSpace(current))
	}

	return result
}
