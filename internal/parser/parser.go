package parser

import (
	"fmt"
	"regexp"
	"strings"
)

// Language represents a programming language that can be parsed.
type Language string

const (
	LanguageGo         Language = "go"
	LanguageJavaScript Language = "javascript"
	LanguageTypeScript Language = "typescript"
	LanguagePython     Language = "python"
	LanguageUnknown    Language = "unknown"
)

// DetectLanguage attempts to determine the language from a file extension.
func DetectLanguage(filename string) Language {
	switch {
	case strings.HasSuffix(filename, ".go"):
		return LanguageGo
	case strings.HasSuffix(filename, ".js"):
		return LanguageJavaScript
	case strings.HasSuffix(filename, ".jsx"):
		return LanguageJavaScript
	case strings.HasSuffix(filename, ".ts"):
		return LanguageTypeScript
	case strings.HasSuffix(filename, ".tsx"):
		return LanguageTypeScript
	case strings.HasSuffix(filename, ".py"):
		return LanguagePython
	case strings.HasSuffix(filename, ".pyi"):
		return LanguagePython
	default:
		return LanguageUnknown
	}
}

// Parser is the interface for language-agnostic code parsing.
// Implementations should provide language-specific parsing logic.
type Parser interface {
	// Language returns the language this parser handles
	Language() Language

	// ParseFile parses a source file and returns parsed elements
	ParseFile(content string) (*ParsedFile, error)

	// ExtractFunctions extracts function/method definitions
	ExtractFunctions(content string) ([]Function, error)

	// ExtractClasses extracts class/struct/type definitions
	ExtractClasses(content string) ([]Class, error)

	// ExtractImports extracts import/require statements
	ExtractImports(content string) ([]Import, error)

	// ExtractExports extracts export statements (for languages that have them)
	ExtractExports(content string) ([]Export, error)
}

// ParsedFile represents a completely parsed source file.
type ParsedFile struct {
	Language  Language   `json:"language"`
	Functions []Function `json:"functions"`
	Classes   []Class    `json:"classes"`
	Imports   []Import   `json:"imports"`
	Exports   []Export   `json:"exports"`
}

// Function represents a function or method definition.
type Function struct {
	Name       string   `json:"name"`
	Receiver   string   `json:"receiver,omitempty"`    // For methods (e.g., Go receivers, class methods)
	Parameters []string `json:"parameters"`            // Parameter names
	ReturnType string   `json:"return_type,omitempty"` // Return type if available
	Line       int      `json:"line"`                  // Starting line number
	EndLine    int      `json:"end_line,omitempty"`    // Ending line number
	IsExported bool     `json:"is_exported"`           // Whether the function is exported/public
	DocComment string   `json:"doc_comment,omitempty"` // Documentation comment
}

