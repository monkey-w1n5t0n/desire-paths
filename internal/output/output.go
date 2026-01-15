package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/w1n5t0n/desire-paths/internal/tools"
)

// Format represents the output format type
type Format string

const (
	// FormatJSON outputs in JSON format for machine consumption
	FormatJSON Format = "json"

	// FormatText outputs in human-readable text format
	FormatText Format = "text"

	// FormatPretty outputs in enhanced human-readable format with colors and formatting
	FormatPretty Format = "pretty"
)

// Formatter handles formatting and outputting tool results
type Formatter interface {
	// Format converts a Result to the appropriate output format
	Format(result tools.Result) (string, error)

	// Write formats and writes a Result to the provided writer
	Write(w io.Writer, result tools.Result) error
}

// GetFormatter returns a Formatter for the specified format
func GetFormatter(format Format) Formatter {
	switch format {
	case FormatJSON:
		return &JSONFormatter{}
	case FormatPretty:
		return &PrettyFormatter{}
	case FormatText:
		fallthrough
	default:
		return &TextFormatter{}
	}
}

// JSONFormatter outputs results in JSON format
type JSONFormatter struct{}

func (f *JSONFormatter) Format(result tools.Result) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal result to JSON: %w", err)
	}
	return string(data), nil
}

func (f *JSONFormatter) Write(w io.Writer, result tools.Result) error {
	formatted, err := f.Format(result)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, formatted)
	return err
}

// TextFormatter outputs results in simple text format
type TextFormatter struct{}

func (f *TextFormatter) Format(result tools.Result) (string, error) {
	var builder strings.Builder

	if !result.Success {
		builder.WriteString("Error: ")
		builder.WriteString(result.Error)
		builder.WriteString("\n")
		return builder.String(), nil
	}

	// Format the data based on its type
	switch data := result.Data.(type) {
	case string:
		builder.WriteString(data)
	case []string:
		for _, item := range data {
			builder.WriteString(item)
			builder.WriteString("\n")
		}
	case map[string]interface{}:
		f.formatMap(&builder, data, 0)
	case []interface{}:
		for i, item := range data {
			builder.WriteString(fmt.Sprintf("%d: %v\n", i+1, item))
		}
	default:
		// Fallback to fmt.Sprintf for unknown types
		builder.WriteString(fmt.Sprintf("%v", data))
	}

	// Add metadata if present
	if len(result.Metadata) > 0 {
		builder.WriteString("\nMetadata:\n")
		f.formatMap(&builder, result.Metadata, 1)
	}

	return builder.String(), nil
}

func (f *TextFormatter) formatMap(builder *strings.Builder, m map[string]interface{}, indent int) {
	prefix := strings.Repeat("  ", indent)
	for key, value := range m {
		switch v := value.(type) {
		case map[string]interface{}:
			builder.WriteString(fmt.Sprintf("%s%s:\n", prefix, key))
			f.formatMap(builder, v, indent+1)
		case []interface{}:
			builder.WriteString(fmt.Sprintf("%s%s:\n", prefix, key))
			for i, item := range v {
				builder.WriteString(fmt.Sprintf("%s  %d: %v\n", prefix, i+1, item))
			}
		default:
			builder.WriteString(fmt.Sprintf("%s%s: %v\n", prefix, key, v))
		}
	}
}

func (f *TextFormatter) Write(w io.Writer, result tools.Result) error {
	formatted, err := f.Format(result)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(w, formatted)
	return err
}

// PrettyFormatter outputs results in enhanced human-readable format
type PrettyFormatter struct {
	// UseColor determines if ANSI color codes should be used
	UseColor bool
}

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
)

func (f *PrettyFormatter) color(color, text string) string {
	if !f.UseColor {
		return text
	}
	return color + text + colorReset
}

