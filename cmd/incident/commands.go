package incident

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/glamour"
	"github.com/devopssrepractice/sre-toolkit/internal/audit"
	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	incidentPkg "github.com/devopssrepractice/sre-toolkit/internal/incident"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/grafana"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/pagerduty"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/slack"
	"github.com/devopssrepractice/sre-toolkit/internal/storage"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/devopssrepractice/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// compile-time check that models permissions are used
var _ = models.PermIncidentCreate

var (
	createTitle       string
	createDescription string
	createSeverity    string
	createCommander   string
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new incident",
	Example: `  sre-toolkit incident create --severity P1 --title "API Gateway Down"
  sre-toolkit incident create --severity P2 --title "High Latency" --commander "oncall@team.com"`,
	RunE: runCreate,
}

func init() {
	createCmd.Flags().StringVar(&createTitle, "title", "", "incident title (required)")
	createCmd.Flags().StringVar(&createDescription, "description", "", "incident description")
	createCmd.Flags().StringVar(&createSeverity, "severity", "P3", "severity: P1, P2, P3, P4")
	createCmd.Flags().StringVar(&createCommander, "commander", "", "incident commander")
	_ = createCmd.MarkFlagRequired("title")
}

func runCreate(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermIncidentCreate); err != nil {
		return err
	}

	// Security: validate input lengths
	if err := models.ValidateStringLength("title", createTitle, models.MaxTitleLength); err != nil {
		return err
	}
	if err := models.ValidateStringLength("description", createDescription, models.MaxDescriptionLength); err != nil {
		return err
	}
	if err := models.ValidateStringLength("commander", createCommander, models.MaxCommanderLength); err != nil {
		return err
	}

	store, err := getStore()
	if err != nil {
		return err
	}

	// Security: validate severity enum instead of blind cast
	severity, err := models.ValidateSeverity(createSeverity)
	if err != nil {
		return err
	}

	mgr := incidentPkg.NewManager(store)
	inc, err := mgr.Create(createTitle, createDescription, severity, createCommander)
	if err != nil {
		return fmt.Errorf("creating incident: %w", err)
	}

	// Audit log
	if logger, err := getAuditLogger(); err == nil {
		_ = logger.Log(audit.Event{
			Action:   "incident.create",
			Resource: inc.ID,
			Details:  map[string]string{"severity": string(inc.Severity), "title": inc.Title},
			Success:  true,
		})
	}

	// Auto-notify via Slack if configured
	if notifier := getSlackNotifier(); notifier != nil {
		if err := notifier.NotifyIncidentCreated(inc); err != nil {
			if cli.IsVerbose() {
				tui.Logger.Error("Slack notification failed", "err", err)
			}
		}
	}
	// Grafana annotation
	annotateIncidentEvent(inc, "created")
	fmt.Println(tui.SectionHeader("🚨", "Incident Created"))
	fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("  Incident: %s", inc.ID)))
	fmt.Println()

	formatter := output.NewFormatter(cli.GetOutputFormat())
	td := &output.TableData{
		Headers: []string{"ID", "TITLE", "SEVERITY", "STATUS", "COMMANDER"},
		Rows: [][]string{
			{inc.ID, inc.Title, string(inc.Severity), string(inc.Status), inc.Commander},
		},
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

var (
	updateID     string
	updateStatus string
	updateNote   string
	updateAuthor string
)

var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an incident status",
	Example: `  sre-toolkit incident update inc-abc123 --status investigating --note "Checking logs"
  sre-toolkit incident update inc-abc123 --status mitigated`,
	Args: cobra.ExactArgs(1),
	RunE: runUpdate,
}

func init() {
	updateCmd.Flags().StringVar(&updateStatus, "status", "", "new status: investigating, mitigated, resolved")
	updateCmd.Flags().StringVar(&updateNote, "note", "", "update note")
	updateCmd.Flags().StringVar(&updateAuthor, "author", "", "update author")
	_ = updateCmd.MarkFlagRequired("status")
}

