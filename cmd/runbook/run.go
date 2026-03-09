package runbook

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/devopssrepractice/sre-toolkit/internal/audit"
	"github.com/devopssrepractice/sre-toolkit/internal/cli"
	"github.com/devopssrepractice/sre-toolkit/internal/tui"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	rbEngine "github.com/devopssrepractice/sre-toolkit/internal/runbook"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	runDryRun      bool
	runAllowShell  bool
	runSandbox     bool
	runSandboxImg  string
	runParams      []string
)

var runCmd = &cobra.Command{
	Use:   "run <name>",
	Short: "Execute a runbook",
	Long:  "Execute a runbook from the runbooks directory with optional dry-run mode.",
	Example: `  sre-toolkit runbook run restart-service --dry-run
  sre-toolkit runbook run restart-service --allow-shell --param deployment=api
  sre-toolkit runbook run scale-deployment --param namespace=prod --param replicas=5`,
	Args: cobra.ExactArgs(1),
	RunE: runRunbook,
}

func init() {
	runCmd.Flags().BoolVar(&runDryRun, "dry-run", false, "preview execution plan without running")
	runCmd.Flags().BoolVar(&runAllowShell, "allow-shell", false, "enable shell command execution")
	runCmd.Flags().BoolVar(&runSandbox, "sandbox", false, "run shell steps in a Docker container for isolation")
	runCmd.Flags().StringVar(&runSandboxImg, "sandbox-image", "alpine:latest", "Docker image for sandbox execution")
	runCmd.Flags().StringSliceVar(&runParams, "param", nil, "runbook parameters as key=value pairs")
}

func runRunbook(c *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermRunbookExecute); err != nil {
		return err
	}

	name := args[0]

	// Security: validate runbook name to prevent path traversal.
	if strings.Contains(name, "..") || strings.ContainsAny(name, "/\\") {
		return fmt.Errorf("invalid runbook name %q: must not contain path separators or '..'", name)
	}

	defsDir := viper.GetString("runbook.definitions_dir")
	if defsDir == "" {
		defsDir = "./runbooks"
	}

	allowShell := runAllowShell || viper.GetBool("runbook.allow_shell")

	// Find the runbook file — resolve and verify path stays within defsDir.
	absDefsDir, err := filepath.Abs(defsDir)
	if err != nil {
		return fmt.Errorf("resolving runbook directory: %w", err)
	}

	path := filepath.Join(absDefsDir, name+".yaml")
	cleanPath := filepath.Clean(path)
	if !strings.HasPrefix(cleanPath, absDefsDir+string(filepath.Separator)) && cleanPath != absDefsDir {
		return fmt.Errorf("security: runbook path escapes definitions directory")
	}

	rb, err := rbEngine.LoadRunbook(cleanPath)
	if err != nil {
		// Try .yml extension
		path = filepath.Join(absDefsDir, name+".yml")
		cleanPath = filepath.Clean(path)
		if !strings.HasPrefix(cleanPath, absDefsDir+string(filepath.Separator)) {
			return fmt.Errorf("security: runbook path escapes definitions directory")
		}
		rb, err = rbEngine.LoadRunbook(cleanPath)
		if err != nil {
			return fmt.Errorf("runbook %q not found in %s", name, defsDir)
		}
	}

	// Parse parameters
	params := make(map[string]string)
	for _, p := range runParams {
		for i := range p {
			if p[i] == '=' {
				params[p[:i]] = p[i+1:]
				break
			}
		}
	}

	// Fill defaults from runbook params
	for _, param := range rb.Params {
		if _, ok := params[param.Name]; !ok && param.Default != "" {
			params[param.Name] = param.Default
		}
	}

	engine := rbEngine.NewEngine(allowShell, runDryRun)
	if runSandbox {
		engine.WithSandbox(runSandboxImg)
	}
	engine.SetParams(params)

	if runDryRun {
		fmt.Println(tui.StatusWarning.Render("🔍 DRY RUN MODE — no commands will be executed"))
	}

	fmt.Println(tui.SectionHeader("📋", fmt.Sprintf("Runbook: %s", rb.Name)))
	if rb.Description != "" {
		fmt.Printf("   %s\n", tui.Description.Render(rb.Description))
	}
	fmt.Println(tui.DimText.Render(fmt.Sprintf("   Steps: %d | Rollback steps: %d", len(rb.Steps), len(rb.Rollback))))

	_, err = engine.Execute(context.Background(), rb)

	// Audit log
	if logger, logErr := getAuditLogger(); logErr == nil {
		success := err == nil
		_ = logger.Log(audit.Event{
			Action:   "runbook.execute",
			Resource: name,
			Details:  map[string]string{"dry_run": fmt.Sprintf("%t", runDryRun), "allow_shell": fmt.Sprintf("%t", allowShell)},
			Success:  success,
		})
	}

	if err == nil {
		fmt.Print(tui.BrandingFooter())
	}
	return err
}

func getAuditLogger() (*audit.Logger, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return audit.NewLogger(home + "/.sre-toolkit/audit")
}
