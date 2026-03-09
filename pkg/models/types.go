package models

import (
	"fmt"
	"time"
)

// --- SLO Models ---

// SLIType defines the type of Service Level Indicator.
type SLIType string

const (
	SLIAvailability SLIType = "availability"
	SLILatency      SLIType = "latency"
	SLIThroughput   SLIType = "throughput"
)

// SLODefinition represents a Service Level Objective.
type SLODefinition struct {
	Name    string  `yaml:"name" json:"name"`
	Service string  `yaml:"service" json:"service"`
	SLI     SLI     `yaml:"sli" json:"sli"`
	Target  float64 `yaml:"target" json:"target"`   // e.g., 99.9
	Window  string  `yaml:"window" json:"window"`    // e.g., "30d"
}

// SLI defines the Service Level Indicator.
type SLI struct {
	Type       SLIType `yaml:"type" json:"type"`
	GoodQuery  string  `yaml:"good_query" json:"good_query"`
	TotalQuery string  `yaml:"total_query" json:"total_query"`
	Threshold  float64 `yaml:"threshold,omitempty" json:"threshold,omitempty"` // For latency SLIs
}

// SLOStatus represents the current state of an SLO.
type SLOStatus struct {
	Definition       SLODefinition `json:"definition"`
	CurrentValue     float64       `json:"current_value"`      // Current SLI value (e.g., 99.95)
	TargetValue      float64       `json:"target_value"`       // Target (e.g., 99.9)
	BudgetTotal      float64       `json:"budget_total"`       // Total error budget (e.g., 0.1%)
	BudgetRemaining  float64       `json:"budget_remaining"`   // Remaining budget (%)
	BudgetConsumed   float64       `json:"budget_consumed"`    // Consumed budget (%)
	BurnRate         float64       `json:"burn_rate"`          // Current burn rate
	IsHealthy        bool          `json:"is_healthy"`
	EvaluatedAt      time.Time     `json:"evaluated_at"`
}

// BurnRateResult holds multi-window burn rate calculations.
type BurnRateResult struct {
	Service   string             `json:"service"`
	SLOName   string             `json:"slo_name"`
	Target    float64            `json:"target"`
	Windows   []WindowBurnRate   `json:"windows"`
	AlertFiring bool             `json:"alert_firing"`
	EvaluatedAt time.Time        `json:"evaluated_at"`
}

// WindowBurnRate is the burn rate for a specific time window.
type WindowBurnRate struct {
	Window    string  `json:"window"`
	Duration  string  `json:"duration"`
	BurnRate  float64 `json:"burn_rate"`
	ErrorRate float64 `json:"error_rate"`
	Severity  string  `json:"severity"` // critical, warning, ok
}

// --- Error Budget Models ---

// BudgetReport holds a full error budget report.
type BudgetReport struct {
	Service         string         `json:"service"`
	SLOName         string         `json:"slo_name"`
	Target          float64        `json:"target"`
	Window          string         `json:"window"`
	BudgetTotal     float64        `json:"budget_total_minutes"`
	BudgetConsumed  float64        `json:"budget_consumed_minutes"`
	BudgetRemaining float64        `json:"budget_remaining_minutes"`
	RemainingPct    float64        `json:"remaining_percent"`
	ConsumedPct     float64        `json:"consumed_percent"`
	Trend           string         `json:"trend"` // improving, stable, degrading
	GeneratedAt     time.Time      `json:"generated_at"`
}

// --- Incident Models ---

// Severity represents incident severity levels.
type Severity string

const (
	SeverityP1 Severity = "P1"
	SeverityP2 Severity = "P2"
	SeverityP3 Severity = "P3"
	SeverityP4 Severity = "P4"
)

// IncidentStatus represents the lifecycle status of an incident.
type IncidentStatus string

const (
	StatusOpen          IncidentStatus = "open"
	StatusInvestigating IncidentStatus = "investigating"
	StatusMitigated     IncidentStatus = "mitigated"
	StatusResolved      IncidentStatus = "resolved"
)

// IncidentRole represents a role in incident response.
type IncidentRole string

