package cloud

import (
	"fmt"
	"os"

	"github.com/devopssrepractice-oss/sre-toolkit/internal/cli"
	awscloud "github.com/devopssrepractice-oss/sre-toolkit/internal/cloud/aws"
	"github.com/devopssrepractice-oss/sre-toolkit/internal/tui"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/output"
	"github.com/spf13/cobra"
)

var servicesCmd = &cobra.Command{
	Use:   "services",
	Short: "List supported AWS services and their tracked quotas",
	Example: `  # List all supported services
  sre-toolkit cloud services`,
	RunE: runServices,
}

func runServices(cmd *cobra.Command, args []string) error {
	if err := cli.RequirePermission(models.PermCloudRead); err != nil {
		return err
	}

	fmt.Println(tui.SectionHeader("📋", "Supported AWS Services"))

	services := awscloud.DefaultServices()
	formatter := output.NewFormatter(cli.GetOutputFormat())

	td := &output.TableData{
		Headers: []string{"SERVICE", "CODE", "TRACKED QUOTAS"},
	}

	for _, svc := range services {
		td.Rows = append(td.Rows, []string{
			svc.ServiceName,
			svc.ServiceCode,
			fmt.Sprintf("%d", len(svc.QuotaCodes)),
		})
	}

	return formatter.Format(os.Stdout, td)
}