// Class represents a class, struct, interface, or type definition.
type Class struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`                  // "class", "struct", "interface", "type"
	Methods    []string `json:"methods,omitempty"`     // Method names
	Fields     []string `json:"fields,omitempty"`      // Field names
	Line       int      `json:"line"`                  // Starting line number
	EndLine    int      `json:"end_line,omitempty"`    // Ending line number
	IsExported bool     `json:"is_exported"`           // Whether the type is exported/public
	DocComment string   `json:"doc_comment,omitempty"` // Documentation comment
}

// Import represents an import or require statement.
type Import struct {
	Path  string `json:"path"`            // Import path or module name
	Alias string `json:"alias,omitempty"` // Import alias if any
	Line  int    `json:"line"`            // Line number
}

// Export represents an export statement.
type Export struct {
	Name string `json:"name"`
	Type string `json:"type"` // "function", "class", "variable", "default"
	Line int    `json:"line"` // Line number
}

// GetParser returns a parser for the specified language.
// Returns an error if the language is not supported.
func GetParser(lang Language) (Parser, error) {
	switch lang {
	case LanguageGo:
		return &GoParser{}, nil
	case LanguageJavaScript, LanguageTypeScript:
		return &JSParser{lang: lang}, nil
	case LanguagePython:
		return &PythonParser{}, nil
	default:
		return nil, fmt.Errorf("unsupported language: %s", lang)
	}
}

// GoParser implements Parser for Go language.
type GoParser struct{}

func (p *GoParser) Language() Language {
	return LanguageGo
}

func (p *GoParser) ParseFile(content string) (*ParsedFile, error) {
	functions, err := p.ExtractFunctions(content)
	if err != nil {
		return nil, err
	}

	classes, err := p.ExtractClasses(content)
	if err != nil {
		return nil, err
	}

	imports, err := p.ExtractImports(content)
	if err != nil {
		return nil, err
	}

	exports, err := p.ExtractExports(content)
	if err != nil {
		return nil, err
	}

	return &ParsedFile{
		Language:  LanguageGo,
		Functions: functions,
		Classes:   classes,
		Imports:   imports,
		Exports:   exports,
	}, nil
}

func (p *GoParser) ExtractFunctions(content string) ([]Function, error) {
	var functions []Function
	lines := strings.Split(content, "\n")

	// Regex for Go functions: func (receiver Type) Name(params) returnType
	funcRegex := regexp.MustCompile(`^\s*func\s+(?:\((\w+)\s+\*?(\w+)\)\s+)?([A-Za-z0-9_]+)\s*\((.*?)\)\s*(.*)?\s*\{?`)

	var lastComment string
	for i, line := range lines {
		// Track doc comments
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			if lastComment != "" {
				lastComment += "\n"
			}
			lastComment += strings.TrimSpace(line)
			continue
		}

		matches := funcRegex.FindStringSubmatch(line)
		if matches != nil {
			receiverName := matches[1]
			receiverType := matches[2]
			funcName := matches[3]
			params := matches[4]
			returnType := strings.TrimSpace(matches[5])

			receiver := ""
			if receiverType != "" {
				receiver = receiverType
				if receiverName != "" {
					receiver = receiverName + " " + receiverType
				}
			}

			// Parse parameters
			paramList := []string{}
			if params != "" {
				paramParts := strings.Split(params, ",")
				for _, part := range paramParts {
					part = strings.TrimSpace(part)
					if part != "" {
						paramList = append(paramList, part)
					}
				}
			}

			functions = append(functions, Function{
				Name:       funcName,
				Receiver:   receiver,
				Parameters: paramList,
				ReturnType: returnType,
				Line:       i + 1,
				IsExported: len(funcName) > 0 && funcName[0] >= 'A' && funcName[0] <= 'Z',
				DocComment: lastComment,
			})
			lastComment = ""
		} else if strings.TrimSpace(line) != "" && !strings.HasPrefix(strings.TrimSpace(line), "//") {
			lastComment = ""
		}
	}

	return functions, nil
}

func (p *GoParser) ExtractClasses(content string) ([]Class, error) {
	var classes []Class
	lines := strings.Split(content, "\n")

	// Regex for Go types: type Name struct/interface
	typeRegex := regexp.MustCompile(`^\s*type\s+([A-Za-z0-9_]+)\s+(struct|interface)`)

	var lastComment string
	for i, line := range lines {
		// Track doc comments
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			if lastComment != "" {
				lastComment += "\n"
			}
			lastComment += strings.TrimSpace(line)
			continue
		}

		matches := typeRegex.FindStringSubmatch(line)
		if matches != nil {
			typeName := matches[1]
			typeKind := matches[2]

			classes = append(classes, Class{
				Name:       typeName,
				Type:       typeKind,
				Line:       i + 1,
				IsExported: len(typeName) > 0 && typeName[0] >= 'A' && typeName[0] <= 'Z',
				DocComment: lastComment,
			})
			lastComment = ""
		} else if strings.TrimSpace(line) != "" && !strings.HasPrefix(strings.TrimSpace(line), "//") {
			lastComment = ""
		}
	}

	return classes, nil
}

func (p *GoParser) ExtractImports(content string) ([]Import, error) {
	var imports []Import
	lines := strings.Split(content, "\n")

	// Regex for Go imports
	singleImportRegex := regexp.MustCompile(`^\s*import\s+(?:(\w+)\s+)?"([^"]+)"`)
	groupImportRegex := regexp.MustCompile(`^\s*(?:(\w+)\s+)?"([^"]+)"`)

	inImportBlock := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Check for import block start
		if strings.HasPrefix(trimmed, "import (") {
			inImportBlock = true
			continue
		}

		// Check for import block end
		if inImportBlock && strings.HasPrefix(trimmed, ")") {
			inImportBlock = false
			continue
		}

		// Parse imports
		var matches []string
		if inImportBlock {
			matches = groupImportRegex.FindStringSubmatch(line)
		} else {
			matches = singleImportRegex.FindStringSubmatch(line)
		}

		if matches != nil {
			alias := matches[1]
			path := matches[2]

			imports = append(imports, Import{
				Path:  path,
				Alias: alias,
				Line:  i + 1,
			})
		}
	}

	return imports, nil
}

