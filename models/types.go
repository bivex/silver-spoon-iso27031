package models

import (
	"time"
)

// ATCN represents ICT Readiness for Business Continuity
// Clause 3.10: ATCN - The capacity of an organization to support its business operations
// by preventing, detecting and responding to an interruption and recovery of ICT services
type ATCN struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`

	// Core elements - Clause 5.3: The elements of ATCN
	People       *PeopleElement       `json:"people,omitempty"`
	Facilities   *FacilitiesElement   `json:"facilities,omitempty"`
	Technology   *TechnologyElement   `json:"technology,omitempty"`
	Data         *DataElement         `json:"data,omitempty"`
	Processes    *ProcessesElement    `json:"processes,omitempty"`
	Suppliers    *SuppliersElement    `json:"suppliers,omitempty"`

	// Strategic components
	Policy       *Policy              `json:"policy,omitempty"`
	Strategy     *Strategy            `json:"strategy,omitempty"`
	Plans        []*Plan              `json:"plans,omitempty"`

	// Operational components
	Services     []*CriticalService   `json:"services,omitempty"`
	Assessments  []*Assessment        `json:"assessments,omitempty"`
	Incidents    []*Incident          `json:"incidents,omitempty"`

	// Performance criteria - Clause 6.7: Criteria of performance of ICT readiness
	PerformanceCriteria *PerformanceCriteria `json:"performance_criteria,omitempty"`
}

// CriticalService represents a critical ICT service
// Clause 6.3.2: Understanding of critical ICT services
type CriticalService struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`

	// Recovery objectives - Clause 6.3.2
	RTO *RecoveryTimeObjective  `json:"rto,omitempty"` // Recovery Time Objective
	RPO *RecoveryPointObjective `json:"rpo,omitempty"` // Recovery Point Objective

	// Dependencies
	Components   []*Component         `json:"components,omitempty"`
	Dependencies []*ServiceDependency `json:"dependencies,omitempty"`

	// Risk assessment
	RiskAssessment *RiskAssessment `json:"risk_assessment,omitempty"`
}

// RecoveryTimeObjective represents RTO (Recovery Time Objective)
// Clause 3.13: Period of time within which minimum levels of services or products
// and systems, applications, or supporting functions must be recovered
type RecoveryTimeObjective struct {
	Value      time.Duration `json:"value"`
	Unit       string        `json:"unit"` // "hours", "days", "minutes"
	Priority   string        `json:"priority"` // "critical", "high", "medium", "low"
	Justification string     `json:"justification"`
}

// RecoveryPointObjective represents RPO (Recovery Point Objective)
// Clause 3.12: A point in time to which all data must be recovered after an interruption
type RecoveryPointObjective struct {
	Value      time.Duration `json:"value"`
	Unit       string        `json:"unit"`
	DataLoss   string        `json:"data_loss_tolerance"` // Acceptable data loss
	Justification string     `json:"justification"`
}

// Component represents an ICT component supporting a service
type Component struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "hardware", "software", "network", "data", "process"
	Description string `json:"description"`
	Criticality string `json:"criticality"` // "critical", "important", "supporting"
}

// ServiceDependency represents dependencies between services
type ServiceDependency struct {
	ServiceID     string `json:"service_id"`
	DependencyID  string `json:"dependency_id"`
	Type          string `json:"type"` // "upstream", "downstream", "parallel"
	Description   string `json:"description"`
}

// RiskAssessment represents risk assessment for a service or component
// Clause 6.3.2: Current continuity capacity assessment
type RiskAssessment struct {
	ServiceID       string         `json:"service_id"`
	Threats         []*Threat      `json:"threats,omitempty"`
	Vulnerabilities []*Vulnerability `json:"vulnerabilities,omitempty"`
	Impacts         []*Impact      `json:"impacts,omitempty"`
	Mitigations     []*Mitigation  `json:"mitigations,omitempty"`
	ResidualRisk    string         `json:"residual_risk"` // "low", "medium", "high", "critical"
}

// Threat represents a potential threat to ICT continuity
type Threat struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"` // "environmental", "operational", "malicious", "natural"
	Probability string `json:"probability"` // "low", "medium", "high"
}

