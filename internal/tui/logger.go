package tui

import (
	"os"

	"github.com/charmbracelet/log"
)

// Logger is the global styled logger for the SRE Toolkit.
var Logger *log.Logger

func init() {
	Logger = log.NewWithOptions(os.Stderr, log.Options{
		ReportTimestamp: false,
		Prefix:          "sre-toolkit",
	})
	Logger.SetStyles(customLogStyles())
}

// SetVerbose enables debug-level logging.
func SetVerbose(v bool) {
	if v {
		Logger.SetLevel(log.DebugLevel)
	} else {
		Logger.SetLevel(log.InfoLevel)
	}
}

func customLogStyles() *log.Styles {
	styles := log.DefaultStyles()

	styles.Levels[log.DebugLevel] = styles.Levels[log.DebugLevel].
		Foreground(Gray)

	styles.Levels[log.InfoLevel] = styles.Levels[log.InfoLevel].
		Foreground(Secondary).
		Bold(true)

	styles.Levels[log.WarnLevel] = styles.Levels[log.WarnLevel].
		Foreground(Yellow).
		Bold(true)

	styles.Levels[log.ErrorLevel] = styles.Levels[log.ErrorLevel].
		Foreground(Red).
		Bold(true)

	styles.Levels[log.FatalLevel] = styles.Levels[log.FatalLevel].
		Foreground(Red).
		Bold(true)

	return styles
}