func (p *GoParser) ExtractExports(content string) ([]Export, error) {
	// In Go, exports are determined by capitalization
	// We can reuse function and class extraction and filter for exported items
	var exports []Export

	functions, _ := p.ExtractFunctions(content)
	for _, fn := range functions {
		if fn.IsExported {
			exports = append(exports, Export{
				Name: fn.Name,
				Type: "function",
				Line: fn.Line,
			})
		}
	}

	classes, _ := p.ExtractClasses(content)
	for _, cls := range classes {
		if cls.IsExported {
			exports = append(exports, Export{
				Name: cls.Name,
				Type: cls.Type,
				Line: cls.Line,
			})
		}
	}

	return exports, nil
}

// JSParser implements Parser for JavaScript and TypeScript.
type JSParser struct {
	lang Language
}

func (p *JSParser) Language() Language {
	return p.lang
}

func (p *JSParser) ParseFile(content string) (*ParsedFile, error) {
	functions, err := p.ExtractFunctions(content)
	if err != nil {
		return nil, err
	}

	classes, err := p.ExtractClasses(content)
	if err != nil {
		return nil, err
	}

	imports, err := p.ExtractImports(content)
	if err != nil {
		return nil, err
	}

	exports, err := p.ExtractExports(content)
	if err != nil {
		return nil, err
	}

	return &ParsedFile{
		Language:  p.lang,
		Functions: functions,
		Classes:   classes,
		Imports:   imports,
		Exports:   exports,
	}, nil
}

