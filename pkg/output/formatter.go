package output

import "io"

// Formatter defines the interface for output formatting.
type Formatter interface {
	Format(w io.Writer, data interface{}) error
}

// NewFormatter creates a formatter for the given format string.
func NewFormatter(format string) Formatter {
	switch format {
	case "json":
		return &JSONFormatter{}
	case "yaml":
		return &YAMLFormatter{}
	default:
		return &TableFormatter{}
	}
}
