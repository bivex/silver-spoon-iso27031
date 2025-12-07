package models

import (
	"time"
)

// Policy represents the ATCN policy
// Clause 5.7.2: ATCN Policy - Documented principles and framework
type Policy struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Version     string    `json:"version"`
	EffectiveDate time.Time `json:"effective_date"`
	ApprovedBy  string    `json:"approved_by"`

	// Policy content - Clause 5.7.2
	Purpose     string    `json:"purpose"`
	Scope       string    `json:"scope"`
	Objectives  []string  `json:"objectives,omitempty"`
	Principles  []*PolicyPrinciple `json:"principles,omitempty"`
	Responsibilities []*PolicyResponsibility `json:"responsibilities,omitempty"`

	// Compliance requirements
	Requirements []string `json:"requirements,omitempty"`
	Exclusions   []string `json:"exclusions,omitempty"`

	// Review information
	ReviewFrequency string `json:"review_frequency"` // "annual", "biannual"
	LastReviewed time.Time `json:"last_reviewed"`
	NextReview   time.Time `json:"next_review"`
}

// PolicyPrinciple represents a policy principle
// Clause 5.2: The principles of ATCN
type PolicyPrinciple struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"` // "prevention", "detection", "response", "recovery", "improvement"
}

// PolicyResponsibility represents policy responsibilities
type PolicyResponsibility struct {
	Role        string   `json:"role"`
	Responsibilities []string `json:"responsibilities,omitempty"`
	Authority   string   `json:"authority"`
}

// Strategy represents the ATCN strategy
// Clause 6.4: Determination of options of strategy of ATCN
type Strategy struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	ApprovedAt  time.Time `json:"approved_at,omitempty"`

	// Strategy options - Clause 6.4.2
	PeopleStrategy      *PeopleStrategy      `json:"people_strategy,omitempty"`
	FacilitiesStrategy  *FacilitiesStrategy  `json:"facilities_strategy,omitempty"`
	TechnologyStrategy  *TechStrategy        `json:"technology_strategy,omitempty"`
	DataStrategy        *DataMgmtStrategy    `json:"data_strategy,omitempty"`
	ProcessesStrategy   *ProcessesStrategy   `json:"processes_strategy,omitempty"`
	SuppliersStrategy   *SuppliersStrategy   `json:"suppliers_strategy,omitempty"`

	// Implementation approach
	Approach    string `json:"approach"` // "comprehensive", "phased", "pilot"
	Priority    string `json:"priority"` // "critical_first", "cost_benefit", "risk_based"

	// Risk considerations - Clause 6.4.1
	RiskAppetite string `json:"risk_appetite"` // "low", "medium", "high"
	Budget       *BudgetConstraint `json:"budget,omitempty"`
	Timeline     *TimelineConstraint `json:"timeline,omitempty"`
}

// PeopleStrategy represents people-related strategy options
// Clause 6.4.2.1: Competencies and knowledge
type PeopleStrategy struct {
	CompetencyDevelopment string `json:"competency_development"` // "training", "recruitment", "outsourcing"
	KnowledgeRetention    string `json:"knowledge_retention"` // "documentation", "cross_training", "redundancy"
	TeamStructure         string `json:"team_structure"` // "dedicated", "matrix", "virtual"
}

// FacilitiesStrategy represents facilities-related strategy options
// Clause 6.4.2.2: Facilities
type FacilitiesStrategy struct {
	PrimarySite     string   `json:"primary_site"`
	AlternativeSites []string `json:"alternative_sites,omitempty"`
	MobileFacilities bool     `json:"mobile_facilities"`
	RemoteWork      bool     `json:"remote_work"`
}

// TechStrategy represents technology-related strategy options
// Clause 6.4.2.3: Technology
type TechStrategy struct {
	RecoveryType    string `json:"recovery_type"` // "hot_standby", "warm_standby", "cold_standby"
	AutomationLevel string `json:"automation_level"` // "manual", "semi_automatic", "automatic"
	Scalability     string `json:"scalability"` // "fixed", "elastic", "hybrid"
	CloudAdoption   string `json:"cloud_adoption"` // "none", "hybrid", "full"
}

// DataMgmtStrategy represents data management strategy options
// Clause 6.4.2.4: Data
type DataMgmtStrategy struct {
	BackupFrequency string `json:"backup_frequency"` // "real_time", "hourly", "daily", "weekly"
	StorageType     string `json:"storage_type"` // "onsite", "offsite", "cloud", "hybrid"
	Encryption      bool   `json:"encryption"`
	DataClassification string `json:"data_classification"` // "basic", "detailed", "automated"
}