func (p *JSParser) ExtractFunctions(content string) ([]Function, error) {
	var functions []Function
	lines := strings.Split(content, "\n")

	// Regex patterns for various JS/TS function declarations
	functionRegex := regexp.MustCompile(`^\s*(?:export\s+)?(?:async\s+)?function\s+([A-Za-z0-9_$]+)\s*\((.*?)\)`)
	arrowFuncRegex := regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+([A-Za-z0-9_$]+)\s*=\s*(?:async\s+)?\((.*?)\)\s*=>`)
	methodRegex := regexp.MustCompile(`^\s*(?:async\s+)?([A-Za-z0-9_$]+)\s*\((.*?)\)\s*\{`)

	for i, line := range lines {
		// Try function declaration
		if matches := functionRegex.FindStringSubmatch(line); matches != nil {
			funcName := matches[1]
			params := matches[2]

			paramList := []string{}
			if params != "" {
				paramParts := strings.Split(params, ",")
				for _, part := range paramParts {
					part = strings.TrimSpace(part)
					if part != "" {
						paramList = append(paramList, part)
					}
				}
			}

			functions = append(functions, Function{
				Name:       funcName,
				Parameters: paramList,
				Line:       i + 1,
				IsExported: strings.Contains(line, "export"),
			})
			continue
		}

		// Try arrow function
		if matches := arrowFuncRegex.FindStringSubmatch(line); matches != nil {
			funcName := matches[1]
			params := matches[2]

			paramList := []string{}
			if params != "" {
				paramParts := strings.Split(params, ",")
				for _, part := range paramParts {
					part = strings.TrimSpace(part)
					if part != "" {
						paramList = append(paramList, part)
					}
				}
			}

			functions = append(functions, Function{
				Name:       funcName,
				Parameters: paramList,
				Line:       i + 1,
				IsExported: strings.Contains(line, "export"),
			})
			continue
		}

		// Try method declaration (inside class)
		if matches := methodRegex.FindStringSubmatch(line); matches != nil {
			methodName := matches[1]
			params := matches[2]

			// Skip common keywords
			if methodName == "if" || methodName == "for" || methodName == "while" || methodName == "catch" {
				continue
			}

			paramList := []string{}
			if params != "" {
				paramParts := strings.Split(params, ",")
				for _, part := range paramParts {
					part = strings.TrimSpace(part)
					if part != "" {
						paramList = append(paramList, part)
					}
				}
			}

			functions = append(functions, Function{
				Name:       methodName,
				Parameters: paramList,
				Line:       i + 1,
				IsExported: false, // Methods are part of classes
			})
		}
	}

	return functions, nil
}

func (p *JSParser) ExtractClasses(content string) ([]Class, error) {
	var classes []Class
	lines := strings.Split(content, "\n")

	// Regex for class declarations
	classRegex := regexp.MustCompile(`^\s*(?:export\s+)?(?:default\s+)?class\s+([A-Za-z0-9_$]+)`)

	for i, line := range lines {
		matches := classRegex.FindStringSubmatch(line)
		if matches != nil {
			className := matches[1]

			classes = append(classes, Class{
				Name:       className,
				Type:       "class",
				Line:       i + 1,
				IsExported: strings.Contains(line, "export"),
			})
		}
	}

	return classes, nil
}

func (p *JSParser) ExtractImports(content string) ([]Import, error) {
	var imports []Import
	lines := strings.Split(content, "\n")

	// Regex for various import patterns
	importRegex := regexp.MustCompile(`^\s*import\s+(?:([A-Za-z0-9_$]+)\s+from\s+)?['"]([^'"]+)['"]`)
	namedImportRegex := regexp.MustCompile(`^\s*import\s+\{[^}]+\}\s+from\s+['"]([^'"]+)['"]`)
	requireRegex := regexp.MustCompile(`^\s*(?:const|let|var)\s+(?:\{[^}]+\}|[A-Za-z0-9_$]+)\s*=\s*require\(['"]([^'"]+)['"]\)`)

	for i, line := range lines {
		// Try ES6 import
		if matches := importRegex.FindStringSubmatch(line); matches != nil {
			alias := matches[1]
			path := matches[2]

			imports = append(imports, Import{
				Path:  path,
				Alias: alias,
				Line:  i + 1,
			})
			continue
		}

		// Try named imports
		if matches := namedImportRegex.FindStringSubmatch(line); matches != nil {
			path := matches[1]

			imports = append(imports, Import{
				Path: path,
				Line: i + 1,
			})
			continue
		}

		// Try CommonJS require
		if matches := requireRegex.FindStringSubmatch(line); matches != nil {
			path := matches[1]

			imports = append(imports, Import{
				Path: path,
				Line: i + 1,
			})
		}
	}

	return imports, nil
}

func (p *JSParser) ExtractExports(content string) ([]Export, error) {
	var exports []Export
	lines := strings.Split(content, "\n")

	// Regex for various export patterns
	defaultExportRegex := regexp.MustCompile(`^\s*export\s+default\s+(?:class|function)?\s*([A-Za-z0-9_$]+)?`)
	namedExportRegex := regexp.MustCompile(`^\s*export\s+(?:const|let|var|function|class)\s+([A-Za-z0-9_$]+)`)
	exportListRegex := regexp.MustCompile(`^\s*export\s+\{([^}]+)\}`)

	for i, line := range lines {
		// Try default export
		if matches := defaultExportRegex.FindStringSubmatch(line); matches != nil {
			name := matches[1]
			if name == "" {
				name = "default"
			}

			exports = append(exports, Export{
				Name: name,
				Type: "default",
				Line: i + 1,
			})
			continue
		}

		// Try named export
		if matches := namedExportRegex.FindStringSubmatch(line); matches != nil {
			name := matches[1]

			exportType := "variable"
			if strings.Contains(line, "function") {
				exportType = "function"
			} else if strings.Contains(line, "class") {
				exportType = "class"
			}

			exports = append(exports, Export{
				Name: name,
				Type: exportType,
				Line: i + 1,
			})
			continue
		}

		// Try export list
		if matches := exportListRegex.FindStringSubmatch(line); matches != nil {
			exportList := matches[1]
			names := strings.Split(exportList, ",")
			for _, name := range names {
				name = strings.TrimSpace(name)
				if name != "" {
					exports = append(exports, Export{
						Name: name,
						Type: "variable",
						Line: i + 1,
					})
				}
			}
		}
	}

	return exports, nil
}

// PythonParser implements Parser for Python language.
type PythonParser struct{}

func (p *PythonParser) Language() Language {
	return LanguagePython
}

func (p *PythonParser) ParseFile(content string) (*ParsedFile, error) {
	functions, err := p.ExtractFunctions(content)
	if err != nil {
		return nil, err
	}

	classes, err := p.ExtractClasses(content)
	if err != nil {
		return nil, err
	}

	imports, err := p.ExtractImports(content)
	if err != nil {
		return nil, err
	}

	exports, err := p.ExtractExports(content)
	if err != nil {
		return nil, err
	}

	return &ParsedFile{
		Language:  LanguagePython,
		Functions: functions,
		Classes:   classes,
		Imports:   imports,
		Exports:   exports,
	}, nil
}

func (p *PythonParser) ExtractFunctions(content string) ([]Function, error) {
	var functions []Function
	lines := strings.Split(content, "\n")

	// Python function patterns
	// def function_name(params) -> return_type:
	// async def function_name(params) -> return_type:
	funcRegex := regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(([^)]*)\)(?:\s*->\s*([^:]+))?:`)

	var lastDocstring string
	var lastComment string
	inDocstring := false
	docstringDelim := ""

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Track docstrings
		if inDocstring {
			if strings.Contains(line, docstringDelim) {
				inDocstring = false
			}
			continue
		}

		// Start of docstring
		if strings.HasPrefix(trimmed, `"""`) || strings.HasPrefix(trimmed, `'''`) {
			docstringDelim = trimmed[:3]
			if strings.Count(trimmed, docstringDelim) >= 2 {
				// Single-line docstring
				lastDocstring = strings.Trim(trimmed, `"'`)
			} else {
				inDocstring = true
				lastDocstring = trimmed[3:]
			}
			continue
		}

		// Track comments
		if strings.HasPrefix(trimmed, "#") {
			if lastComment != "" {
				lastComment += "\n"
			}
			lastComment += trimmed
			continue
		}

		matches := funcRegex.FindStringSubmatch(line)
		if matches != nil {
			indent := matches[1]
			funcName := matches[2]
			params := strings.TrimSpace(matches[3])
			returnType := strings.TrimSpace(matches[4])

			// Determine if it's a method (indented inside a class)
			isMethod := len(indent) > 0

			// Python doesn't have explicit exports - everything is accessible
			// Convention: names starting with _ are "private"
			isExported := !strings.HasPrefix(funcName, "_")

			paramList := []string{}
			if params != "" {
				// Split params, handling default values with = and type hints with :
				paramParts := splitPythonParams(params)
				for _, part := range paramParts {
					part = strings.TrimSpace(part)
					if part != "" {
						paramList = append(paramList, part)
					}
				}
			}

			docComment := lastComment
			if docComment == "" {
				docComment = lastDocstring
			}

			functions = append(functions, Function{
				Name:       funcName,
				Parameters: paramList,
				ReturnType: returnType,
				Line:       i + 1,
				IsExported: isExported && !isMethod,
				DocComment: docComment,
			})

			lastComment = ""
			lastDocstring = ""
		} else if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			lastComment = ""
		}
	}

	return functions, nil
}