// Vulnerability represents a weakness that could be exploited
type Vulnerability struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Severity    string `json:"severity"` // "low", "medium", "high", "critical"
}

// Impact represents the effect of an interruption
type Impact struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Category    string `json:"category"` // "financial", "operational", "reputational", "legal"
	Severity    string `json:"severity"`
	EstimatedCost float64 `json:"estimated_cost,omitempty"`
}

// Mitigation represents a risk mitigation measure
type Mitigation struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Type        string `json:"type"` // "preventive", "detective", "corrective"
	Status      string `json:"status"` // "planned", "implemented", "effective"
}

// PeopleElement represents the people element of ATCN
// Clause 5.3: The elements of ATCN - People: competent specialists with required skills and knowledge
type PeopleElement struct {
	Competencies []*Competency      `json:"competencies,omitempty"`
	Training     []*TrainingProgram `json:"training,omitempty"`
	Roles        []*Role            `json:"roles,omitempty"`
}

// Competency represents required competencies for ATCN personnel
// Clause 7.2.1: Conciencia, habilidades y conocimiento
type Competency struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Level       string `json:"level"` // "basic", "intermediate", "advanced"
	Required    bool   `json:"required"`
}

// TrainingProgram represents training programs for ATCN
type TrainingProgram struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Duration    time.Duration `json:"duration"`
	Frequency   string    `json:"frequency"` // "annual", "biannual", "as_needed"
	TargetRoles []string  `json:"target_roles,omitempty"`
}

// Role represents organizational roles in ATCN
type Role struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Responsibilities []string `json:"responsibilities,omitempty"`
	Competencies []string `json:"competencies,omitempty"`
}

// FacilitiesElement represents the facilities element of ATCN
// Clause 5.3: The elements of ATCN - Facilities: physical environment for ICT resources
type FacilitiesElement struct {
	Sites       []*Site          `json:"sites,omitempty"`
	Requirements []*FacilityRequirement `json:"requirements,omitempty"`
	Assessments []*FacilityAssessment `json:"assessments,omitempty"`
}

// Site represents a physical location for ICT operations
type Site struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "primary", "secondary", "backup"
	Location    string `json:"location"`
	Capacity    string `json:"capacity"`
	Status      string `json:"status"` // "active", "standby", "maintenance"
}

// FacilityRequirement represents facility requirements
type FacilityRequirement struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"` // "power", "cooling", "security", "access"
	Criticality string `json:"criticality"`
}

// FacilityAssessment represents facility assessment results
type FacilityAssessment struct {
	SiteID      string    `json:"site_id"`
	Date        time.Time `json:"date"`
	Findings    []string  `json:"findings,omitempty"`
	Recommendations []string `json:"recommendations,omitempty"`
	Compliance  bool      `json:"compliance"`
}

// TechnologyElement represents the technology element of ATCN
// Clause 5.3: The elements of ATCN - Technology: hardware, network, software
type TechnologyElement struct {
	Hardware    []*HardwareComponent `json:"hardware,omitempty"`
	Software    []*SoftwareComponent `json:"software,omitempty"`
	Network     *NetworkComponent    `json:"network,omitempty"`
	Strategies  []*TechnologyStrategy `json:"strategies,omitempty"`
}

// HardwareComponent represents hardware components
type HardwareComponent struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "server", "storage", "network_device"
	Location    string `json:"location"`
	Redundancy  string `json:"redundancy"` // "none", "hot_standby", "cold_standby"
}

// SoftwareComponent represents software components
type SoftwareComponent struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "os", "application", "middleware"
	Version     string `json:"version"`
	Criticality string `json:"criticality"`
}

// NetworkComponent represents network infrastructure
type NetworkComponent struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"` // "lan", "wan", "internet"
	Providers   []string `json:"providers,omitempty"`
	Redundancy  bool     `json:"redundancy"`
}

// TechnologyStrategy represents technology implementation strategies
// Clause 7.2.3: Technology - hot standby, warm standby, cold standby
type TechnologyStrategy struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "hot_standby", "warm_standby", "cold_standby", "cloud"
	Description string `json:"description"`
	Services    []string `json:"services,omitempty"`
}

