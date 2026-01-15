package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/w1n5t0n/desire-paths/internal/tools"
)

func TestGetFormatter(t *testing.T) {
	tests := []struct {
		format   Format
		expected string
	}{
		{FormatJSON, "*output.JSONFormatter"},
		{FormatText, "*output.TextFormatter"},
		{FormatPretty, "*output.PrettyFormatter"},
		{Format("unknown"), "*output.TextFormatter"}, // Default fallback
	}

	for _, tt := range tests {
		t.Run(string(tt.format), func(t *testing.T) {
			formatter := GetFormatter(tt.format)
			typeName := getTypeName(formatter)
			if typeName != tt.expected {
				t.Errorf("Expected formatter type %s, got %s", tt.expected, typeName)
			}
		})
	}
}

func getTypeName(v interface{}) string {
	switch v.(type) {
	case *JSONFormatter:
		return "*output.JSONFormatter"
	case *TextFormatter:
		return "*output.TextFormatter"
	case *PrettyFormatter:
		return "*output.PrettyFormatter"
	default:
		return "unknown"
	}
}

func TestJSONFormatter_Format(t *testing.T) {
	formatter := &JSONFormatter{}

	t.Run("success result with string data", func(t *testing.T) {
		result := tools.NewSuccessResult("test data")
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(output), &parsed); err != nil {
			t.Fatalf("Output is not valid JSON: %v", err)
		}

		if parsed["success"] != true {
			t.Error("Expected success to be true")
		}

		if parsed["data"] != "test data" {
			t.Errorf("Expected data 'test data', got %v", parsed["data"])
		}
	})

	t.Run("error result", func(t *testing.T) {
		result := tools.NewErrorResult(errors.New("test error"))
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(output), &parsed); err != nil {
			t.Fatalf("Output is not valid JSON: %v", err)
		}

		if parsed["success"] != false {
			t.Error("Expected success to be false")
		}

		if parsed["error"] != "test error" {
			t.Errorf("Expected error 'test error', got %v", parsed["error"])
		}
	})

	t.Run("result with metadata", func(t *testing.T) {
		metadata := map[string]interface{}{"count": float64(10)}
		result := tools.NewSuccessResultWithMetadata("data", metadata)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(output), &parsed); err != nil {
			t.Fatalf("Output is not valid JSON: %v", err)
		}

		meta := parsed["metadata"].(map[string]interface{})
		if meta["count"] != float64(10) {
			t.Errorf("Expected metadata count 10, got %v", meta["count"])
		}
	})

	t.Run("result with complex data", func(t *testing.T) {
		data := map[string]interface{}{
			"items": []string{"a", "b", "c"},
			"count": 3,
		}
		result := tools.NewSuccessResult(data)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(output), &parsed); err != nil {
			t.Fatalf("Output is not valid JSON: %v", err)
		}

		dataObj := parsed["data"].(map[string]interface{})
		if dataObj["count"] != float64(3) {
			t.Errorf("Expected count 3, got %v", dataObj["count"])
		}
	})
}

func TestJSONFormatter_Write(t *testing.T) {
	formatter := &JSONFormatter{}
	result := tools.NewSuccessResult("test")

	buf := &bytes.Buffer{}
	err := formatter.Write(buf, result)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "test") {
		t.Error("Output should contain test data")
	}
}

func TestTextFormatter_Format(t *testing.T) {
	formatter := &TextFormatter{}

	t.Run("error result", func(t *testing.T) {
		result := tools.NewErrorResult(errors.New("test error"))
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "Error:") {
			t.Error("Output should contain 'Error:'")
		}

		if !strings.Contains(output, "test error") {
			t.Error("Output should contain error message")
		}
	})

	t.Run("string data", func(t *testing.T) {
		result := tools.NewSuccessResult("hello world")
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "hello world") {
			t.Error("Output should contain the string data")
		}
	})

	t.Run("string slice data", func(t *testing.T) {
		data := []string{"item1", "item2", "item3"}
		result := tools.NewSuccessResult(data)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		for _, item := range data {
			if !strings.Contains(output, item) {
				t.Errorf("Output should contain %s", item)
			}
		}
	})

	t.Run("map data", func(t *testing.T) {
		data := map[string]interface{}{
			"name": "Alice",
			"age":  30,
		}
		result := tools.NewSuccessResult(data)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "name") {
			t.Error("Output should contain 'name' key")
		}

		if !strings.Contains(output, "Alice") {
			t.Error("Output should contain 'Alice' value")
		}
	})

	t.Run("result with metadata", func(t *testing.T) {
		metadata := map[string]interface{}{"count": 5}
		result := tools.NewSuccessResultWithMetadata("data", metadata)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "Metadata:") {
			t.Error("Output should contain 'Metadata:' section")
		}

		if !strings.Contains(output, "count") {
			t.Error("Output should contain metadata key")
		}
	})

	t.Run("interface slice data", func(t *testing.T) {
		data := []interface{}{"a", 1, true}
		result := tools.NewSuccessResult(data)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "1:") {
			t.Error("Output should contain numbered items")
		}
	})
}