// splitPythonParams handles Python's complex parameter syntax including defaults and type hints
func splitPythonParams(params string) []string {
	var result []string
	depth := 0
	current := ""

	for _, ch := range params {
		switch ch {
		case '(', '[', '{':
			depth++
			current += string(ch)
		case ')', ']', '}':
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

func (p *PythonParser) ExtractClasses(content string) ([]Class, error) {
	var classes []Class
	lines := strings.Split(content, "\n")

	// class ClassName(BaseClass):
	classRegex := regexp.MustCompile(`^class\s+([A-Za-z_][A-Za-z0-9_]*)(?:\s*\([^)]*\))?\s*:`)

	var lastDocstring string
	var lastComment string
	inDocstring := false
	docstringDelim := ""

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Track docstrings
		if inDocstring {
			if strings.Contains(line, docstringDelim) {
				inDocstring = false
			}
			continue
		}

		// Start of docstring
		if strings.HasPrefix(trimmed, `"""`) || strings.HasPrefix(trimmed, `'''`) {
			docstringDelim = trimmed[:3]
			if strings.Count(trimmed, docstringDelim) >= 2 {
				lastDocstring = strings.Trim(trimmed, `"'`)
			} else {
				inDocstring = true
				lastDocstring = trimmed[3:]
			}
			continue
		}

		// Track comments
		if strings.HasPrefix(trimmed, "#") {
			if lastComment != "" {
				lastComment += "\n"
			}
			lastComment += trimmed
			continue
		}

		matches := classRegex.FindStringSubmatch(line)
		if matches != nil {
			className := matches[1]

			// Convention: names starting with _ are "private"
			isExported := !strings.HasPrefix(className, "_")

			docComment := lastComment
			if docComment == "" {
				docComment = lastDocstring
			}

			classes = append(classes, Class{
				Name:       className,
				Type:       "class",
				Line:       i + 1,
				IsExported: isExported,
				DocComment: docComment,
			})

			lastComment = ""
			lastDocstring = ""
		} else if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			lastComment = ""
		}
	}

	return classes, nil
}

func (p *PythonParser) ExtractImports(content string) ([]Import, error) {
	var imports []Import
	lines := strings.Split(content, "\n")

	// import module
	// import module as alias
	// from module import name
	// from module import name as alias
	importRegex := regexp.MustCompile(`^\s*import\s+([A-Za-z_][A-Za-z0-9_.]*(?:\s*,\s*[A-Za-z_][A-Za-z0-9_.]*)*)(?:\s+as\s+([A-Za-z_][A-Za-z0-9_]*))?`)
	fromImportRegex := regexp.MustCompile(`^\s*from\s+([A-Za-z_][A-Za-z0-9_.]*)\s+import\s+(.+)`)

	for i, line := range lines {
		// Check import statement
		if matches := importRegex.FindStringSubmatch(line); matches != nil {
			moduleParts := strings.Split(matches[1], ",")
			alias := strings.TrimSpace(matches[2])

			for _, modulePart := range moduleParts {
				module := strings.TrimSpace(modulePart)
				imports = append(imports, Import{
					Path:  module,
					Alias: alias,
					Line:  i + 1,
				})
			}
			continue
		}

		// Check from ... import statement
		if matches := fromImportRegex.FindStringSubmatch(line); matches != nil {
			module := matches[1]
			importList := matches[2]

			// Handle multiple imports from same module
			importParts := splitPythonParams(importList)
			for _, part := range importParts {
				part = strings.TrimSpace(part)
				// Handle "name as alias" syntax
				if strings.Contains(part, " as ") {
					parts := strings.SplitN(part, " as ", 2)
					imports = append(imports, Import{
						Path:  module + "." + strings.TrimSpace(parts[0]),
						Alias: strings.TrimSpace(parts[1]),
						Line:  i + 1,
					})
				} else if part != "" {
					imports = append(imports, Import{
						Path: module + "." + part,
						Line: i + 1,
					})
				}
			}
		}
	}

	return imports, nil
}

func (p *PythonParser) ExtractExports(content string) ([]Export, error) {
	var exports []Export
	lines := strings.Split(content, "\n")

	// In Python, exports are determined by __all__ or by convention (no leading _)
	// __all__ = ['name1', 'name2']
	allRegex := regexp.MustCompile(`^\s*__all__\s*=\s*\[([^\]]+)\]`)

	// Also capture top-level function and class definitions as exports
	funcRegex := regexp.MustCompile(`^def\s+([A-Za-z][A-Za-z0-9_]*)\s*\(`)
	classRegex := regexp.MustCompile(`^class\s+([A-Za-z][A-Za-z0-9_]*)`)

	for i, line := range lines {
		// Check for __all__ definition
		if matches := allRegex.FindStringSubmatch(line); matches != nil {
			names := matches[1]
			// Parse the list of names
			nameRegex := regexp.MustCompile(`['"]([^'"]+)['"]`)
			nameMatches := nameRegex.FindAllStringSubmatch(names, -1)
			for _, m := range nameMatches {
				exports = append(exports, Export{
					Name: m[1],
					Type: "variable",
					Line: i + 1,
				})
			}
			continue
		}

		// Top-level function definitions (no leading underscore)
		if matches := funcRegex.FindStringSubmatch(line); matches != nil {
			exports = append(exports, Export{
				Name: matches[1],
				Type: "function",
				Line: i + 1,
			})
			continue
		}

		// Top-level class definitions (no leading underscore)
		if matches := classRegex.FindStringSubmatch(line); matches != nil {
			exports = append(exports, Export{
				Name: matches[1],
				Type: "class",
				Line: i + 1,
			})
		}
	}

	return exports, nil
}
