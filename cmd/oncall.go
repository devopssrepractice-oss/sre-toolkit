package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/devopssrepractice-oss/sre-toolkit/internal/cli"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/integrations/pagerduty"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/tui"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	oncallTeam string
	oncallWeek int
)

// OnCallSchedule defines a team's on-call rotation.
type OnCallSchedule struct {
	Team     string        `yaml:"team" json:"team"`
	Timezone string        `yaml:"timezone" json:"timezone"`
	Rotation []OnCallShift `yaml:"rotation" json:"rotation"`
}

// OnCallShift defines a single on-call shift.
type OnCallShift struct {
	Name     string `yaml:"name" json:"name"`
	Email    string `yaml:"email" json:"email"`
	Start    string `yaml:"start" json:"start"` // "Monday 09:00"
	End      string `yaml:"end" json:"end"`     // "Monday 09:00" (next week)
	Role     string `yaml:"role" json:"role"`    // primary, secondary
}

var oncallCmd = &cobra.Command{
	Use:   "oncall",
	Short: "View on-call schedules and current rotation",
	Long: `View the current on-call rotation for your team. Schedules are
defined in the config file under 'oncall.schedules'.`,
	Example: `  sre-toolkit oncall
  sre-toolkit oncall --team platform
  sre-toolkit oncall --week 2`,
	RunE: runOncall,
}

func init() {
	oncallCmd.Flags().StringVar(&oncallTeam, "team", "", "filter by team name")
	oncallCmd.Flags().IntVar(&oncallWeek, "week", 0, "show schedule for N weeks from now (0=current)")
}

func runOncall(cmd *cobra.Command, args []string) error {
	// Try PagerDuty on-call API first
	if pdSchedules := fetchPagerDutyOnCall(); len(pdSchedules) > 0 {
		return displayOnCallTable(pdSchedules)
	}

	// Fall back to local config/file
	schedules, err := loadOnCallSchedules()
	if err != nil {
		return err
	}

	if len(schedules) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No on-call schedules configured."))
		fmt.Println(tui.StatusMuted.Render("  Configure under 'oncall.schedules' in .sre-toolkit.yaml"))
		fmt.Println(tui.StatusMuted.Render("  Or set 'integrations.pagerduty.api_token' for PagerDuty sync"))
		return nil
	}

	return displayConfigOnCall(schedules)
}

// displayConfigOnCall renders on-call from local config.
func displayConfigOnCall(schedules []OnCallSchedule) error {
	fmt.Println(tui.SectionHeader("📟", "On-Call Schedule"))

	now := time.Now().AddDate(0, 0, oncallWeek*7)
	if oncallWeek != 0 {
		fmt.Println(tui.DimText.Render(fmt.Sprintf("  Showing schedule for week of %s", now.Format("2006-01-02"))))
		fmt.Println()
	}

	formatter := output.NewFormatter(cli.GetOutputFormat())

	td := &output.TableData{
		Headers: []string{"TEAM", "ROLE", "ON-CALL", "EMAIL", "SHIFT"},
	}

	for _, schedule := range schedules {
		if oncallTeam != "" && schedule.Team != oncallTeam {
			continue
		}

		for _, shift := range schedule.Rotation {
			td.Rows = append(td.Rows, []string{
				schedule.Team,
				shift.Role,
				shift.Name,
				shift.Email,
				fmt.Sprintf("%s → %s", shift.Start, shift.End),
			})
		}
	}

	if len(td.Rows) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No schedules found for the given criteria."))
		return nil
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

// displayOnCallTable renders on-call from PagerDuty data.
func displayOnCallTable(oncalls []pagerduty.OnCall) error {
	fmt.Println(tui.SectionHeader("📟", "On-Call Schedule (PagerDuty)"))

	formatter := output.NewFormatter(cli.GetOutputFormat())

	td := &output.TableData{
		Headers: []string{"POLICY", "LEVEL", "SCHEDULE", "ON-CALL", "EMAIL", "UNTIL"},
	}

	for _, oc := range oncalls {
		td.Rows = append(td.Rows, []string{
			oc.EscalationPolicy.Summary,
			fmt.Sprintf("L%d", oc.EscalationLevel),
			oc.Schedule.Summary,
			oc.User.Name,
			oc.User.Email,
			oc.End,
		})
	}

	if err := formatter.Format(os.Stdout, td); err != nil {
		return err
	}
	fmt.Print(tui.BrandingFooter())
	return nil
}

// fetchPagerDutyOnCall queries PagerDuty for current on-call entries.
func fetchPagerDutyOnCall() []pagerduty.OnCall {
	routingKey := viper.GetString("integrations.pagerduty.routing_key")
	apiToken := viper.GetString("integrations.pagerduty.api_token")
	if apiToken == "" {
		return nil
	}

	client := pagerduty.NewClient(routingKey).WithAPIToken(apiToken)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	oncalls, err := client.GetOnCalls(ctx)
	if err != nil {
		if cli.IsVerbose() {
			tui.Logger.Debug("PagerDuty on-call query failed", "err", err)
		}
		return nil
	}
	return oncalls
}

func loadOnCallSchedules() ([]OnCallSchedule, error) {
	// First try config file oncall.schedules
	var schedules []OnCallSchedule
	if err := viper.UnmarshalKey("oncall.schedules", &schedules); err == nil && len(schedules) > 0 {
		return schedules, nil
	}

	// Then try a dedicated schedules file
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, nil
	}

	schedulePath := filepath.Join(home, ".sre-toolkit", "oncall.json")
	data, err := os.ReadFile(schedulePath) // #nosec G304 -- fixed path under user home directory
	if err != nil {
		return nil, nil // no file is fine
	}

	if err := json.Unmarshal(data, &schedules); err != nil {
		return nil, fmt.Errorf("parsing oncall schedule: %w", err)
	}

	return schedules, nil
}