func (f *PrettyFormatter) Format(result tools.Result) (string, error) {
	var builder strings.Builder

	if !result.Success {
		builder.WriteString(f.color(colorRed+colorBold, "✗ Error: "))
		builder.WriteString(f.color(colorRed, result.Error))
		builder.WriteString("\n")
		return builder.String(), nil
	}

	builder.WriteString(f.color(colorGreen+colorBold, "✓ Success\n"))
	builder.WriteString(f.color(colorCyan, "─────────\n"))

	// Format the data based on its type
	switch data := result.Data.(type) {
	case string:
		builder.WriteString(data)
		builder.WriteString("\n")
	case []string:
		for i, item := range data {
			builder.WriteString(f.color(colorGray, fmt.Sprintf("%d. ", i+1)))
			builder.WriteString(item)
			builder.WriteString("\n")
		}
	case map[string]interface{}:
		f.formatMapPretty(&builder, data, 0)
	case []interface{}:
		for i, item := range data {
			builder.WriteString(f.color(colorBlue, fmt.Sprintf("%d. ", i+1)))
			builder.WriteString(fmt.Sprintf("%v\n", item))
		}
	default:
		// Fallback to fmt.Sprintf for unknown types
		builder.WriteString(fmt.Sprintf("%v\n", data))
	}

	// Add metadata if present
	if len(result.Metadata) > 0 {
		builder.WriteString("\n")
		builder.WriteString(f.color(colorYellow+colorBold, "Metadata:\n"))
		builder.WriteString(f.color(colorYellow, "─────────\n"))
		f.formatMapPretty(&builder, result.Metadata, 0)
	}

	return builder.String(), nil
}

func (f *PrettyFormatter) formatMapPretty(builder *strings.Builder, m map[string]interface{}, indent int) {
	prefix := strings.Repeat("  ", indent)
	for key, value := range m {
		switch v := value.(type) {
		case map[string]interface{}:
			builder.WriteString(fmt.Sprintf("%s%s%s:\n", prefix, f.color(colorCyan+colorBold, key), colorReset))
			f.formatMapPretty(builder, v, indent+1)
		case []interface{}:
			builder.WriteString(fmt.Sprintf("%s%s%s:\n", prefix, f.color(colorCyan+colorBold, key), colorReset))
			for i, item := range v {
				builder.WriteString(fmt.Sprintf("%s  %s %v\n", prefix, f.color(colorGray, fmt.Sprintf("%d.", i+1)), item))
			}
		default:
			builder.WriteString(fmt.Sprintf("%s%s%s: %v\n", prefix, f.color(colorCyan, key), colorReset, v))
		}
	}
}

func (f *PrettyFormatter) Write(w io.Writer, result tools.Result) error {
	formatted, err := f.Format(result)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(w, formatted)
	return err
}

// FormatList is a helper function to format a list of items
func FormatList(items []string, format Format) string {
	result := tools.NewSuccessResult(items)
	formatter := GetFormatter(format)
	formatted, _ := formatter.Format(result)
	return formatted
}

// FormatMap is a helper function to format a map of data
func FormatMap(data map[string]interface{}, format Format) string {
	result := tools.NewSuccessResult(data)
	formatter := GetFormatter(format)
	formatted, _ := formatter.Format(result)
	return formatted
}

// FormatError is a helper function to format an error
func FormatError(err error, format Format) string {
	result := tools.NewErrorResult(err)
	formatter := GetFormatter(format)
	formatted, _ := formatter.Format(result)
	return formatted
}

// Writer is a convenience wrapper for writing formatted output
type Writer struct {
	w         io.Writer
	formatter Formatter
}

// NewWriter creates a new Writer with the specified format
func NewWriter(w io.Writer, format Format) *Writer {
	return &Writer{
		w:         w,
		formatter: GetFormatter(format),
	}
}

// WriteResult writes a formatted result to the underlying writer
func (w *Writer) WriteResult(result tools.Result) error {
	return w.formatter.Write(w.w, result)
}

// WriteSuccess writes a successful result with the given data
func (w *Writer) WriteSuccess(data interface{}) error {
	return w.WriteResult(tools.NewSuccessResult(data))
}

// WriteError writes an error result
func (w *Writer) WriteError(err error) error {
	return w.WriteResult(tools.NewErrorResult(err))
}

// WriteSuccessWithMetadata writes a successful result with metadata
func (w *Writer) WriteSuccessWithMetadata(data interface{}, metadata map[string]interface{}) error {
	return w.WriteResult(tools.NewSuccessResultWithMetadata(data, metadata))
}