func TestTextFormatter_Write(t *testing.T) {
	formatter := &TextFormatter{}
	result := tools.NewSuccessResult("test")

	buf := &bytes.Buffer{}
	err := formatter.Write(buf, result)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "test") {
		t.Error("Output should contain test data")
	}
}

func TestPrettyFormatter_Format(t *testing.T) {
	formatter := &PrettyFormatter{UseColor: false}

	t.Run("error result without color", func(t *testing.T) {
		result := tools.NewErrorResult(errors.New("test error"))
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "Error:") {
			t.Error("Output should contain 'Error:'")
		}

		if !strings.Contains(output, "test error") {
			t.Error("Output should contain error message")
		}

		// Should not contain color codes when UseColor is false
		if strings.Contains(output, "\033[") {
			t.Error("Output should not contain ANSI color codes")
		}
	})

	t.Run("success result without color", func(t *testing.T) {
		result := tools.NewSuccessResult("test data")
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "Success") {
			t.Error("Output should contain 'Success'")
		}

		if !strings.Contains(output, "test data") {
			t.Error("Output should contain the data")
		}
	})

	t.Run("success result with color", func(t *testing.T) {
		formatterWithColor := &PrettyFormatter{UseColor: true}
		result := tools.NewSuccessResult("test data")
		output, err := formatterWithColor.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		// Should contain color codes when UseColor is true
		if !strings.Contains(output, "\033[") {
			t.Error("Output should contain ANSI color codes")
		}
	})

	t.Run("string slice with formatting", func(t *testing.T) {
		data := []string{"first", "second", "third"}
		result := tools.NewSuccessResult(data)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		// Should have numbered items
		if !strings.Contains(output, "1.") || !strings.Contains(output, "2.") {
			t.Error("Output should contain numbered items")
		}
	})

	t.Run("map data with formatting", func(t *testing.T) {
		data := map[string]interface{}{
			"key": "value",
		}
		result := tools.NewSuccessResult(data)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "key") || !strings.Contains(output, "value") {
			t.Error("Output should contain map data")
		}
	})

	t.Run("result with metadata", func(t *testing.T) {
		metadata := map[string]interface{}{"info": "test"}
		result := tools.NewSuccessResultWithMetadata("data", metadata)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed: %v", err)
		}

		if !strings.Contains(output, "Metadata:") {
			t.Error("Output should contain Metadata section")
		}
	})
}

func TestPrettyFormatter_Write(t *testing.T) {
	formatter := &PrettyFormatter{UseColor: false}
	result := tools.NewSuccessResult("test")

	buf := &bytes.Buffer{}
	err := formatter.Write(buf, result)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "test") {
		t.Error("Output should contain test data")
	}
}

func TestHelperFunctions(t *testing.T) {
	t.Run("FormatList", func(t *testing.T) {
		items := []string{"a", "b", "c"}
		output := FormatList(items, FormatJSON)

		if !strings.Contains(output, "a") {
			t.Error("Output should contain list items")
		}
	})

	t.Run("FormatMap", func(t *testing.T) {
		data := map[string]interface{}{"key": "value"}
		output := FormatMap(data, FormatJSON)

		if !strings.Contains(output, "key") {
			t.Error("Output should contain map key")
		}
	})

	t.Run("FormatError", func(t *testing.T) {
		err := errors.New("test error")
		output := FormatError(err, FormatText)

		if !strings.Contains(output, "test error") {
			t.Error("Output should contain error message")
		}
	})
}