// DataElement represents the data element of ATCN
// Clause 5.3: The elements of ATCN - Data: application data, voice data, other data types
type DataElement struct {
	Databases   []*Database   `json:"databases,omitempty"`
	Backups     []*Backup     `json:"backups,omitempty"`
	Strategies  []*DataStrategy `json:"strategies,omitempty"`
}

// Database represents a database component
type Database struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "relational", "nosql", "file_system"
	Size        int64  `json:"size_bytes"`
	Criticality string `json:"criticality"`
}

// Backup represents a backup configuration
type Backup struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Type        string        `json:"type"` // "full", "incremental", "differential"
	Frequency   time.Duration `json:"frequency"`
	Retention   time.Duration `json:"retention"`
	Location    string        `json:"location"` // "onsite", "offsite", "cloud"
}

// DataStrategy represents data management strategies
// Clause 6.4.2.4: Data - backup, storage, and recovery strategies
type DataStrategy struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "backup", "replication", "archiving"
	Description string `json:"description"`
	RPO         *RecoveryPointObjective `json:"rpo,omitempty"`
}

// ProcessesElement represents the processes element of ATCN
// Clause 5.3: The elements of ATCN - Processes: documentation and procedures
type ProcessesElement struct {
	Procedures  []*Procedure  `json:"procedures,omitempty"`
	Workflows   []*Workflow   `json:"workflows,omitempty"`
	Docs        []*Document   `json:"documents,omitempty"`
}

// Procedure represents documented procedures
type Procedure struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Steps       []string `json:"steps,omitempty"`
	Owner       string `json:"owner"`
	Frequency   string `json:"frequency"`
}

// Workflow represents operational workflows
type Workflow struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Steps       []*WorkflowStep `json:"steps,omitempty"`
}

// WorkflowStep represents a step in a workflow
type WorkflowStep struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Order       int      `json:"order"`
	Owner       string   `json:"owner"`
	Duration    time.Duration `json:"duration,omitempty"`
	Dependencies []string `json:"dependencies,omitempty"`
}

// Document represents documentation artifacts
type Document struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"` // "plan", "procedure", "guide", "report"
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Owner       string    `json:"owner"`
}

// SuppliersElement represents the suppliers element of ATCN
// Clause 5.3: The elements of ATCN - Suppliers: external service providers
type SuppliersElement struct {
	Suppliers   []*Supplier   `json:"suppliers,omitempty"`
	Contracts   []*Contract   `json:"contracts,omitempty"`
	Assessments []*SupplierAssessment `json:"assessments,omitempty"`
}

// Supplier represents an external service supplier
type Supplier struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"` // "telecom", "cloud", "maintenance", "power"
	Services    []string `json:"services,omitempty"`
	Contact     string `json:"contact"`
}

// Contract represents supplier contracts
type Contract struct {
	ID          string    `json:"id"`
	SupplierID  string    `json:"supplier_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"` // "sla", "support", "supply"
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	SLA         *SLA      `json:"sla,omitempty"`
}

// SLA represents Service Level Agreement
type SLA struct {
	ID          string             `json:"id"`
	Metrics     []*SLAMetric      `json:"metrics,omitempty"`
	Penalties   []*SLAPenalty     `json:"penalties,omitempty"`
}

// SLAMetric represents SLA performance metrics
type SLAMetric struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Target      float64 `json:"target"`
	Unit        string  `json:"unit"`
	Measurement string  `json:"measurement"` // "percentage", "time", "count"
}

// SLAPenalty represents SLA penalties
type SLAPenalty struct {
	ID          string  `json:"id"`
	Condition   string  `json:"condition"`
	Penalty     string  `json:"penalty"`
	Amount      float64 `json:"amount,omitempty"`
}

// SupplierAssessment represents supplier assessment results
type SupplierAssessment struct {
	SupplierID  string    `json:"supplier_id"`
	Date        time.Time `json:"date"`
	Score       float64   `json:"score"` // 0-100
	Findings    []string  `json:"findings,omitempty"`
	Recommendations []string `json:"recommendations,omitempty"`
	Approved    bool      `json:"approved"`
}
