package incident

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	incidentPkg "github.com/devopssrepractice/sre-toolkit/internal/incident"
	"github.com/devopssrepractice/sre-toolkit/internal/storage"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var viewCmd = &cobra.Command{
	Use:   "view",
	Short: "Launch interactive incident viewer",
	Long:  "Open an interactive terminal UI to browse incidents, view details, and inspect timelines.",
	RunE:  runView,
}

func init() {
	Cmd.AddCommand(viewCmd)
}

func runView(c *cobra.Command, args []string) error {
	storagePath := viper.GetString("storage.path")
	if storagePath == "" {
		storagePath = "~/.sre-toolkit/data"
	}

	store, err := storage.NewFileStore(storagePath)
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}

	mgr := incidentPkg.NewManager(store)
	incidents, err := mgr.List("")
	if err != nil {
		return fmt.Errorf("listing incidents: %w", err)
	}

	if len(incidents) == 0 {
		fmt.Println(tui.StatusMuted.Render("  No incidents found. Create one with: sre-toolkit incident create --title \"...\" --severity P1"))
		return nil
	}

	var rows []tui.IncidentRow
	for _, inc := range incidents {
		var timelineEvents []tui.TimelineEvent
		for _, event := range inc.Timeline {
			timelineEvents = append(timelineEvents, tui.TimelineEvent{
				Timestamp:   event.Timestamp.Format("15:04:05"),
				Type:        event.Type,
				Description: event.Description,
				Author:      event.Author,
			})
		}

		rows = append(rows, tui.IncidentRow{
			ID:        inc.ID,
			Title:     inc.Title,
			Severity:  string(inc.Severity),
			Status:    string(inc.Status),
			Commander: inc.Commander,
			Created:   inc.CreatedAt.Format("2006-01-02 15:04"),
			Timeline:  timelineEvents,
		})
	}

	p := tea.NewProgram(tui.NewIncidentViewer(rows), tea.WithAltScreen())
	_, err = p.Run()
	return err
}
