package toil

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/devopssrepractice/sre-toolkit/internal/storage"
	"github.com/devopssrepractice/sre-toolkit/pkg/models"
	"github.com/google/uuid"
)

const collectionName = "toil"

// Tracker manages toil logging and analysis.
type Tracker struct {
	store      storage.Store
	categories []string
}

// NewTracker creates a new toil tracker.
func NewTracker(store storage.Store, categories []string) *Tracker {
	if len(categories) == 0 {
		categories = []string{
			"deployment", "monitoring", "capacity",
			"access-management", "incident-response",
			"config-changes", "on-call",
		}
	}
	return &Tracker{
		store:      store,
		categories: categories,
	}
}

// Log creates a new toil entry.
func (t *Tracker) Log(category, description string, duration time.Duration, automation models.AutomationPotential, frequency string) (*models.ToilEntry, error) {
	// Validate category
	valid := false
	for _, c := range t.categories {
		if c == category {
			valid = true
			break
		}
	}
	if !valid {
		return nil, fmt.Errorf("unknown category %q. Valid: %v", category, t.categories)
	}

	entry := &models.ToilEntry{
		ID:                  "toil-" + uuid.New().String()[:8],
		Category:            category,
		Description:         description,
		Duration:            duration,
		AutomationPotential: automation,
		Frequency:           frequency,
		LoggedAt:            time.Now(),
	}

	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return nil, err
	}

	if err := t.store.Save(collectionName, entry.ID, data); err != nil {
		return nil, err
	}

	return entry, nil
}

// List returns all toil entries.
func (t *Tracker) List() ([]models.ToilEntry, error) {
	keys, err := t.store.List(collectionName)
	if err != nil {
		return nil, err
	}

	var entries []models.ToilEntry
	for _, key := range keys {
		data, err := t.store.Load(collectionName, key)
		if err != nil {
			continue
		}
		var entry models.ToilEntry
		if err := json.Unmarshal(data, &entry); err != nil {
			continue
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// GenerateReport creates an aggregate toil report for a time period.
func (t *Tracker) GenerateReport(period string) (*models.ToilReport, error) {
	entries, err := t.List()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var startDate time.Time
	switch period {
	case "weekly":
		startDate = now.AddDate(0, 0, -7)
	case "monthly":
		startDate = now.AddDate(0, -1, 0)
	default:
		startDate = now.AddDate(0, -1, 0)
		period = "monthly"
	}

	// Filter entries in range
	var filtered []models.ToilEntry
	for _, e := range entries {
		if e.LoggedAt.After(startDate) {
			filtered = append(filtered, e)
		}
	}

	// Aggregate by category
	byCategory := make(map[string]models.CategoryStats)
	var totalDuration time.Duration
	for _, e := range filtered {
		stats := byCategory[e.Category]
		stats.Count++
		stats.TotalDuration += e.Duration
		byCategory[e.Category] = stats
		totalDuration += e.Duration
	}

	// Calculate averages
	for cat, stats := range byCategory {
		if stats.Count > 0 {
			stats.AvgDuration = stats.TotalDuration / time.Duration(stats.Count)
		}
		byCategory[cat] = stats
	}

	// Find top automatable entries
	var automatable []models.ToilEntry
	for _, e := range filtered {
		if e.AutomationPotential == models.AutomationFull || e.AutomationPotential == models.AutomationPartial {
			automatable = append(automatable, e)
		}
	}
	sort.Slice(automatable, func(i, j int) bool {
		return automatable[i].Duration > automatable[j].Duration
	})
	if len(automatable) > 5 {
		automatable = automatable[:5]
	}

	// Estimate annual savings from automation
	var annualSavings time.Duration
	for _, e := range filtered {
		multiplier := frequencyMultiplier(e.Frequency)
		switch e.AutomationPotential {
		case models.AutomationFull:
			annualSavings += time.Duration(float64(e.Duration) * multiplier * 0.9) // 90% savings
		case models.AutomationPartial:
			annualSavings += time.Duration(float64(e.Duration) * multiplier * 0.5) // 50% savings
		}
	}

	return &models.ToilReport{
		Period:           period,
		StartDate:        startDate,
		EndDate:          now,
		TotalEntries:     len(filtered),
		TotalDuration:    totalDuration,
		ByCategory:       byCategory,
		TopAutomatable:   automatable,
		EstimatedSavings: annualSavings,
		GeneratedAt:      now,
	}, nil
}

// Categories returns the configured toil categories.
func (t *Tracker) Categories() []string {
	return t.categories
}

func frequencyMultiplier(freq string) float64 {
	switch freq {
	case "daily":
		return 365.0
	case "weekly":
		return 52.0
	case "monthly":
		return 12.0
	default:
		return 4.0 // ad-hoc: ~4 times per year
	}
}
