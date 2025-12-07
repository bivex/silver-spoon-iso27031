package services

import (
	"context"

	"iso27031-sdk/models"
)

// PlanningService handles ATCN planning activities
// Clause 6: Planning of ATCN
type PlanningService interface {
	// PlanATCN implements the overall planning process
	// Clause 6.1: General planning objectives
	PlanATCN(ctx context.Context, atcn *models.ATCN) error

	// DefineResources identifies and allocates necessary resources
	// Clause 6.2: Resources
	DefineResources(ctx context.Context, atcn *models.ATCN) error

	// DefineRequirements determines ATCN requirements
	// Clause 6.3: Definition of requirements
	DefineRequirements(ctx context.Context, atcn *models.ATCN) error

	// DetermineStrategies evaluates and selects ATCN strategies
	// Clause 6.4: Determination of options of strategy
	DetermineStrategies(ctx context.Context, atcn *models.ATCN) error

	// ApproveStrategy gets management approval for selected strategies
	// Clause 6.5: Approval/Signature
	ApproveStrategy(ctx context.Context, atcn *models.ATCN) error

	// DefinePerformanceCriteria establishes performance measurement criteria
	// Clause 6.7: Criteria of performance of ICT readiness
	DefinePerformanceCriteria(ctx context.Context, atcn *models.ATCN) error
}

// OperationsService handles ATCN implementation and operations
// Clause 7: Implementation and operations
type OperationsService interface {
	// ImplementATCN implements selected ATCN strategies
	// Clause 7.1: General implementation requirements
	ImplementATCN(ctx context.Context, atcn *models.ATCN) error

	// ImplementStrategyElements implements individual strategy elements
	// Clause 7.2: Implementation of elements of strategies ATCN
	ImplementStrategyElements(ctx context.Context, atcn *models.ATCN) error

	// HandleIncident manages incident response
	// Clause 7.3: Response to incidents
	HandleIncident(ctx context.Context, incident *models.Incident) error

	// DocumentPlans creates and maintains ATCN documentation
	// Clause 7.4: Documents of the plan of ATCN
	DocumentPlans(ctx context.Context, atcn *models.ATCN) error

	// ManageTraining implements training programs
	// Clause 7.5: Program of awareness, competence and training
	ManageTraining(ctx context.Context, atcn *models.ATCN) error

	// ControlDocuments manages document control processes
	// Clause 7.6: Control of documents
	ControlDocuments(ctx context.Context, atcn *models.ATCN) error
}

// MonitoringService handles monitoring and review activities
// Clause 8: Monitoring and review
type MonitoringService interface {
	// MonitorATCN implements ongoing monitoring processes
	// Clause 8.1: Maintenance of ATCN
	MonitorATCN(ctx context.Context, atcn *models.ATCN) error

	// ConductInternalAudit performs internal ATCN audits
	// Clause 8.2: Internal audit of ATCN
	ConductInternalAudit(ctx context.Context, atcn *models.ATCN) (*models.Assessment, error)

	// ConductManagementReview performs management reviews
	// Clause 8.3: Review of management
	ConductManagementReview(ctx context.Context, atcn *models.ATCN) (*models.Assessment, error)

	// MeasurePerformance monitors performance against criteria
	// Clause 8.4: Measurement of criteria of performance
	MeasurePerformance(ctx context.Context, atcn *models.ATCN) (*models.Assessment, error)
}

// ImprovementService handles improvement activities
// Clause 9: Improvement of ATCN
type ImprovementService interface {
	// ImproveATCN implements continuous improvement processes
	// Clause 9.1: Continuous improvement
	ImproveATCN(ctx context.Context, atcn *models.ATCN) error

	// ImplementCorrectiveActions addresses nonconformities
	// Clause 9.2: Corrective action
	ImplementCorrectiveActions(ctx context.Context, findings []*models.AssessmentFinding) error

	// ImplementPreventiveActions prevents potential issues
	// Clause 9.3: Preventive action
	ImplementPreventiveActions(ctx context.Context, risks []*models.Threat) error
}

// ValidationService provides validation capabilities
type ValidationService interface {
	// ValidateATCN validates ATCN structure and content
	ValidateATCN(atcn *models.ATCN) []ValidationError

	// ValidatePlan validates plan documents
	ValidatePlan(plan *models.Plan) []ValidationError

	// ValidateIncident validates incident data
	ValidateIncident(incident *models.Incident) []ValidationError

	// ValidateAssessment validates assessment results
	ValidateAssessment(assessment *models.Assessment) []ValidationError
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Code    string `json:"code"`
	Severity string `json:"severity"` // "error", "warning", "info"
}

// Service constructors
func NewPlanningService() PlanningService {
	return &DefaultPlanningService{
		validator: NewValidationService(),
	}
}

func NewOperationsService() OperationsService {
	return &DefaultOperationsService{
		validator: NewValidationService(),
	}
}

func NewMonitoringService() MonitoringService {
	return &DefaultMonitoringService{
		validator: NewValidationService(),
	}
}

func NewImprovementService() ImprovementService {
	return &DefaultImprovementService{
		validator: NewValidationService(),
	}
}

func NewValidationService() ValidationService {
	return &DefaultValidationService{}
}
