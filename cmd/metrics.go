package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
)

var (
	metricsFormat string
)

var metricsCmd = &cobra.Command{
	Use:   "metrics",
	Short: "Show self-observability metrics for the SRE toolkit",
	Long: `Export operational metrics about the toolkit's own usage in Prometheus
exposition format or as a table. Tracks incidents, runbook executions, toil entries, etc.`,
	Example: `  sre-toolkit metrics
  sre-toolkit metrics --format prometheus`,
	RunE: runMetrics,
}

func init() {
	metricsCmd.Flags().StringVar(&metricsFormat, "format", "", "output format: prometheus, table (default: table)")
}

type toolkitMetrics struct {
	IncidentsTotal    int `json:"incidents_total"`
	IncidentsOpen     int `json:"incidents_open"`
	IncidentsResolved int `json:"incidents_resolved"`
	RunbookExecs      int `json:"runbook_executions_total"`
	ToilEntries       int `json:"toil_entries_total"`
	SLODefinitions    int `json:"slo_definitions_total"`
	AuditEvents       int `json:"audit_events_total"`
}

func runMetrics(cmd *cobra.Command, args []string) error {
	metrics, err := gatherMetrics()
	if err != nil {
		return err
	}

	format := metricsFormat
	if format == "" {
		format = cli.GetOutputFormat()
	}

	if format == "prometheus" {
		printPrometheusMetrics(metrics)
		return nil
	}

	fmt.Println(tui.SectionHeader("📊", "Self-Observability Metrics"))

	formatter := output.NewFormatter(format)
	td := &output.TableData{
		Headers: []string{"METRIC", "VALUE"},
		Rows: [][]string{
			{"sre_toolkit_incidents_total", fmt.Sprintf("%d", metrics.IncidentsTotal)},
			{"sre_toolkit_incidents_open", fmt.Sprintf("%d", metrics.IncidentsOpen)},
			{"sre_toolkit_incidents_resolved", fmt.Sprintf("%d", metrics.IncidentsResolved)},
			{"sre_toolkit_runbook_executions_total", fmt.Sprintf("%d", metrics.RunbookExecs)},
			{"sre_toolkit_toil_entries_total", fmt.Sprintf("%d", metrics.ToilEntries)},
			{"sre_toolkit_slo_definitions_total", fmt.Sprintf("%d", metrics.SLODefinitions)},
			{"sre_toolkit_audit_events_total", fmt.Sprintf("%d", metrics.AuditEvents)},
		},
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

func printPrometheusMetrics(m *toolkitMetrics) {
	ts := time.Now().UnixMilli()
	fmt.Printf("# HELP sre_toolkit_incidents_total Total number of incidents tracked\n")
	fmt.Printf("# TYPE sre_toolkit_incidents_total gauge\n")
	fmt.Printf("sre_toolkit_incidents_total %d %d\n", m.IncidentsTotal, ts)

	fmt.Printf("# HELP sre_toolkit_incidents_open Number of open incidents\n")
	fmt.Printf("# TYPE sre_toolkit_incidents_open gauge\n")
	fmt.Printf("sre_toolkit_incidents_open %d %d\n", m.IncidentsOpen, ts)

	fmt.Printf("# HELP sre_toolkit_incidents_resolved Number of resolved incidents\n")
	fmt.Printf("# TYPE sre_toolkit_incidents_resolved gauge\n")
	fmt.Printf("sre_toolkit_incidents_resolved %d %d\n", m.IncidentsResolved, ts)

	fmt.Printf("# HELP sre_toolkit_runbook_executions_total Total runbook executions\n")
	fmt.Printf("# TYPE sre_toolkit_runbook_executions_total gauge\n")
	fmt.Printf("sre_toolkit_runbook_executions_total %d %d\n", m.RunbookExecs, ts)

	fmt.Printf("# HELP sre_toolkit_toil_entries_total Total toil log entries\n")
	fmt.Printf("# TYPE sre_toolkit_toil_entries_total gauge\n")
	fmt.Printf("sre_toolkit_toil_entries_total %d %d\n", m.ToilEntries, ts)

	fmt.Printf("# HELP sre_toolkit_slo_definitions_total Number of SLO definitions\n")
	fmt.Printf("# TYPE sre_toolkit_slo_definitions_total gauge\n")
	fmt.Printf("sre_toolkit_slo_definitions_total %d %d\n", m.SLODefinitions, ts)

	fmt.Printf("# HELP sre_toolkit_audit_events_total Total audit log events\n")
	fmt.Printf("# TYPE sre_toolkit_audit_events_total gauge\n")
	fmt.Printf("sre_toolkit_audit_events_total %d %d\n", m.AuditEvents, ts)
}

func gatherMetrics() (*toolkitMetrics, error) {
	m := &toolkitMetrics{}

	home, err := os.UserHomeDir()
	if err != nil {
		return m, nil
	}

	dataDir := filepath.Join(home, ".sre-toolkit", "data")

	// Count incidents
	m.IncidentsTotal, m.IncidentsOpen, m.IncidentsResolved = countIncidents(filepath.Join(dataDir, "incidents"))

	// Count toil entries
	m.ToilEntries = countFiles(filepath.Join(dataDir, "toil"))

	// Count runbook executions (tracked in audit log)
	m.RunbookExecs = countAuditAction(filepath.Join(home, ".sre-toolkit", "audit"), "runbook.execute")

	// Count SLO definitions
	m.SLODefinitions = countYAMLFiles("slos")

	// Count audit events
	m.AuditEvents = countAuditLines(filepath.Join(home, ".sre-toolkit", "audit"))

	return m, nil
}

func countIncidents(dir string) (total, open, resolved int) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, 0, 0
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		total++
		data, err := os.ReadFile(filepath.Join(dir, e.Name())) // #nosec G304 -- reading from internal data directory
		if err != nil {
			continue
		}
		var inc struct {
			Status string `json:"status"`
		}
		if json.Unmarshal(data, &inc) == nil {
			switch inc.Status {
			case "open", "investigating":
				open++
			case "resolved":
				resolved++
			}
		}
	}
	return
}

func countFiles(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() {
			count++
		}
	}
	return count
}

func countYAMLFiles(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if !e.IsDir() && (ext == ".yaml" || ext == ".yml") {
			count++
		}
	}
	return count
}

func countAuditLines(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name())) // #nosec G304 -- reading from internal data directory
		if err != nil {
			continue
		}
		for _, b := range data {
			if b == '\n' {
				count++
			}
		}
	}
	return count
}

// countAuditAction counts occurrences of a specific action in audit log files.
func countAuditAction(dir, action string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		f, err := os.Open(filepath.Join(dir, e.Name())) // #nosec G304 -- reading from internal data directory
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			if strings.Contains(scanner.Text(), action) {
				count++
			}
		}
		_ = f.Close()
	}
	return count
}
