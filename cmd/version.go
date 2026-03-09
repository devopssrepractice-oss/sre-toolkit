package cmd

import (
	"fmt"
	"runtime"

	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/spf13/cobra"
)

var (
	// Set via ldflags at build time.
	Version   = "dev"
	GitCommit = "none"
	BuildDate = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(tui.TopBanner(Version))
		fmt.Println(tui.KeyValue("  Commit:", "  "+GitCommit))
		fmt.Println(tui.KeyValue("  Built:", "  "+BuildDate))
		fmt.Println(tui.KeyValue("  Go:", "  "+runtime.Version()))
		fmt.Println(tui.KeyValue("  OS/Arch:", "  "+runtime.GOOS+"/"+runtime.GOARCH))
		fmt.Print(tui.BrandingFooter())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