// ProcessesStrategy represents processes-related strategy options
// Clause 6.4.2.5: Processes
type ProcessesStrategy struct {
	DocumentationLevel string `json:"documentation_level"` // "minimal", "standard", "comprehensive"
	AutomationLevel    string `json:"automation_level"` // "manual", "semi_automatic", "automatic"
	TestingFrequency   string `json:"testing_frequency"` // "monthly", "quarterly", "annually"
}

// SuppliersStrategy represents suppliers-related strategy options
// Clause 6.4.2.6: Suppliers
type SuppliersStrategy struct {
	Diversification  string `json:"diversification"` // "single", "dual", "multiple"
	ContractType     string `json:"contract_type"` // "basic", "comprehensive", "managed_service"
	MonitoringLevel  string `json:"monitoring_level"` // "basic", "detailed", "real_time"
}

// BudgetConstraint represents budget constraints
type BudgetConstraint struct {
	TotalBudget     float64 `json:"total_budget"`
	Currency        string  `json:"currency"`
	AnnualBudget    float64 `json:"annual_budget"`
	ContingencyFund float64 `json:"contingency_fund"`
}

// TimelineConstraint represents timeline constraints
type TimelineConstraint struct {
	StartDate       time.Time `json:"start_date"`
	TargetCompletion time.Time `json:"target_completion"`
	Milestones      []*Milestone `json:"milestones,omitempty"`
	CriticalPath    string    `json:"critical_path"`
}

// Milestone represents a project milestone
type Milestone struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TargetDate  time.Time `json:"target_date"`
	Completed   bool      `json:"completed"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

// Plan represents an ATCN plan document
// Clause 7.4: Documents of the plan of ATCN
type Plan struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"` // "continuity", "recovery", "incident_response", "testing"
	Version     string    `json:"version"`
	Status      string    `json:"status"` // "draft", "approved", "active", "obsolete"

	// Plan content - Clause 7.4.2
	Purpose     string    `json:"purpose"`
	Scope       string    `json:"scope"`
	Objectives  []string  `json:"objectives,omitempty"`

	// Activation criteria - Clause 7.4.2.c
	ActivationCriteria []*ActivationCriterion `json:"activation_criteria,omitempty"`

	// Roles and responsibilities
	Roles       []*PlanRole `json:"roles,omitempty"`

	// Procedures and processes
	Procedures  []*PlanProcedure `json:"procedures,omitempty"`

	// Contacts and resources
	Contacts    []*Contact  `json:"contacts,omitempty"`
	Resources   []*PlanResource `json:"resources,omitempty"`

	// Metadata
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ApprovedBy  string    `json:"approved_by"`
	Owner       string    `json:"owner"`
}

// ActivationCriterion represents criteria for plan activation
type ActivationCriterion struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Type        string `json:"type"` // "automatic", "manual", "threshold"
	Threshold   string `json:"threshold,omitempty"`
	Action      string `json:"action"`
}

// PlanRole represents a role in a plan
type PlanRole struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Responsibilities []string `json:"responsibilities,omitempty"`
	BackupRoles    []string `json:"backup_roles,omitempty"`
}

// PlanProcedure represents a procedure in a plan
type PlanProcedure struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Steps       []*ProcedureStep `json:"steps,omitempty"`
	Owner       string `json:"owner"`
	Timeframe   string `json:"timeframe"`
}

// ProcedureStep represents a step in a procedure
type ProcedureStep struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Order       int           `json:"order"`
	Duration    time.Duration `json:"duration,omitempty"`
	Owner       string        `json:"owner"`
	Dependencies []string     `json:"dependencies,omitempty"`
}

// Contact represents contact information
type Contact struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	PrimaryPhone string `json:"primary_phone"`
	SecondaryPhone string `json:"secondary_phone,omitempty"`
	Email       string `json:"email"`
	Address     string `json:"address,omitempty"`
	Available24x7 bool `json:"available_24x7"`
}

// PlanResource represents resources required by a plan
type PlanResource struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "personnel", "equipment", "facility", "supplier"
	Quantity    int    `json:"quantity"`
	Location    string `json:"location,omitempty"`
	Owner       string `json:"owner"`
}