func TestWriter(t *testing.T) {
	t.Run("NewWriter", func(t *testing.T) {
		buf := &bytes.Buffer{}
		writer := NewWriter(buf, FormatJSON)

		if writer == nil {
			t.Fatal("NewWriter should not return nil")
		}

		if writer.w != buf {
			t.Error("Writer should use provided io.Writer")
		}
	})

	t.Run("WriteResult", func(t *testing.T) {
		buf := &bytes.Buffer{}
		writer := NewWriter(buf, FormatText)

		result := tools.NewSuccessResult("test")
		err := writer.WriteResult(result)
		if err != nil {
			t.Fatalf("WriteResult failed: %v", err)
		}

		output := buf.String()
		if !strings.Contains(output, "test") {
			t.Error("Output should contain result data")
		}
	})

	t.Run("WriteSuccess", func(t *testing.T) {
		buf := &bytes.Buffer{}
		writer := NewWriter(buf, FormatText)

		err := writer.WriteSuccess("success data")
		if err != nil {
			t.Fatalf("WriteSuccess failed: %v", err)
		}

		output := buf.String()
		if !strings.Contains(output, "success data") {
			t.Error("Output should contain success data")
		}
	})

	t.Run("WriteError", func(t *testing.T) {
		buf := &bytes.Buffer{}
		writer := NewWriter(buf, FormatText)

		err := writer.WriteError(errors.New("test error"))
		if err != nil {
			t.Fatalf("WriteError failed: %v", err)
		}

		output := buf.String()
		if !strings.Contains(output, "test error") {
			t.Error("Output should contain error message")
		}
	})

	t.Run("WriteSuccessWithMetadata", func(t *testing.T) {
		buf := &bytes.Buffer{}
		writer := NewWriter(buf, FormatText)

		metadata := map[string]interface{}{"count": 5}
		err := writer.WriteSuccessWithMetadata("data", metadata)
		if err != nil {
			t.Fatalf("WriteSuccessWithMetadata failed: %v", err)
		}

		output := buf.String()
		if !strings.Contains(output, "data") {
			t.Error("Output should contain data")
		}
	})
}

func TestFormatterEdgeCases(t *testing.T) {
	t.Run("empty result data", func(t *testing.T) {
		formatter := &JSONFormatter{}
		result := tools.NewSuccessResult("")
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed on empty data: %v", err)
		}

		if output == "" {
			t.Error("Output should not be empty")
		}
	})

	t.Run("nil data", func(t *testing.T) {
		formatter := &JSONFormatter{}
		result := tools.NewSuccessResult(nil)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed on nil data: %v", err)
		}

		if output == "" {
			t.Error("Output should not be empty")
		}
	})

	t.Run("nested map data", func(t *testing.T) {
		formatter := &TextFormatter{}
		data := map[string]interface{}{
			"outer": map[string]interface{}{
				"inner": "value",
			},
		}
		result := tools.NewSuccessResult(data)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed on nested data: %v", err)
		}

		if !strings.Contains(output, "outer") || !strings.Contains(output, "inner") {
			t.Error("Output should contain nested map keys")
		}
	})

	t.Run("very long string", func(t *testing.T) {
		formatter := &TextFormatter{}
		longString := strings.Repeat("a", 10000)
		result := tools.NewSuccessResult(longString)
		output, err := formatter.Format(result)
		if err != nil {
			t.Fatalf("Format failed on long string: %v", err)
		}

		if len(output) == 0 {
			t.Error("Output should not be empty")
		}
	})
}

func TestPrettyFormatterColor(t *testing.T) {
	formatter := &PrettyFormatter{UseColor: true}

	t.Run("color method returns colored text", func(t *testing.T) {
		colored := formatter.color(colorRed, "test")
		if !strings.HasPrefix(colored, colorRed) {
			t.Error("Colored text should start with color code")
		}
		if !strings.HasSuffix(colored, colorReset) {
			t.Error("Colored text should end with reset code")
		}
		if !strings.Contains(colored, "test") {
			t.Error("Colored text should contain the text")
		}
	})

	t.Run("color method without UseColor", func(t *testing.T) {
		formatterNoColor := &PrettyFormatter{UseColor: false}
		colored := formatterNoColor.color(colorRed, "test")
		if strings.Contains(colored, "\033[") {
			t.Error("Should not contain color codes when UseColor is false")
		}
		if colored != "test" {
			t.Errorf("Expected 'test', got %s", colored)
		}
	})
}
