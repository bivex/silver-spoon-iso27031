package services

import (
	"context"
	"fmt"
	"time"

	"iso27031-sdk/models"
)

// DefaultPlanningService implements PlanningService
type DefaultPlanningService struct {
	validator ValidationService
}


// PlanATCN implements the overall planning process
// Clause 6.1: General - Planning establishes requirements and criteria for ATCN
func (p *DefaultPlanningService) PlanATCN(ctx context.Context, atcn *models.ATCN) error {
	if atcn == nil {
		return fmt.Errorf("ATCN cannot be nil")
	}

	// Step 1: Define resources - Clause 6.2
	if err := p.DefineResources(ctx, atcn); err != nil {
		return fmt.Errorf("failed to define resources: %w", err)
	}

	// Step 2: Define requirements - Clause 6.3
	if err := p.DefineRequirements(ctx, atcn); err != nil {
		return fmt.Errorf("failed to define requirements: %w", err)
	}

	// Step 3: Determine strategies - Clause 6.4
	if err := p.DetermineStrategies(ctx, atcn); err != nil {
		return fmt.Errorf("failed to determine strategies: %w", err)
	}

	// Step 4: Define performance criteria - Clause 6.7
	if err := p.DefinePerformanceCriteria(ctx, atcn); err != nil {
		return fmt.Errorf("failed to define performance criteria: %w", err)
	}

	// Step 5: Get management approval - Clause 6.5
	return p.ApproveStrategy(ctx, atcn)
}

// DefineResources identifies and allocates necessary resources
// Clause 6.2: Resources - Organization should define and provide necessary resources
func (p *DefaultPlanningService) DefineResources(ctx context.Context, atcn *models.ATCN) error {
	// Initialize people resources - Clause 6.2.2
	atcn.People = &models.PeopleElement{
		Competencies: []*models.Competency{
			{
				ID:          "competency-1",
				Name:        "ATCN Planning",
				Description: "Ability to plan and implement ATCN measures",
				Level:       "intermediate",
				Required:    true,
			},
			{
				ID:          "competency-2",
				Name:        "Incident Response",
				Description: "Skills to respond to ICT incidents",
				Level:       "advanced",
				Required:    true,
			},
		},
		Training: []*models.TrainingProgram{
			{
				ID:          "training-1",
				Name:        "ATCN Fundamentals",
				Description: "Basic ATCN principles and practices",
				Duration:    8 * time.Hour,
				Frequency:   "annual",
				TargetRoles: []string{"IT Staff", "Management"},
			},
		},
		Roles: []*models.Role{
			{
				ID:             "role-1",
				Name:           "ATCN Coordinator",
				Description:    "Coordinates ATCN activities",
				Responsibilities: []string{
					"Develop ATCN plans",
					"Coordinate incident response",
					"Monitor ATCN performance",
				},
				Competencies: []string{"competency-1", "competency-2"},
			},
		},
	}

	// Initialize facilities resources - Clause 6.2.2
	atcn.Facilities = &models.FacilitiesElement{
		Sites: []*models.Site{
			{
				ID:       "site-primary",
				Name:     "Primary Data Center",
				Type:     "primary",
				Capacity: "high",
				Status:   "active",
			},
			{
				ID:       "site-backup",
				Name:     "Backup Data Center",
				Type:     "backup",
				Capacity: "medium",
				Status:   "standby",
			},
		},
	}

	return nil
}

// DefineRequirements determines ATCN requirements based on business needs
// Clause 6.3: Definition of requirements - Based on business continuity objectives
func (p *DefaultPlanningService) DefineRequirements(ctx context.Context, atcn *models.ATCN) error {
	// Create critical services based on business requirements
	atcn.Services = []*models.CriticalService{
		{
			ID:          "service-1",
			Name:        "Customer Portal",
			Description: "Web-based customer interaction platform",
			RTO: &models.RecoveryTimeObjective{
				Value:       4 * time.Hour,
				Unit:        "hours",
				Priority:    "critical",
				Justification: "Direct revenue impact",
			},
			RPO: &models.RecoveryPointObjective{
				Value:       1 * time.Hour,
				Unit:        "hours",
				DataLoss:    "minimal",
				Justification: "Transactional data integrity",
			},
			Components: []*models.Component{
				{
					ID:          "comp-1",
					Name:        "Web Server",
					Type:        "hardware",
					Description: "Application server hosting customer portal",
					Criticality: "critical",
				},
				{
					ID:          "comp-2",
					Name:        "Database",
					Type:        "software",
					Description: "Customer data storage",
					Criticality: "critical",
				},
			},
		},
	}

	// Assess risks for each service - Clause 6.3.2
	for _, service := range atcn.Services {
		service.RiskAssessment = &models.RiskAssessment{
			ServiceID: service.ID,
			Threats: []*models.Threat{
				{
					ID:          "threat-1",
					Name:        "Power Failure",
					Description: "Complete loss of electrical power",
					Category:    "environmental",
					Probability: "medium",
				},
				{
					ID:          "threat-2",
					Name:        "Cyber Attack",
					Description: "Malicious intrusion into systems",
					Category:    "malicious",
					Probability: "low",
				},
			},
			Vulnerabilities: []*models.Vulnerability{
				{
					ID:          "vuln-1",
					Name:        "Single Point of Failure",
					Description: "No redundant systems",
					Severity:    "high",
				},
			},
			Mitigations: []*models.Mitigation{
				{
					ID:          "mitigation-1",
					Description: "Implement redundant power supplies",
					Type:        "preventive",
					Status:      "planned",
				},
			},
			ResidualRisk: "medium",
		}
	}

	return nil
}

