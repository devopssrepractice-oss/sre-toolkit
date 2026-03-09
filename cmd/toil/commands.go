package toil

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/devopssrepractice/sre-toolkit/internal/audit"
	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	"github.com/devopssrepractice/sre-toolkit/internal/integrations/slack"
	"github.com/devopssrepractice/sre-toolkit/internal/storage"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	toilPkg "github.com/devopssrepractice/sre-toolkit/internal/toil"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/devopssrepractice/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	logCategory    string
	logDescription string
	logDuration    string
	logAutomation  string
	logFrequency   string
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Log a toil entry",
	Example: `  sre-toolkit toil log --category deployment --description "Manual deploy" --duration 30m
  sre-toolkit toil log --category monitoring --description "Alert tuning" --duration 1h --automation full --frequency weekly`,
	RunE: runLog,
}

func init() {
	logCmd.Flags().StringVar(&logCategory, "category", "", "toil category (required)")
	logCmd.Flags().StringVar(&logDescription, "description", "", "description of the toil task (required)")
	logCmd.Flags().StringVar(&logDuration, "duration", "", "time spent, e.g., 30m, 1h, 2h30m (required)")
	logCmd.Flags().StringVar(&logAutomation, "automation", "partial", "automation potential: none, partial, full")
	logCmd.Flags().StringVar(&logFrequency, "frequency", "ad-hoc", "task frequency: daily, weekly, monthly, ad-hoc")
	_ = logCmd.MarkFlagRequired("category")
	_ = logCmd.MarkFlagRequired("description")
	_ = logCmd.MarkFlagRequired("duration")
}

func runLog(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermToilWrite); err != nil {
		return err
	}

	// Security: validate description length
	if err := models.ValidateStringLength("description", logDescription, models.MaxDescriptionLength); err != nil {
		return err
	}

	tracker, err := getTracker()
	if err != nil {
		return err
	}

	duration, err := time.ParseDuration(logDuration)
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", logDuration, err)
	}

	// Security: validate automation potential enum instead of blind cast
	automation, err := models.ValidateAutomationPotential(logAutomation)
	if err != nil {
		return err
	}

	// Security: validate frequency enum
	if err := models.ValidateFrequency(logFrequency); err != nil {
		return err
	}

	entry, err := tracker.Log(logCategory, logDescription, duration, automation, logFrequency)
	if err != nil {
		return fmt.Errorf("logging toil: %w", err)
	}

	tui.Logger.Info("Toil logged", "id", entry.ID)
	fmt.Println(tui.DimText.Render(fmt.Sprintf("   Category: %s | Duration: %s | Automation: %s", entry.Category, entry.Duration, entry.AutomationPotential)))

	// Audit log
	if logger, err := getAuditLogger(); err == nil {
		_ = logger.Log(audit.Event{
			Action:   "toil.log",
			Resource: entry.ID,
			Details:  map[string]string{"category": entry.Category},
			Success:  true,
		})
	}

	return nil
}

var reportPeriod string
var reportNotify bool
var reportThreshold string

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate toil report",
	Example: `  sre-toolkit toil report --period weekly
  sre-toolkit toil report --period monthly`,
	RunE: runReport,
}

func init() {
	reportCmd.Flags().StringVar(&reportPeriod, "period", "monthly", "report period: weekly, monthly")
	reportCmd.Flags().BoolVar(&reportNotify, "notify", false, "send Slack notification if toil threshold exceeded")
	reportCmd.Flags().StringVar(&reportThreshold, "threshold", "40h", "toil time threshold for notification (e.g. 40h, 20h)")
}

func runReport(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermToilRead); err != nil {
		return err
	}

	tracker, err := getTracker()
	if err != nil {
		return err
	}

	report, err := tracker.GenerateReport(reportPeriod)
	if err != nil {
		return fmt.Errorf("generating report: %w", err)
	}

	fmt.Println(tui.SectionHeader("📊", fmt.Sprintf("Toil Report — %s (%s to %s)",
		report.Period,
		report.StartDate.Format("2006-01-02"),
		report.EndDate.Format("2006-01-02"),
	)))

	fmt.Println(tui.KeyValue("  Total entries", fmt.Sprintf("%d", report.TotalEntries)))
	fmt.Println(tui.KeyValue("  Total time", report.TotalDuration.String()))
	fmt.Println()

	if len(report.ByCategory) > 0 {
		formatter := output.NewFormatter(cli.GetOutputFormat())

		td := &output.TableData{
			Headers: []string{"CATEGORY", "COUNT", "TOTAL TIME", "AVG TIME"},
		}

		for cat, stats := range report.ByCategory {
			td.Rows = append(td.Rows, []string{
				cat,
				fmt.Sprintf("%d", stats.Count),
				stats.TotalDuration.String(),
				stats.AvgDuration.String(),
			})
		}

		if err := formatter.Format(os.Stdout, td); err != nil {
			return err
		}
	}

	if report.EstimatedSavings > 0 {
		fmt.Println()
		fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("  💰 Estimated annual savings from automation: %s", report.EstimatedSavings)))
	}

	// ASCII bar chart of categories
	if len(report.ByCategory) > 0 {
		fmt.Println(tui.SectionHeader("📈", "Distribution"))
		maxDur := time.Duration(0)
		for _, stats := range report.ByCategory {
			if stats.TotalDuration > maxDur {
				maxDur = stats.TotalDuration
			}
		}
		if maxDur > 0 {
			for cat, stats := range report.ByCategory {
				pct := float64(stats.TotalDuration) / float64(maxDur) * 100
				fmt.Println(tui.ProgressBar(pct, 30, cat))
			}
		}
	}

	// Slack notification on threshold breach
	if reportNotify {
		notifyToilThreshold(report)
	}

	fmt.Print(tui.BrandingFooter())
	return nil
}

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze toil for automation ROI",
	Example: `  sre-toolkit toil analyze
  sre-toolkit toil analyze -o json`,
	RunE: runAnalyze,
}

