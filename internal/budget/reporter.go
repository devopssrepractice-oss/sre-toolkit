package budget

import (
	"math"
	"time"

	"github.com/devopssrepractice-oss/sre-toolkit/internal/slo"
	"github.com/devopssrepractice-oss/sre-toolkit/pkg/models"
)

// Reporter generates error budget reports.
type Reporter struct {
	calculator *slo.Calculator
}

// NewReporter creates a new error budget reporter.
func NewReporter() *Reporter {
	return &Reporter{
		calculator: slo.NewCalculator(),
	}
}

// GenerateReport creates a full error budget report for an SLO.
func (r *Reporter) GenerateReport(
	sloDef models.SLODefinition,
	currentSLI float64,
) (*models.BudgetReport, error) {
	windowDays, err := slo.ParseWindow(sloDef.Window)
	if err != nil {
		return nil, err
	}

	totalMinutes, _ := r.calculator.CalculateErrorBudget(sloDef.Target, windowDays)
	status := r.calculator.CalculateSLOStatus(sloDef, currentSLI)

	consumedMinutes := totalMinutes * (status.BudgetConsumed / 100.0)
	remainingMinutes := totalMinutes - consumedMinutes
	if remainingMinutes < 0 {
		remainingMinutes = 0
	}

	trend := "stable"
	if status.BurnRate > 1.5 {
		trend = "degrading"
	} else if status.BurnRate < 0.5 {
		trend = "improving"
	}

	return &models.BudgetReport{
		Service:         sloDef.Service,
		SLOName:         sloDef.Name,
		Target:          sloDef.Target,
		Window:          sloDef.Window,
		BudgetTotal:     math.Round(totalMinutes*100) / 100,
		BudgetConsumed:  math.Round(consumedMinutes*100) / 100,
		BudgetRemaining: math.Round(remainingMinutes*100) / 100,
		RemainingPct:    status.BudgetRemaining,
		ConsumedPct:     status.BudgetConsumed,
		Trend:           trend,
		GeneratedAt:     time.Now(),
	}, nil
}

// CheckThreshold returns true if the budget consumption exceeds the threshold percentage.
func (r *Reporter) CheckThreshold(report *models.BudgetReport, thresholdPct float64) bool {
	return report.ConsumedPct >= thresholdPct
}