// DetermineStrategies evaluates and selects ATCN strategies
// Clause 6.4: Determination of options of strategy - Evaluate based on requirements and constraints
func (p *DefaultPlanningService) DetermineStrategies(ctx context.Context, atcn *models.ATCN) error {
	atcn.Strategy = &models.Strategy{
		ID:          "strategy-1",
		Name:        "Comprehensive ATCN Strategy",
		Description: "Multi-layered approach covering all ATCN elements",
		CreatedAt:   time.Now(),

		// People strategy - Clause 6.4.2.1
		PeopleStrategy: &models.PeopleStrategy{
			CompetencyDevelopment: "training",
			KnowledgeRetention:    "documentation",
			TeamStructure:         "dedicated",
		},

		// Facilities strategy - Clause 6.4.2.2
		FacilitiesStrategy: &models.FacilitiesStrategy{
			PrimarySite:      "site-primary",
			AlternativeSites: []string{"site-backup"},
			MobileFacilities: false,
			RemoteWork:       true,
		},

		// Technology strategy - Clause 6.4.2.3
		TechnologyStrategy: &models.TechStrategy{
			RecoveryType:    "warm_standby",
			AutomationLevel: "semi_automatic",
			Scalability:     "elastic",
			CloudAdoption:   "hybrid",
		},

		// Data strategy - Clause 6.4.2.4
		DataStrategy: &models.DataMgmtStrategy{
			BackupFrequency:    "hourly",
			StorageType:        "hybrid",
			Encryption:         true,
			DataClassification: "detailed",
		},

		// Processes strategy - Clause 6.4.2.5
		ProcessesStrategy: &models.ProcessesStrategy{
			DocumentationLevel: "comprehensive",
			AutomationLevel:    "semi_automatic",
			TestingFrequency:   "quarterly",
		},

		// Suppliers strategy - Clause 6.4.2.6
		SuppliersStrategy: &models.SuppliersStrategy{
			Diversification: "dual",
			ContractType:    "comprehensive",
			MonitoringLevel: "detailed",
		},

		Approach:     "comprehensive",
		Priority:     "critical_first",
		RiskAppetite: "low",
		Budget: &models.BudgetConstraint{
			TotalBudget:     500000.0,
			Currency:        "USD",
			AnnualBudget:    100000.0,
			ContingencyFund: 50000.0,
		},
		Timeline: &models.TimelineConstraint{
			StartDate:         time.Now(),
			TargetCompletion:  time.Now().AddDate(1, 0, 0),
			CriticalPath:      "infrastructure_setup",
		},
	}

	return nil
}

// ApproveStrategy gets management approval for selected strategies
// Clause 6.5: Approval/Firma - Management approval required for strategy implementation
func (p *DefaultPlanningService) ApproveStrategy(ctx context.Context, atcn *models.ATCN) error {
	if atcn.Strategy == nil {
		return fmt.Errorf("no strategy defined for approval")
	}

	// In a real implementation, this would involve workflow approval processes
	// For this SDK, we'll simulate approval
	atcn.Strategy.ApprovedAt = time.Now()

	return nil
}

// DefinePerformanceCriteria establishes performance measurement criteria
// Clause 6.7: Criteria of performance - Define measurable criteria for ATCN effectiveness
func (p *DefaultPlanningService) DefinePerformanceCriteria(ctx context.Context, atcn *models.ATCN) error {
	atcn.PerformanceCriteria = &models.PerformanceCriteria{
		ID:          "criteria-1",
		Name:        "ATCN Performance Criteria",
		Description: "Key performance indicators for ATCN effectiveness",
		CreatedAt:   time.Now(),
		Scope:       "organization",
		Metrics: []*models.PerformanceMetric{
			{
				ID:          "metric-1",
				Name:        "Recovery Time Achievement",
				Description: "Percentage of incidents recovered within RTO",
				Type:        "quantitative",
				Unit:        "percentage",
				Formula:     "(incidents_recovered_within_rto / total_incidents) * 100",
			},
			{
				ID:          "metric-2",
				Name:        "Mean Time Between Failures",
				Description: "Average time between system failures",
				Type:        "quantitative",
				Unit:        "hours",
			},
			{
				ID:          "metric-3",
				Name:        "Plan Completeness",
				Description: "Completeness of ATCN documentation",
				Type:        "qualitative",
				Unit:        "score",
			},
		},
		Thresholds: []*models.PerformanceThreshold{
			{
				ID:       "threshold-1",
				MetricID: "metric-1",
				Name:     "Recovery Time Target",
				Value:    95.0,
				Operator: ">=",
				Severity: "critical",
			},
			{
				ID:       "threshold-2",
				MetricID: "metric-2",
				Name:     "MTBF Minimum",
				Value:    720.0, // 30 days in hours
				Operator: ">=",
				Severity: "warning",
			},
		},
	}

	return nil
}
