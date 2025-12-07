package models

import (
	"time"
)

// Incident represents an ICT incident or interruption
// Clause 7.3: Response to incidents
type Incident struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"` // "critical", "high", "medium", "low"
	Status      string    `json:"status"` // "detected", "responding", "contained", "recovered", "closed"

	// Incident details
	DetectedAt  time.Time `json:"detected_at"`
	ReportedAt  time.Time `json:"reported_at,omitempty"`
	StartedAt   time.Time `json:"started_at,omitempty"`
	ResolvedAt  time.Time `json:"resolved_at,omitempty"`

	// Classification
	Category    string `json:"category"` // "hardware", "software", "network", "security", "environmental", "human_error"
	SubCategory string `json:"sub_category,omitempty"`
	Type        string `json:"type"` // "failure", "degradation", "intrusion", "disaster"

	// Impact assessment
	Impact      *IncidentImpact `json:"impact,omitempty"`

	// Response information
	ResponseTeam []string `json:"response_team,omitempty"`
	ResponseActions []*IncidentAction `json:"response_actions,omitempty"`

	// Recovery information
	RecoveryStart time.Time `json:"recovery_start,omitempty"`
	RecoveryEnd   time.Time `json:"recovery_end,omitempty"`
	Downtime      time.Duration `json:"downtime"`

	// Root cause and lessons learned
	RootCause    string   `json:"root_cause,omitempty"`
	LessonsLearned []string `json:"lessons_learned,omitempty"`

	// Affected services
	AffectedServices []string `json:"affected_services,omitempty"`
}

// IncidentImpact represents the impact of an incident
type IncidentImpact struct {
	BusinessImpact string  `json:"business_impact"` // "none", "minimal", "moderate", "significant", "severe"
	FinancialLoss  float64 `json:"financial_loss,omitempty"`
	DataLoss       string  `json:"data_loss,omitempty"` // "none", "partial", "complete"
	ReputationDamage string `json:"reputation_damage,omitempty"` // "none", "minimal", "moderate", "significant"
	CustomerImpact string `json:"customer_impact,omitempty"`
	ServiceDegradation []*ServiceDegradation `json:"service_degradation,omitempty"`
}

// ServiceDegradation represents degradation of a specific service
type ServiceDegradation struct {
	ServiceID   string        `json:"service_id"`
	Degradation string        `json:"degradation"` // "partial", "complete", "degraded_performance"
	Duration    time.Duration `json:"duration"`
}

// IncidentAction represents an action taken during incident response
type IncidentAction struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Type        string    `json:"type"` // "detection", "containment", "recovery", "communication"
	Timestamp   time.Time `json:"timestamp"`
	Actor       string    `json:"actor"`
	Status      string    `json:"status"` // "planned", "executed", "successful", "failed"
}

// Assessment represents various types of assessments in ATCN
// Clause 8.3: Review of management
type Assessment struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"` // "risk", "impact", "readiness", "compliance", "performance"
	Name        string    `json:"name"`
	Description string    `json:"description"`

	// Assessment details
	ConductedAt time.Time `json:"conducted_at"`
	ConductedBy string    `json:"conducted_by"`
	Status      string    `json:"status"` // "planned", "in_progress", "completed", "overdue"

	// Scope and objectives
	Scope       string   `json:"scope"`
	Objectives  []string `json:"objectives,omitempty"`

	// Assessment results
	Findings    []*AssessmentFinding `json:"findings,omitempty"`
	Score       float64 `json:"score,omitempty"` // 0-100
	Grade       string  `json:"grade,omitempty"` // "A", "B", "C", "D", "F"

	// Recommendations and actions
	Recommendations []*Recommendation `json:"recommendations,omitempty"`
	ActionItems     []*ActionItem      `json:"action_items,omitempty"`

	// Review information
	ReviewedAt  time.Time `json:"reviewed_at,omitempty"`
	ReviewedBy  string    `json:"reviewed_by,omitempty"`
}

// AssessmentFinding represents a finding from an assessment
type AssessmentFinding struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Category    string `json:"category"` // "strength", "weakness", "opportunity", "threat"
	Severity    string `json:"severity"` // "critical", "high", "medium", "low", "info"
	Status      string `json:"status"` // "open", "addressed", "accepted", "mitigated"
}

// Recommendation represents a recommendation from an assessment
type Recommendation struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Priority    string `json:"priority"` // "critical", "high", "medium", "low"
	Category    string `json:"category"` // "technical", "process", "organizational", "resource"
	EstimatedCost float64 `json:"estimated_cost,omitempty"`
	Timeframe   string `json:"timeframe"` // "immediate", "short_term", "medium_term", "long_term"
}

// ActionItem represents an action item from an assessment
type ActionItem struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Owner       string    `json:"owner"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"` // "open", "in_progress", "completed", "cancelled"
	DueDate     time.Time `json:"due_date,omitempty"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

// PerformanceCriteria represents performance criteria for ATCN
// Clause 6.7: Criteria of performance of ICT readiness
type PerformanceCriteria struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`

	// Criteria definition
	Metrics     []*PerformanceMetric `json:"metrics,omitempty"`
	Thresholds  []*PerformanceThreshold `json:"thresholds,omitempty"`

	// Application scope
	Scope       string   `json:"scope"` // "organization", "service", "component"
	ApplicableTo []string `json:"applicable_to,omitempty"`
}

// PerformanceMetric represents a performance metric
type PerformanceMetric struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"` // "quantitative", "qualitative"
	Unit        string `json:"unit,omitempty"`
	Formula     string `json:"formula,omitempty"`
}

// PerformanceThreshold represents performance thresholds
type PerformanceThreshold struct {
	ID          string  `json:"id"`
	MetricID    string  `json:"metric_id"`
	Name        string  `json:"name"`
	Value       float64 `json:"value"`
	Operator    string  `json:"operator"` // ">", "<", ">=", "<=", "="
	Severity    string  `json:"severity"` // "critical", "warning", "info"
}

// TestExercise represents a test or exercise of ATCN capabilities
// Clause 8.1.3: Testing and exercises
type TestExercise struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"` // "simulation", "functional_test", "full_exercise", "drill"
	Description string    `json:"description"`

	// Test details
	ScheduledAt time.Time `json:"scheduled_at"`
	ConductedAt time.Time `json:"conducted_at,omitempty"`
	Duration    time.Duration `json:"duration"`

	// Scope and objectives
	Scope       string   `json:"scope"`
	Objectives  []string `json:"objectives,omitempty"`

	// Participants and resources
	Participants []string `json:"participants,omitempty"`
	Resources    []string `json:"resources,omitempty"`

	// Test results
	Status      string `json:"status"` // "planned", "in_progress", "completed", "cancelled"
	Success     bool   `json:"success,omitempty"`
	Score       float64 `json:"score,omitempty"` // 0-100

	// Issues and lessons learned
	Issues      []*TestIssue `json:"issues,omitempty"`
	LessonsLearned []string `json:"lessons_learned,omitempty"`

	// Follow-up actions
	ActionItems []*ActionItem `json:"action_items,omitempty"`
}

// TestIssue represents an issue identified during testing
type TestIssue struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Category    string `json:"category"` // "process", "technical", "resource", "communication"
	Resolution  string `json:"resolution,omitempty"`
}