func runAnalyze(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermToilRead); err != nil {
		return err
	}

	tracker, err := getTracker()
	if err != nil {
		return err
	}

	report, err := tracker.GenerateReport("monthly")
	if err != nil {
		return fmt.Errorf("analyzing toil: %w", err)
	}

	fmt.Println(tui.SectionHeader("🤖", "Automation ROI Analysis"))

	if len(report.TopAutomatable) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No automatable toil entries found. Log entries with --automation full|partial."))
		return nil
	}

	formatter := output.NewFormatter(cli.GetOutputFormat())

	td := &output.TableData{
		Headers: []string{"DESCRIPTION", "CATEGORY", "DURATION", "FREQUENCY", "AUTOMATION"},
	}

	for _, entry := range report.TopAutomatable {
		td.Rows = append(td.Rows, []string{
			entry.Description,
			entry.Category,
			entry.Duration.String(),
			entry.Frequency,
			string(entry.AutomationPotential),
		})
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}

	if report.EstimatedSavings > 0 {
		fmt.Println()
		fmt.Println(tui.StatusHealthy.Render(fmt.Sprintf("  💰 Estimated annual savings: %s", report.EstimatedSavings)))
		fmt.Println(tui.DimText.Render("   (Based on frequency-weighted automation potential)"))
	}

	fmt.Print(tui.BrandingFooter())
	return nil
}

var categoriesCmd = &cobra.Command{
	Use:   "categories",
	Short: "List toil categories",
	Example: `  sre-toolkit toil categories`,
	RunE: runCategories,
}

func runCategories(c *cobra.Command, args []string) error {
	tracker, err := getTracker()
	if err != nil {
		return err
	}

	categories := tracker.Categories()

	fmt.Println(tui.SectionHeader("📂", "Toil Categories"))
	for _, cat := range categories {
		fmt.Println(tui.DimText.Render(fmt.Sprintf("  • %s", cat)))
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

func getTracker() (*toilPkg.Tracker, error) {
	storeType := viper.GetString("storage.type")
	storagePath := viper.GetString("storage.path")
	if storagePath == "" {
		storagePath = "~/.sre-toolkit/data"
	}
	dsn := viper.GetString("storage.postgres.dsn")

	store, err := storage.NewStore(storeType, storagePath, dsn)
	if err != nil {
		return nil, fmt.Errorf("initializing storage: %w", err)
	}

	categories := viper.GetStringSlice("toil.categories")
	return toilPkg.NewTracker(store, categories), nil
}

func getAuditLogger() (*audit.Logger, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return audit.NewLogger(home + "/.sre-toolkit/audit")
}

// getSlackNotifier returns a Slack notifier if configured.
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

// notifyToilThreshold sends a Slack alert if toil exceeds the threshold.
func notifyToilThreshold(report *models.ToilReport) {
	threshold, err := time.ParseDuration(reportThreshold)
	if err != nil {
		tui.Logger.Error("invalid threshold", "value", reportThreshold, "err", err)
		return
	}
	if report.TotalDuration < threshold {
		return
	}

	notifier := getSlackNotifier()
	if notifier == nil {
		tui.Logger.Warn("Slack not configured — cannot send toil notification")
		return
	}

	// Build category summary
	var cats []string
	for cat, stats := range report.ByCategory {
		cats = append(cats, fmt.Sprintf("%s: %s (%d entries)", cat, stats.TotalDuration, stats.Count))
	}

	msg := fmt.Sprintf("⚠️ *Toil Threshold Exceeded*\nPeriod: %s | Total: %s (threshold: %s)\n\nBreakdown:\n%s",
		report.Period, report.TotalDuration, threshold, strings.Join(cats, "\n"))

	if err := notifier.SendMessage(msg); err != nil {
		tui.Logger.Error("Slack notification failed", "err", err)
	} else {
		fmt.Println(tui.StatusHealthy.Render("  Slack notification sent for toil threshold breach"))
	}
}
