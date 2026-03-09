package output

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// =============================================================================
// NewFormatter
// =============================================================================

func TestNewFormatter_JSON(t *testing.T) {
	f := NewFormatter("json")
	if _, ok := f.(*JSONFormatter); !ok {
		t.Errorf("NewFormatter('json') returned %T, want *JSONFormatter", f)
	}
}

func TestNewFormatter_YAML(t *testing.T) {
	f := NewFormatter("yaml")
	if _, ok := f.(*YAMLFormatter); !ok {
		t.Errorf("NewFormatter('yaml') returned %T, want *YAMLFormatter", f)
	}
}

func TestNewFormatter_Table(t *testing.T) {
	f := NewFormatter("table")
	if _, ok := f.(*TableFormatter); !ok {
		t.Errorf("NewFormatter('table') returned %T, want *TableFormatter", f)
	}
}

func TestNewFormatter_DefaultIsTable(t *testing.T) {
	f := NewFormatter("anything-else")
	if _, ok := f.(*TableFormatter); !ok {
		t.Errorf("NewFormatter default returned %T, want *TableFormatter", f)
	}
}

func TestNewFormatter_EmptyStringIsTable(t *testing.T) {
	f := NewFormatter("")
	if _, ok := f.(*TableFormatter); !ok {
		t.Errorf("NewFormatter('') returned %T, want *TableFormatter", f)
	}
}

// =============================================================================
// JSONFormatter
// =============================================================================

func TestJSONFormatter_Map(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer

	data := map[string]interface{}{
		"name":    "test",
		"healthy": true,
		"value":   42,
	}

	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}

	// Output should be valid JSON
	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if parsed["name"] != "test" {
		t.Errorf("name: %v", parsed["name"])
	}
}

func TestJSONFormatter_Struct(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer

	data := struct {
		Service string  `json:"service"`
		Target  float64 `json:"target"`
	}{
		Service: "api",
		Target:  99.9,
	}

	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, `"service": "api"`) {
		t.Errorf("missing service in output: %s", output)
	}
	if !strings.Contains(output, `"target": 99.9`) {
		t.Errorf("missing target in output: %s", output)
	}
}

func TestJSONFormatter_Indented(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer

	data := map[string]string{"key": "value"}
	f.Format(&buf, data)

	if !strings.Contains(buf.String(), "  ") {
		t.Error("output should be indented")
	}
}

func TestJSONFormatter_Slice(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer

	data := []string{"alpha", "beta"}
	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}

	var parsed []string
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(parsed) != 2 || parsed[0] != "alpha" {
		t.Errorf("unexpected: %v", parsed)
	}
}

// =============================================================================
// YAMLFormatter
// =============================================================================

func TestYAMLFormatter_Map(t *testing.T) {
	f := &YAMLFormatter{}
	var buf bytes.Buffer

	data := map[string]interface{}{
		"name":  "sre-toolkit",
		"count": 5,
	}

	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}

	var parsed map[string]interface{}
	if err := yaml.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid YAML: %v", err)
	}
	if parsed["name"] != "sre-toolkit" {
		t.Errorf("name: %v", parsed["name"])
	}
}

func TestYAMLFormatter_Struct(t *testing.T) {
	f := &YAMLFormatter{}
	var buf bytes.Buffer

	data := struct {
		Name   string `yaml:"name"`
		Target float64 `yaml:"target"`
	}{
		Name:   "api-slo",
		Target: 99.95,
	}

	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "name: api-slo") {
		t.Errorf("missing name in output: %s", output)
	}
}

// =============================================================================
// TableFormatter
// =============================================================================

func TestTableFormatter_TableData(t *testing.T) {
	f := &TableFormatter{}
	var buf bytes.Buffer

	td := &TableData{
		Headers: []string{"NAME", "STATUS", "TARGET"},
		Rows: [][]string{
			{"api-slo", "healthy", "99.9%"},
			{"web-slo", "unhealthy", "99.5%"},
		},
	}

	if err := f.Format(&buf, td); err != nil {
		t.Fatalf("Format: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "api-slo") {
		t.Errorf("missing api-slo in output: %s", output)
	}
	if !strings.Contains(output, "web-slo") {
		t.Errorf("missing web-slo in output: %s", output)
	}
}

func TestTableFormatter_EmptySlice(t *testing.T) {
	f := &TableFormatter{}
	var buf bytes.Buffer

	var data []string
	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No results found") {
		t.Errorf("expected 'No results found', got: %s", output)
	}
}

func TestTableFormatter_StructSlice(t *testing.T) {
	type row struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}
	f := &TableFormatter{}
	var buf bytes.Buffer

	data := []row{
		{Name: "svc-a", Status: "ok"},
		{Name: "svc-b", Status: "down"},
	}

	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "svc-a") {
		t.Errorf("missing svc-a: %s", output)
	}
	if !strings.Contains(output, "svc-b") {
		t.Errorf("missing svc-b: %s", output)
	}
}

func TestTableFormatter_SingleObject(t *testing.T) {
	f := &TableFormatter{}
	var buf bytes.Buffer

	data := map[string]string{"key": "value"}
	if err := f.Format(&buf, data); err != nil {
		t.Fatalf("Format: %v", err)
	}

	if buf.Len() == 0 {
		t.Error("expected non-empty output for single object")
	}
}

// =============================================================================
// reflectToTable
// =============================================================================

func TestReflectToTable(t *testing.T) {
	type item struct {
		Name   string `json:"name"`
		Count  int    `json:"count"`
		Active bool   `json:"active"`
	}

	data := []item{
		{Name: "alpha", Count: 10, Active: true},
		{Name: "beta", Count: 20, Active: false},
	}

	headers, rows := reflectToTable(testSliceValue(data))

	if len(headers) != 3 {
		t.Fatalf("expected 3 headers, got %d: %v", len(headers), headers)
	}
	if headers[0] != "NAME" || headers[1] != "COUNT" || headers[2] != "ACTIVE" {
		t.Errorf("headers: %v", headers)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0][0] != "alpha" || rows[1][0] != "beta" {
		t.Errorf("row data: %v", rows)
	}
}

func TestReflectToTable_Empty(t *testing.T) {
	type item struct {
		Name string `json:"name"`
	}
	var data []item

	headers, rows := reflectToTable(testSliceValue(data))
	if headers != nil {
		t.Errorf("expected nil headers, got %v", headers)
	}
	if rows != nil {
		t.Errorf("expected nil rows, got %v", rows)
	}
}

// helper to get reflect.Value for a slice
func testSliceValue(data interface{}) reflect.Value {
	return reflect.ValueOf(data)
}
