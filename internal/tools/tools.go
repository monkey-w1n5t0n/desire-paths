package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

// Tool is the interface that all tools must implement.
// Each tool provides a specific functionality for code analysis or manipulation.
type Tool interface {
	// Name returns the unique identifier for the tool (e.g., "grep", "ast-query")
	Name() string

	// Description returns a human-readable description of what the tool does
	Description() string

	// Run executes the tool with the given arguments and returns a Result
	Run(ctx context.Context, args []string) (Result, error)
}

// Result represents the output of a tool execution.
// It supports both successful operations with data and error states.
type Result struct {
	// Success indicates whether the tool execution completed successfully
	Success bool `json:"success"`

	// Data contains the tool's output. Can be any serializable type.
	// Common types: string, []string, map[string]interface{}, or custom structs
	Data interface{} `json:"data,omitempty"`

	// Error contains the error message if Success is false
	Error string `json:"error,omitempty"`

	// Metadata contains optional additional information about the execution
	// Examples: execution time, files processed, warnings
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// NewSuccessResult creates a Result for a successful tool execution.
func NewSuccessResult(data interface{}) Result {
	return Result{
		Success: true,
		Data:    data,
	}
}

// NewSuccessResultWithMetadata creates a Result for a successful tool execution with metadata.
func NewSuccessResultWithMetadata(data interface{}, metadata map[string]interface{}) Result {
	return Result{
		Success:  true,
		Data:     data,
		Metadata: metadata,
	}
}

// NewErrorResult creates a Result for a failed tool execution.
func NewErrorResult(err error) Result {
	return Result{
		Success: false,
		Error:   err.Error(),
	}
}

// NewErrorResultWithMessage creates a Result for a failed tool execution with a custom message.
func NewErrorResultWithMessage(message string) Result {
	return Result{
		Success: false,
		Error:   message,
	}
}

// ToJSON serializes the Result to JSON format.
func (r Result) ToJSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// String provides a simple string representation of the Result.
// For detailed output, use a formatter from the output package.
func (r Result) String() string {
	if !r.Success {
		return fmt.Sprintf("Error: %s", r.Error)
	}
	return fmt.Sprintf("%v", r.Data)
}

// Registry manages a collection of available tools.
// It provides lookup and enumeration capabilities.
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates a new empty tool registry.
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds a tool to the registry.
// Returns an error if a tool with the same name already exists.
func (r *Registry) Register(tool Tool) error {
	name := tool.Name()
	if _, exists := r.tools[name]; exists {
		return fmt.Errorf("tool %q is already registered", name)
	}
	r.tools[name] = tool
	return nil
}

// Get retrieves a tool by name.
// Returns nil if the tool is not found.
func (r *Registry) Get(name string) Tool {
	return r.tools[name]
}

// List returns all registered tool names.
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

// GetAll returns all registered tools.
func (r *Registry) GetAll() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// ValidationError represents an error in tool argument validation.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("validation error for %s: %s", e.Field, e.Message)
	}
	return fmt.Sprintf("validation error: %s", e.Message)
}

// NewValidationError creates a new validation error.
func NewValidationError(field, message string) ValidationError {
	return ValidationError{
		Field:   field,
		Message: message,
	}
}

// ExecutionError represents an error during tool execution.
type ExecutionError struct {
	Tool    string
	Message string
	Cause   error
}

func (e ExecutionError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("tool %q execution failed: %s: %v", e.Tool, e.Message, e.Cause)
	}
	return fmt.Sprintf("tool %q execution failed: %s", e.Tool, e.Message)
}

func (e ExecutionError) Unwrap() error {
	return e.Cause
}

// NewExecutionError creates a new execution error.
func NewExecutionError(tool, message string, cause error) ExecutionError {
	return ExecutionError{
		Tool:    tool,
		Message: message,
		Cause:   cause,
	}
}
