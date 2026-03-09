package slo

import (
	"fmt"
	"math"
	"time"

	"github.com/devopssrepractice/sre-toolkit/pkg/models"
)

// Calculator performs SLO calculations.
type Calculator struct{}

// NewCalculator creates a new SLO calculator.
func NewCalculator() *Calculator {
	return &Calculator{}
}

// CalculateErrorBudget computes the error budget for an SLO.
// target is the SLO target percentage (e.g., 99.9).
// windowDays is the evaluation window in days.
func (c *Calculator) CalculateErrorBudget(target float64, windowDays int) (totalMinutes float64, budgetPercent float64) {
	budgetPercent = 100.0 - target
	totalMinutes = float64(windowDays) * 24 * 60 * (budgetPercent / 100.0)
	return totalMinutes, budgetPercent
}

// CalculateBurnRate computes the burn rate given the current error rate and SLO target.
// errorRate is the observed error rate (e.g., 0.002 for 0.2%).
// target is the SLO target as a fraction (e.g., 0.999 for 99.9%).
// A burn rate of 1.0 means the error budget is being consumed at exactly the expected rate.
// >1.0 means faster consumption; <1.0 means slower.
func (c *Calculator) CalculateBurnRate(errorRate, target float64) float64 {
	budget := 1.0 - target
	if budget == 0 {
		return math.Inf(1)
	}
	return errorRate / budget
}

// CalculateMultiWindowBurnRate computes burn rates across multiple time windows.
func (c *Calculator) CalculateMultiWindowBurnRate(
	slo models.SLODefinition,
	errorRates map[string]float64, // window -> error rate
) *models.BurnRateResult {
	target := slo.Target / 100.0 // Convert from percentage

	windows := []struct {
		name     string
		duration string
		critical float64 // burn rate threshold for critical
		warning  float64 // burn rate threshold for warning
	}{
		{"1h", "1 hour", 14.4, 7.2},
		{"6h", "6 hours", 6.0, 3.0},
		{"1d", "1 day", 3.0, 1.5},
		{"3d", "3 days", 1.0, 0.5},
		{"30d", "30 days", 1.0, 0.5},
	}

	result := &models.BurnRateResult{
		Service:     slo.Service,
		SLOName:     slo.Name,
		Target:      slo.Target,
		EvaluatedAt: time.Now(),
	}

	alertFiring := false
	for _, w := range windows {
		errRate, ok := errorRates[w.name]
		if !ok {
			continue
		}

		burnRate := c.CalculateBurnRate(errRate, target)

		severity := "ok"
		if burnRate >= w.critical {
			severity = "critical"
			alertFiring = true
		} else if burnRate >= w.warning {
			severity = "warning"
			alertFiring = true
		}

		result.Windows = append(result.Windows, models.WindowBurnRate{
			Window:    w.name,
			Duration:  w.duration,
			BurnRate:  math.Round(burnRate*100) / 100,
			ErrorRate: errRate,
			Severity:  severity,
		})
	}

	result.AlertFiring = alertFiring
	return result
}

// CalculateSLOStatus computes the full status of an SLO.
func (c *Calculator) CalculateSLOStatus(
	slo models.SLODefinition,
	currentSLI float64, // Current SLI value as percentage (e.g., 99.95)
) *models.SLOStatus {
	target := slo.Target
	budgetTotal := 100.0 - target
	consumed := target - currentSLI
	if consumed < 0 {
		consumed = 0
	}

	var budgetRemaining, budgetConsumedPct float64
	if budgetTotal > 0 {
		budgetConsumedPct = (consumed / budgetTotal) * 100.0
		budgetRemaining = 100.0 - budgetConsumedPct
		if budgetRemaining < 0 {
			budgetRemaining = 0
		}
	}

	burnRate := c.CalculateBurnRate((100.0-currentSLI)/100.0, target/100.0)

	return &models.SLOStatus{
		Definition:      slo,
		CurrentValue:    currentSLI,
		TargetValue:     target,
		BudgetTotal:     budgetTotal,
		BudgetRemaining: math.Round(budgetRemaining*100) / 100,
		BudgetConsumed:  math.Round(budgetConsumedPct*100) / 100,
		BurnRate:        math.Round(burnRate*100) / 100,
		IsHealthy:       currentSLI >= target,
		EvaluatedAt:     time.Now(),
	}
}

// ParseWindow converts a window string (e.g., "30d") to days.
func ParseWindow(window string) (int, error) {
	if len(window) < 2 {
		return 0, fmt.Errorf("invalid window format: %s", window)
	}

	unit := window[len(window)-1]
	var value int
	if _, err := fmt.Sscanf(window[:len(window)-1], "%d", &value); err != nil {
		return 0, fmt.Errorf("invalid window value: %s", window)
	}

	switch unit {
	case 'h':
		// Convert hours to fractional days (round up to 1 minimum)
		days := value / 24
		if days == 0 {
			days = 1
		}
		return days, nil
	case 'd':
		return value, nil
	case 'w':
		return value * 7, nil
	default:
		return 0, fmt.Errorf("unknown window unit: %c (use h, d, or w)", unit)
	}
}