const (
	RoleCommander      IncidentRole = "incident-commander"
	RoleCommunications IncidentRole = "communications-lead"
	RoleSME            IncidentRole = "subject-matter-expert"
)

// Incident represents a reliability incident.
type Incident struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Severity    Severity          `json:"severity"`
	Status      IncidentStatus    `json:"status"`
	Commander   string            `json:"commander"`
	Roles       map[IncidentRole]string `json:"roles"`
	Timeline    []TimelineEvent   `json:"timeline"`
	Tags        []string          `json:"tags"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	ResolvedAt  *time.Time        `json:"resolved_at,omitempty"`
}

// TimelineEvent represents an event in an incident timeline.
type TimelineEvent struct {
	Timestamp   time.Time `json:"timestamp"`
	Type        string    `json:"type"` // status_change, note, action, notification
	Description string    `json:"description"`
	Author      string    `json:"author"`
}

// Postmortem represents a generated post-incident review.
type Postmortem struct {
	IncidentID   string    `json:"incident_id"`
	Title        string    `json:"title"`
	Summary      string    `json:"summary"`
	Impact       string    `json:"impact"`
	RootCause    string    `json:"root_cause"`
	Timeline     []TimelineEvent `json:"timeline"`
	ActionItems  []string  `json:"action_items"`
	Lessons      []string  `json:"lessons_learned"`
	GeneratedAt  time.Time `json:"generated_at"`
}

// --- Runbook Models ---

// Runbook represents an automated runbook.
type Runbook struct {
	Name        string          `yaml:"name" json:"name"`
	Description string          `yaml:"description" json:"description"`
	Params      []RunbookParam  `yaml:"params" json:"params"`
	Steps       []RunbookStep   `yaml:"steps" json:"steps"`
	Rollback    []RunbookStep   `yaml:"rollback" json:"rollback"`
}

// RunbookParam is a parameter for a runbook.
type RunbookParam struct {
	Name     string `yaml:"name" json:"name"`
	Default  string `yaml:"default,omitempty" json:"default,omitempty"`
	Required bool   `yaml:"required,omitempty" json:"required,omitempty"`
}

// StepType defines the type of runbook step.
type StepType string

const (
	StepShell  StepType = "shell"
	StepHTTP   StepType = "http"
	StepK8s    StepType = "k8s"
	StepManual StepType = "manual"
)

// RunbookStep is a single step in a runbook.
type RunbookStep struct {
	Name    string   `yaml:"name" json:"name"`
	Type    StepType `yaml:"type" json:"type"`
	Command string   `yaml:"command,omitempty" json:"command,omitempty"`
	URL     string   `yaml:"url,omitempty" json:"url,omitempty"`
	Method  string   `yaml:"method,omitempty" json:"method,omitempty"`
	Body    string   `yaml:"body,omitempty" json:"body,omitempty"`
	Message string   `yaml:"message,omitempty" json:"message,omitempty"`
	Timeout string   `yaml:"timeout,omitempty" json:"timeout,omitempty"`
}

// RunbookExecution records the execution of a runbook.
type RunbookExecution struct {
	ID         string              `json:"id"`
	Runbook    string              `json:"runbook"`
	Params     map[string]string   `json:"params"`
	Status     string              `json:"status"` // running, completed, failed, rolled_back
	Steps      []StepResult        `json:"steps"`
	StartedAt  time.Time           `json:"started_at"`
	FinishedAt *time.Time          `json:"finished_at,omitempty"`
}

// StepResult records the outcome of a runbook step.
type StepResult struct {
	Name     string        `json:"name"`
	Status   string        `json:"status"` // success, failed, skipped
	Output   string        `json:"output,omitempty"`
	Error    string        `json:"error,omitempty"`
	Duration time.Duration `json:"duration"`
}

// --- Toil Models ---

// AutomationPotential indicates how automatable a toil task is.
type AutomationPotential string

const (
	AutomationNone    AutomationPotential = "none"
	AutomationPartial AutomationPotential = "partial"
	AutomationFull    AutomationPotential = "full"
)

// ToilEntry represents a single toil log entry.
type ToilEntry struct {
	ID                  string              `json:"id"`
	Category            string              `json:"category"`
	Description         string              `json:"description"`
	Duration            time.Duration       `json:"duration"`
	AutomationPotential AutomationPotential `json:"automation_potential"`
	Frequency           string              `json:"frequency"` // daily, weekly, monthly, ad-hoc
	Assignee            string              `json:"assignee,omitempty"`
	Tags                []string            `json:"tags,omitempty"`
	LoggedAt            time.Time           `json:"logged_at"`
}

// ToilReport is an aggregate toil report.
type ToilReport struct {
	Period           string                    `json:"period"` // weekly, monthly
	StartDate        time.Time                 `json:"start_date"`
	EndDate          time.Time                 `json:"end_date"`
	TotalEntries     int                       `json:"total_entries"`
	TotalDuration    time.Duration             `json:"total_duration"`
	ByCategory       map[string]CategoryStats  `json:"by_category"`
	TopAutomatable   []ToilEntry               `json:"top_automatable"`
	EstimatedSavings time.Duration             `json:"estimated_annual_savings"`
	GeneratedAt      time.Time                 `json:"generated_at"`
}

// CategoryStats holds aggregate stats for a toil category.
type CategoryStats struct {
	Count         int           `json:"count"`
	TotalDuration time.Duration `json:"total_duration"`
	AvgDuration   time.Duration `json:"avg_duration"`
}

// --- Validation Functions ---

// ValidSeverities returns all allowed severity values.
func ValidSeverities() []Severity {
	return []Severity{SeverityP1, SeverityP2, SeverityP3, SeverityP4}
}

// ValidateSeverity checks if a severity string is valid.
func ValidateSeverity(s string) (Severity, error) {
	for _, v := range ValidSeverities() {
		if string(v) == s {
			return v, nil
		}
	}
	return "", fmt.Errorf("invalid severity %q: must be one of P1, P2, P3, P4", s)
}

// ValidIncidentStatuses returns all allowed incident status values.
func ValidIncidentStatuses() []IncidentStatus {
	return []IncidentStatus{StatusOpen, StatusInvestigating, StatusMitigated, StatusResolved}
}

// ValidateIncidentStatus checks if a status string is valid.
func ValidateIncidentStatus(s string) (IncidentStatus, error) {
	for _, v := range ValidIncidentStatuses() {
		if string(v) == s {
			return v, nil
		}
	}
	return "", fmt.Errorf("invalid status %q: must be one of open, investigating, mitigated, resolved", s)
}

// ValidAutomationPotentials returns all allowed automation potential values.
func ValidAutomationPotentials() []AutomationPotential {
	return []AutomationPotential{AutomationNone, AutomationPartial, AutomationFull}
}

// ValidateAutomationPotential checks if an automation potential string is valid.
func ValidateAutomationPotential(s string) (AutomationPotential, error) {
	for _, v := range ValidAutomationPotentials() {
		if string(v) == s {
			return v, nil
		}
	}
	return "", fmt.Errorf("invalid automation potential %q: must be one of none, partial, full", s)
}

// ValidFrequencies returns all allowed frequency values.
func ValidFrequencies() []string {
	return []string{"daily", "weekly", "monthly", "ad-hoc"}
}

// ValidateFrequency checks if a frequency string is valid.
func ValidateFrequency(s string) error {
	for _, v := range ValidFrequencies() {
		if v == s {
			return nil
		}
	}
	return fmt.Errorf("invalid frequency %q: must be one of daily, weekly, monthly, ad-hoc", s)
}

// Input length limits for security hardening.
const (
	MaxTitleLength       = 200
	MaxDescriptionLength = 5000
	MaxNoteLength        = 2000
	MaxCommanderLength   = 200
)

// ValidateStringLength checks if a string exceeds the maximum length.
func ValidateStringLength(field, value string, maxLen int) error {
	if len(value) > maxLen {
		return fmt.Errorf("%s exceeds maximum length of %d characters (got %d)", field, maxLen, len(value))
	}
	return nil
}