func runUpdate(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermIncidentUpdate); err != nil {
		return err
	}

	// Security: validate note length
	if err := models.ValidateStringLength("note", updateNote, models.MaxNoteLength); err != nil {
		return err
	}

	store, err := getStore()
	if err != nil {
		return err
	}

	// Security: validate status enum instead of blind cast
	status, err := models.ValidateIncidentStatus(updateStatus)
	if err != nil {
		return err
	}

	mgr := incidentPkg.NewManager(store)
	inc, err := mgr.UpdateStatus(args[0], status, updateNote, updateAuthor)
	if err != nil {
		return fmt.Errorf("updating incident: %w", err)
	}

	// Audit log
	if logger, err := getAuditLogger(); err == nil {
		_ = logger.Log(audit.Event{
			Action:   "incident.update",
			Resource: inc.ID,
			Details:  map[string]string{"status": string(inc.Status)},
			Success:  true,
		})
	}

	// Auto-notify via Slack if configured
	if notifier := getSlackNotifier(); notifier != nil {
		if err := notifier.NotifyIncidentUpdate(inc); err != nil {
			if cli.IsVerbose() {
				tui.Logger.Error("Slack notification failed", "err", err)
			}
		}
	}
	// Grafana annotation
	annotateIncidentEvent(inc, "updated")
	fmt.Println(tui.SectionHeader("🔄", "Incident Updated"))
	fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("  ✅ Incident %s updated to %s", inc.ID, inc.Status)))
	fmt.Print(tui.BrandingFooter())
	return nil
}

var resolveNote string

var resolveCmd = &cobra.Command{
	Use:   "resolve <id>",
	Short: "Resolve an incident",
	Example: `  sre-toolkit incident resolve inc-abc123 --note "Root cause: bad deploy"
  sre-toolkit incident resolve inc-abc123`,
	Args: cobra.ExactArgs(1),
	RunE: runResolve,
}

func init() {
	resolveCmd.Flags().StringVar(&resolveNote, "note", "", "resolution note")
}

func runResolve(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermIncidentResolve); err != nil {
		return err
	}

	store, err := getStore()
	if err != nil {
		return err
	}

	mgr := incidentPkg.NewManager(store)
	inc, err := mgr.Resolve(args[0], resolveNote, "")
	if err != nil {
		return fmt.Errorf("resolving incident: %w", err)
	}

	// Audit log
	if logger, err := getAuditLogger(); err == nil {
		_ = logger.Log(audit.Event{
			Action:   "incident.resolve",
			Resource: inc.ID,
			Success:  true,
		})
	}

	// Auto-notify via Slack if configured
	if notifier := getSlackNotifier(); notifier != nil {
		if err := notifier.NotifyIncidentUpdate(inc); err != nil {
			if cli.IsVerbose() {
				tui.Logger.Error("Slack notification failed", "err", err)
			}
		}
	}
	// Grafana annotation — close the incident annotation range
	annotateIncidentEvent(inc, "resolved")

	// Auto-resolve PagerDuty alert
	autoResolvePagerDuty(inc.ID)
	fmt.Println(tui.SectionHeader("✅", "Incident Resolved"))
	fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("  Incident %s resolved", inc.ID)))
	fmt.Print(tui.BrandingFooter())
	return nil
}

var listStatusFilter string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List incidents",
	Example: `  sre-toolkit incident list
  sre-toolkit incident list --status open`,
	RunE: runListIncidents,
}

func init() {
	listCmd.Flags().StringVar(&listStatusFilter, "status", "", "filter by status: open, investigating, mitigated, resolved")
}

