package services

import (
	"context"
	"fmt"
	"time"

	"iso27031-sdk/models"
)

// DefaultOperationsService implements OperationsService
type DefaultOperationsService struct {
	validator ValidationService
}


// ImplementATCN implements selected ATCN strategies
// Clause 7.1: General - Implement strategies through systematic approach
func (o *DefaultOperationsService) ImplementATCN(ctx context.Context, atcn *models.ATCN) error {
	if atcn.Strategy == nil {
		return fmt.Errorf("no strategy defined for implementation")
	}

	// Implement strategy elements - Clause 7.2
	if err := o.ImplementStrategyElements(ctx, atcn); err != nil {
		return fmt.Errorf("failed to implement strategy elements: %w", err)
	}

	// Create and document plans - Clause 7.4
	if err := o.DocumentPlans(ctx, atcn); err != nil {
		return fmt.Errorf("failed to document plans: %w", err)
	}

	// Implement training programs - Clause 7.5
	if err := o.ManageTraining(ctx, atcn); err != nil {
		return fmt.Errorf("failed to manage training: %w", err)
	}

	// Establish document control - Clause 7.6
	return o.ControlDocuments(ctx, atcn)
}

// ImplementStrategyElements implements individual strategy elements
// Clause 7.2: Implementation of elements of strategies ATCN
func (o *DefaultOperationsService) ImplementStrategyElements(ctx context.Context, atcn *models.ATCN) error {
	strategy := atcn.Strategy

	// Implement technology elements - Clause 7.2.3
	if err := o.implementTechnologyElements(atcn, strategy); err != nil {
		return fmt.Errorf("failed to implement technology elements: %w", err)
	}

	// Implement data elements - Clause 7.2.4
	if err := o.implementDataElements(atcn, strategy); err != nil {
		return fmt.Errorf("failed to implement data elements: %w", err)
	}

	// Implement processes elements - Clause 7.2.5
	if err := o.implementProcessesElements(atcn, strategy); err != nil {
		return fmt.Errorf("failed to implement processes elements: %w", err)
	}

	// Implement suppliers elements - Clause 7.2.6
	return o.implementSuppliersElements(atcn, strategy)
}

func (o *DefaultOperationsService) implementTechnologyElements(atcn *models.ATCN, strategy *models.Strategy) error {
	atcn.Technology = &models.TechnologyElement{
		Hardware: []*models.HardwareComponent{
			{
				ID:          "hw-1",
				Name:        "Primary Server",
				Type:        "server",
				Location:    "site-primary",
				Redundancy:  "hot_standby",
			},
			{
				ID:          "hw-2",
				Name:        "Backup Server",
				Type:        "server",
				Location:    "site-backup",
				Redundancy:  "none",
			},
		},
		Software: []*models.SoftwareComponent{
			{
				ID:          "sw-1",
				Name:        "Web Server Software",
				Type:        "application",
				Version:     "2.4.0",
				Criticality: "critical",
			},
			{
				ID:          "sw-2",
				Name:        "Database System",
				Type:        "application",
				Version:     "13.0",
				Criticality: "critical",
			},
		},
		Network: &models.NetworkComponent{
			ID:        "net-1",
			Type:      "wan",
			Providers: []string{"ISP A", "ISP B"},
			Redundancy: true,
		},
		Strategies: []*models.TechnologyStrategy{
			{
				ID:          "tech-strategy-1",
				Name:        strategy.TechnologyStrategy.RecoveryType,
				Description: fmt.Sprintf("Implementation of %s recovery strategy", strategy.TechnologyStrategy.RecoveryType),
				Services:    []string{"service-1"},
			},
		},
	}
	return nil
}