func runListIncidents(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermIncidentView); err != nil {
		return err
	}

	store, err := getStore()
	if err != nil {
		return err
	}

	mgr := incidentPkg.NewManager(store)
	incidents, err := mgr.List(listStatusFilter)
	if err != nil {
		return fmt.Errorf("listing incidents: %w", err)
	}

	if len(incidents) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No incidents found."))
		return nil
	}

	fmt.Println(tui.SectionHeader("📋", "Incidents"))

	formatter := output.NewFormatter(cli.GetOutputFormat())

	td := &output.TableData{
		Headers: []string{"ID", "TITLE", "SEVERITY", "STATUS", "COMMANDER", "CREATED"},
		Rows:    make([][]string, len(incidents)),
	}

	for i, inc := range incidents {
		td.Rows[i] = []string{
			inc.ID,
			inc.Title,
			string(inc.Severity),
			string(inc.Status),
			inc.Commander,
			inc.CreatedAt.Format("2006-01-02 15:04"),
		}
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

var timelineCmd = &cobra.Command{
	Use:   "timeline <id>",
	Short: "Show incident timeline",
	Example: `  sre-toolkit incident timeline inc-abc123`,
	Args: cobra.ExactArgs(1),
	RunE: runTimeline,
}

func runTimeline(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermIncidentView); err != nil {
		return err
	}

	store, err := getStore()
	if err != nil {
		return err
	}

	mgr := incidentPkg.NewManager(store)
	inc, err := mgr.Get(args[0])
	if err != nil {
		return fmt.Errorf("loading incident: %w", err)
	}

	fmt.Println(tui.SectionHeader("📋", fmt.Sprintf("Timeline: %s — %s", inc.ID, inc.Title)))
	fmt.Printf("   Severity: %s | Status: %s\n\n",
		tui.SeverityStyle(string(inc.Severity)).Render(string(inc.Severity)),
		tui.StatusIcon(string(inc.Status)))

	for _, event := range inc.Timeline {
		icon := "  "
		switch event.Type {
		case "status_change":
			icon = "🔄"
		case "note":
			icon = "📝"
		case "action":
			icon = "⚡"
		}

		fmt.Println(tui.TimelineEntry(icon, event.Timestamp.Format("15:04:05"), event.Description, event.Author))
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

var postmortemCmd = &cobra.Command{
	Use:   "postmortem <id>",
	Short: "Generate a post-incident review template",
	Example: `  sre-toolkit incident postmortem inc-abc123
  sre-toolkit incident postmortem inc-abc123 -o json`,
	Args: cobra.ExactArgs(1),
	RunE: runPostmortem,
}

func runPostmortem(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermIncidentView); err != nil {
		return err
	}

	store, err := getStore()
	if err != nil {
		return err
	}

	mgr := incidentPkg.NewManager(store)
	pm, err := mgr.GeneratePostmortem(args[0])
	if err != nil {
		return fmt.Errorf("generating postmortem: %w", err)
	}

	markdown := incidentPkg.PostmortemToMarkdown(pm)

	// Render markdown with glamour for beautiful terminal output
	renderer, err := glamour.NewTermRenderer(glamour.WithAutoStyle())
	if err != nil {
		// Fallback to plain text
		fmt.Print(markdown)
		return nil
	}
	rendered, err := renderer.Render(markdown)
	if err != nil {
		fmt.Print(markdown)
		return nil
	}
	fmt.Print(rendered)

	return nil
}

func getStore() (storage.Store, error) {
	storeType := viper.GetString("storage.type")
	storagePath := viper.GetString("storage.path")
	if storagePath == "" {
		storagePath = "~/.sre-toolkit/data"
	}
	dsn := viper.GetString("storage.postgres.dsn")

	return storage.NewStore(storeType, storagePath, dsn)
}

// getAuditLogger returns an audit logger, or nil if unavailable.
func getAuditLogger() (*audit.Logger, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return audit.NewLogger(home + "/.sre-toolkit/audit")
}

// getSlackNotifier returns a Slack notifier if configured, or nil.
func getSlackNotifier() *slack.Notifier {
	webhookURL := viper.GetString("integrations.slack.webhook_url")
	if webhookURL == "" {
		return nil
	}
	channel := viper.GetString("integrations.slack.default_channel")
	notifier, err := slack.NewNotifier(webhookURL, channel)
	if err != nil {
		return nil
	}
	return notifier
}

// getGrafanaClient returns a Grafana client if configured, or nil.
func getGrafanaClient() *grafana.Client {
	url := viper.GetString("integrations.grafana.url")
	if url == "" {
		return nil
	}
	token := viper.GetString("integrations.grafana.token")
	if token == "" {
		token = viper.GetString("integrations.grafana.api_key")
	}
	return grafana.NewClient(url, token)
}

// annotateIncidentEvent sends a Grafana annotation for an incident lifecycle event.
func annotateIncidentEvent(inc *models.Incident, action string) {
	client := getGrafanaClient()
	if client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var endTime *time.Time
	if inc.ResolvedAt != nil {
		endTime = inc.ResolvedAt
	}

	if err := client.AnnotateIncident(ctx, inc.ID, inc.Title, string(inc.Severity), inc.CreatedAt, endTime); err != nil {
		if cli.IsVerbose() {
			tui.Logger.Error("Grafana annotation failed", "err", err)
		}
	}
}

// autoResolvePagerDuty resolves a PagerDuty alert using the incident ID as dedup key.
func autoResolvePagerDuty(incidentID string) {
	pdKey := viper.GetString("integrations.pagerduty.routing_key")
	if pdKey == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pdClient := pagerduty.NewClient(pdKey)
	if _, err := pdClient.Resolve(ctx, incidentID); err != nil {
		if cli.IsVerbose() {
			tui.Logger.Error("PagerDuty resolve failed", "err", err)
		}
	}
}