func (o *DefaultOperationsService) implementDataElements(atcn *models.ATCN, strategy *models.Strategy) error {
	atcn.Data = &models.DataElement{
		Databases: []*models.Database{
			{
				ID:          "db-1",
				Name:        "Customer Database",
				Type:        "relational",
				Size:        100 * 1024 * 1024 * 1024, // 100GB
				Criticality: "critical",
			},
		},
		Backups: []*models.Backup{
			{
				ID:          "backup-1",
				Name:        "Daily Backup",
				Type:        "full",
				Frequency:   24 * time.Hour,
				Retention:   30 * 24 * time.Hour, // 30 days
				Location:    "offsite",
			},
		},
		Strategies: []*models.DataStrategy{
			{
				ID:          "data-strategy-1",
				Name:        "Comprehensive Data Protection",
				Type:        "backup",
				Description: fmt.Sprintf("Implementation of %s backup strategy", strategy.DataStrategy.BackupFrequency),
				RPO:         atcn.Services[0].RPO, // Use RPO from first service
			},
		},
	}
	return nil
}

func (o *DefaultOperationsService) implementProcessesElements(atcn *models.ATCN, strategy *models.Strategy) error {
	atcn.Processes = &models.ProcessesElement{
		Procedures: []*models.Procedure{
			{
				ID:          "proc-1",
				Name:        "Incident Response Procedure",
				Description: "Standard procedure for responding to ICT incidents",
				Owner:       "ATCN Coordinator",
				Frequency:   "as_needed",
				Steps: []string{
					"Detect and assess incident",
					"Notify response team",
					"Contain the incident",
					"Recover affected systems",
					"Document lessons learned",
				},
			},
		},
		Workflows: []*models.Workflow{
			{
				ID:          "workflow-1",
				Name:        "Disaster Recovery Workflow",
				Description: "End-to-end disaster recovery process",
				Steps: []*models.WorkflowStep{
					{
						ID:          "step-1",
						Name:        "Incident Declaration",
						Description: "Formal declaration of disaster",
						Order:       1,
						Owner:       "Management",
						Duration:    30 * time.Minute,
					},
					{
						ID:          "step-2",
						Name:        "Recovery Execution",
						Description: "Execute recovery procedures",
						Order:       2,
						Owner:       "IT Team",
						Duration:    4 * time.Hour,
						Dependencies: []string{"step-1"},
					},
				},
			},
		},
		Docs: []*models.Document{
			{
				ID:          "doc-1",
				Name:        "ATCN Policy Document",
				Type:        "plan",
				Version:     "1.0",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				Owner:       "ATCN Coordinator",
			},
		},
	}
	return nil
}

func (o *DefaultOperationsService) implementSuppliersElements(atcn *models.ATCN, strategy *models.Strategy) error {
	atcn.Suppliers = &models.SuppliersElement{
		Suppliers: []*models.Supplier{
			{
				ID:       "supplier-1",
				Name:     "Primary ISP",
				Type:     "telecom",
				Services: []string{"internet", "backup_internet"},
				Contact:  "support@isp1.com",
			},
			{
				ID:       "supplier-2",
				Name:     "Cloud Provider",
				Type:     "cloud",
				Services: []string{"backup_storage", "disaster_recovery"},
				Contact:  "support@cloudprovider.com",
			},
		},
		Contracts: []*models.Contract{
			{
				ID:          "contract-1",
				SupplierID:  "supplier-1",
				Name:        "Internet Services Agreement",
				Type:        "sla",
				StartDate:   time.Now(),
				EndDate:     time.Now().AddDate(2, 0, 0),
				SLA: &models.SLA{
					ID: "sla-1",
					Metrics: []*models.SLAMetric{
						{
							ID:          "sla-metric-1",
							Name:        "Uptime",
							Target:      99.9,
							Unit:        "percentage",
							Measurement: "percentage",
						},
					},
				},
			},
		},
	}
	return nil
}

// HandleIncident manages incident response
// Clause 7.3: Response to incidents - Confirm, control, contain, communicate
func (o *DefaultOperationsService) HandleIncident(ctx context.Context, incident *models.Incident) error {
	if incident == nil {
		return fmt.Errorf("incident cannot be nil")
	}

	// Validate incident data
	if errs := o.validator.ValidateIncident(incident); len(errs) > 0 {
		return fmt.Errorf("incident validation failed: %v", errs)
	}

	// Update incident status based on response actions
	incident.ResponseActions = append(incident.ResponseActions, &models.IncidentAction{
		ID:          fmt.Sprintf("action-%d", len(incident.ResponseActions)+1),
		Description: "Initial incident assessment completed",
		Type:        "detection",
		Timestamp:   time.Now(),
		Actor:       "ATCN Coordinator",
		Status:      "successful",
	})

	// Simulate incident resolution for demo
	if incident.Severity == "low" || incident.Severity == "medium" {
		incident.Status = "resolved"
		incident.ResolvedAt = time.Now()
		incident.Downtime = 2 * time.Hour
	}

	return nil
}

// DocumentPlans creates and maintains ATCN documentation
// Clause 7.4: Documents of the plan - Concise, accessible, flexible documentation
func (o *DefaultOperationsService) DocumentPlans(ctx context.Context, atcn *models.ATCN) error {
	atcn.Plans = []*models.Plan{
		{
			ID:          "plan-1",
			Name:        "ATCN Continuity Plan",
			Type:        "continuity",
			Version:     "1.0",
			Status:      "approved",
			Purpose:     "Ensure continuity of critical ICT services",
			Scope:       "All critical ICT services supporting business operations",
			Objectives: []string{
				"Minimize downtime of critical services",
				"Ensure data integrity during incidents",
				"Enable rapid recovery from disruptions",
			},
			ActivationCriteria: []*models.ActivationCriterion{
				{
					ID:          "activation-1",
					Description: "Service unavailable for more than 30 minutes",
					Type:        "automatic",
					Action:      "Notify response team",
				},
			},
			Roles: []*models.PlanRole{
				{
					ID:             "plan-role-1",
					Name:           "Incident Commander",
					Description:    "Overall responsibility for incident management",
					Responsibilities: []string{
						"Declare incident",
						"Coordinate response activities",
						"Communicate with stakeholders",
					},
				},
			},
			Procedures: []*models.PlanProcedure{
				{
					ID:          "plan-proc-1",
					Name:        "Service Recovery Procedure",
					Description: "Steps to recover affected services",
					Owner:       "IT Operations",
					Timeframe:   "within RTO",
					Steps: []*models.ProcedureStep{
						{
							ID:          "proc-step-1",
							Name:        "Assess Damage",
							Description: "Evaluate extent of service disruption",
							Order:       1,
							Owner:       "IT Operations",
							Duration:    30 * time.Minute,
						},
						{
							ID:          "proc-step-2",
							Name:        "Activate Recovery",
							Description: "Start recovery procedures",
							Order:       2,
							Owner:       "IT Operations",
							Duration:    2 * time.Hour,
							Dependencies: []string{"proc-step-1"},
						},
					},
				},
			},
			Contacts: []*models.Contact{
				{
					ID:          "contact-1",
					Name:        "ATCN Coordinator",
					Role:        "coordinator",
					PrimaryPhone: "+1234567890",
					Email:       "atcn@company.com",
					Available24x7: true,
				},
			},
			Resources: []*models.PlanResource{
				{
					ID:       "resource-1",
					Name:     "Backup Generator",
					Type:     "equipment",
					Quantity: 2,
					Location: "site-backup",
					Owner:    "Facilities",
				},
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			ApprovedBy: "Management",
			Owner:     "ATCN Coordinator",
		},
	}

	return nil
}

// ManageTraining implements training programs
// Clause 7.5: Program of awareness, competence and training
func (o *DefaultOperationsService) ManageTraining(ctx context.Context, atcn *models.ATCN) error {
	if atcn.People == nil {
		atcn.People = &models.PeopleElement{}
	}

	// Update training programs with implementation details
	for _, program := range atcn.People.Training {
		program.Duration = 16 * time.Hour // Extended for practical exercises
	}

	return nil
}

// ControlDocuments manages document control processes
// Clause 7.6: Control of documents - Ensure documents are approved, reviewed, current
func (o *DefaultOperationsService) ControlDocuments(ctx context.Context, atcn *models.ATCN) error {
	// Validate all documents have proper control information
	for _, plan := range atcn.Plans {
		if plan.Version == "" {
			plan.Version = "1.0"
		}
		if plan.CreatedAt.IsZero() {
			plan.CreatedAt = time.Now()
		}
		if plan.UpdatedAt.IsZero() {
			plan.UpdatedAt = time.Now()
		}
		if plan.Owner == "" {
			plan.Owner = "ATCN Coordinator"
		}
	}

	return nil
}
