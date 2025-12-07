package services

import (
	"fmt"
	"strings"

	"iso27031-sdk/models"
)

// DefaultValidationService implements ValidationService
type DefaultValidationService struct{}


// ValidateATCN validates ATCN structure and content
// Implements comprehensive validation based on standard requirements
func (v *DefaultValidationService) ValidateATCN(atcn *models.ATCN) []ValidationError {
	var errors []ValidationError

	// Validate basic ATCN structure - Clause 5.1
	if atcn == nil {
		errors = append(errors, ValidationError{
			Field:   "atcn",
			Message: "ATCN cannot be nil",
			Code:    "REQUIRED",
			Severity: "error",
		})
		return errors
	}

	if strings.TrimSpace(atcn.ID) == "" {
		errors = append(errors, ValidationError{
			Field:   "atcn.id",
			Message: "ATCN ID is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	if strings.TrimSpace(atcn.Name) == "" {
		errors = append(errors, ValidationError{
			Field:   "atcn.name",
			Message: "ATCN name is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate ATCN elements - Clause 5.3
	elementErrors := v.validateATCNElements(atcn)
	errors = append(errors, elementErrors...)

	// Validate strategy - Clause 6.4
	strategyErrors := v.validateStrategy(atcn.Strategy)
	errors = append(errors, strategyErrors...)

	// Validate services - Clause 6.3.2
	serviceErrors := v.validateServices(atcn.Services)
	errors = append(errors, serviceErrors...)

	// Validate plans - Clause 7.4
	planErrors := v.validatePlans(atcn.Plans)
	errors = append(errors, planErrors...)

	return errors
}

func (v *DefaultValidationService) validateATCNElements(atcn *models.ATCN) []ValidationError {
	var errors []ValidationError

	// Validate people element
	if atcn.People == nil {
		errors = append(errors, ValidationError{
			Field:   "atcn.people",
			Message: "People element is required for ATCN",
			Code:    "REQUIRED",
			Severity: "error",
		})
	} else {
		if len(atcn.People.Competencies) == 0 {
			errors = append(errors, ValidationError{
				Field:   "atcn.people.competencies",
				Message: "At least one competency must be defined",
				Code:    "MIN_LENGTH",
				Severity: "warning",
			})
		}
	}

	// Validate facilities element
	if atcn.Facilities == nil {
		errors = append(errors, ValidationError{
			Field:   "atcn.facilities",
			Message: "Facilities element is required for ATCN",
			Code:    "REQUIRED",
			Severity: "error",
		})
	} else {
		if len(atcn.Facilities.Sites) == 0 {
			errors = append(errors, ValidationError{
				Field:   "atcn.facilities.sites",
				Message: "At least one site must be defined",
				Code:    "MIN_LENGTH",
				Severity: "warning",
			})
		}
	}

	// Validate technology element
	if atcn.Technology == nil {
		errors = append(errors, ValidationError{
			Field:   "atcn.technology",
			Message: "Technology element is required for ATCN",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate data element
	if atcn.Data == nil {
		errors = append(errors, ValidationError{
			Field:   "atcn.data",
			Message: "Data element is required for ATCN",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate processes element
	if atcn.Processes == nil {
		errors = append(errors, ValidationError{
			Field:   "atcn.processes",
			Message: "Processes element is required for ATCN",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	return errors
}

func (v *DefaultValidationService) validateStrategy(strategy *models.Strategy) []ValidationError {
	var errors []ValidationError

	if strategy == nil {
		errors = append(errors, ValidationError{
			Field:   "atcn.strategy",
			Message: "ATCN strategy is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
		return errors
	}

	if strings.TrimSpace(strategy.Name) == "" {
		errors = append(errors, ValidationError{
			Field:   "atcn.strategy.name",
			Message: "Strategy name is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate strategy approval - Clause 6.5
	if strategy.ApprovedAt.IsZero() {
		errors = append(errors, ValidationError{
			Field:   "atcn.strategy.approved_at",
			Message: "Strategy must be approved by management",
			Code:    "APPROVAL_REQUIRED",
			Severity: "error",
		})
	}

	// Validate budget constraints - Clause 6.4.1
	if strategy.Budget == nil {
		errors = append(errors, ValidationError{
			Field:   "atcn.strategy.budget",
			Message: "Budget constraints must be defined",
			Code:    "REQUIRED",
			Severity: "warning",
		})
	}

	return errors
}

func (v *DefaultValidationService) validateServices(services []*models.CriticalService) []ValidationError {
	var errors []ValidationError

	if len(services) == 0 {
		errors = append(errors, ValidationError{
			Field:   "atcn.services",
			Message: "At least one critical service must be defined",
			Code:    "MIN_LENGTH",
			Severity: "warning",
		})
		return errors
	}

	for i, service := range services {
		serviceErrors := v.validateService(service, i)
		errors = append(errors, serviceErrors...)
	}

	return errors
}

func (v *DefaultValidationService) validateService(service *models.CriticalService, index int) []ValidationError {
	var errors []ValidationError
	prefix := fmt.Sprintf("atcn.services[%d]", index)

	if strings.TrimSpace(service.ID) == "" {
		errors = append(errors, ValidationError{
			Field:   prefix + ".id",
			Message: "Service ID is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	if strings.TrimSpace(service.Name) == "" {
		errors = append(errors, ValidationError{
			Field:   prefix + ".name",
			Message: "Service name is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate RTO - Clause 3.13
	if service.RTO == nil {
		errors = append(errors, ValidationError{
			Field:   prefix + ".rto",
			Message: "Recovery Time Objective (RTO) is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	} else {
		if service.RTO.Value <= 0 {
			errors = append(errors, ValidationError{
				Field:   prefix + ".rto.value",
				Message: "RTO value must be positive",
				Code:    "INVALID_VALUE",
				Severity: "error",
			})
		}
	}

	// Validate RPO - Clause 3.12
	if service.RPO == nil {
		errors = append(errors, ValidationError{
			Field:   prefix + ".rpo",
			Message: "Recovery Point Objective (RPO) is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	} else {
		if service.RPO.Value < 0 {
			errors = append(errors, ValidationError{
				Field:   prefix + ".rpo.value",
				Message: "RPO value must be non-negative",
				Code:    "INVALID_VALUE",
				Severity: "error",
			})
		}
	}

	return errors
}

func (v *DefaultValidationService) validatePlans(plans []*models.Plan) []ValidationError {
	var errors []ValidationError

	if len(plans) == 0 {
		errors = append(errors, ValidationError{
			Field:   "atcn.plans",
			Message: "At least one ATCN plan must be defined",
			Code:    "MIN_LENGTH",
			Severity: "warning",
		})
		return errors
	}

	for i, plan := range plans {
		planErrors := v.validatePlan(plan, i)
		errors = append(errors, planErrors...)
	}

	return errors
}

// ValidatePlan validates plan documents - Clause 7.4
func (v *DefaultValidationService) ValidatePlan(plan *models.Plan) []ValidationError {
	return v.validatePlan(plan, 0)
}

func (v *DefaultValidationService) validatePlan(plan *models.Plan, index int) []ValidationError {
	var errors []ValidationError
	prefix := fmt.Sprintf("atcn.plans[%d]", index)

	if plan == nil {
		errors = append(errors, ValidationError{
			Field:   prefix,
			Message: "Plan cannot be nil",
			Code:    "REQUIRED",
			Severity: "error",
		})
		return errors
	}

	if strings.TrimSpace(plan.ID) == "" {
		errors = append(errors, ValidationError{
			Field:   prefix + ".id",
			Message: "Plan ID is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	if strings.TrimSpace(plan.Name) == "" {
		errors = append(errors, ValidationError{
			Field:   prefix + ".name",
			Message: "Plan name is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate plan purpose and scope - Clause 7.4.2.a
	if strings.TrimSpace(plan.Purpose) == "" {
		errors = append(errors, ValidationError{
			Field:   prefix + ".purpose",
			Message: "Plan purpose is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	if strings.TrimSpace(plan.Scope) == "" {
		errors = append(errors, ValidationError{
			Field:   prefix + ".scope",
			Message: "Plan scope is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate activation criteria - Clause 7.4.2.c
	if len(plan.ActivationCriteria) == 0 {
		errors = append(errors, ValidationError{
			Field:   prefix + ".activation_criteria",
			Message: "At least one activation criterion must be defined",
			Code:    "MIN_LENGTH",
			Severity: "warning",
		})
	}

	// Validate roles and responsibilities
	if len(plan.Roles) == 0 {
		errors = append(errors, ValidationError{
			Field:   prefix + ".roles",
			Message: "Plan roles must be defined",
			Code:    "MIN_LENGTH",
			Severity: "warning",
		})
	}

	// Validate procedures
	if len(plan.Procedures) == 0 {
		errors = append(errors, ValidationError{
			Field:   prefix + ".procedures",
			Message: "Plan procedures must be defined",
			Code:    "MIN_LENGTH",
			Severity: "warning",
		})
	}

	return errors
}

// ValidateIncident validates incident data - Clause 7.3
func (v *DefaultValidationService) ValidateIncident(incident *models.Incident) []ValidationError {
	var errors []ValidationError

	if incident == nil {
		errors = append(errors, ValidationError{
			Field:   "incident",
			Message: "Incident cannot be nil",
			Code:    "REQUIRED",
			Severity: "error",
		})
		return errors
	}

	if strings.TrimSpace(incident.ID) == "" {
		errors = append(errors, ValidationError{
			Field:   "incident.id",
			Message: "Incident ID is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	if strings.TrimSpace(incident.Title) == "" {
		errors = append(errors, ValidationError{
			Field:   "incident.title",
			Message: "Incident title is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate severity levels
	validSeverities := []string{"critical", "high", "medium", "low"}
	if !v.contains(validSeverities, incident.Severity) {
		errors = append(errors, ValidationError{
			Field:   "incident.severity",
			Message: "Invalid severity level",
			Code:    "INVALID_VALUE",
			Severity: "error",
		})
	}

	// Validate timestamps
	if incident.DetectedAt.IsZero() {
		errors = append(errors, ValidationError{
			Field:   "incident.detected_at",
			Message: "Detection timestamp is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	if incident.ResolvedAt.IsZero() && incident.Status == "resolved" {
		errors = append(errors, ValidationError{
			Field:   "incident.resolved_at",
			Message: "Resolution timestamp required for resolved incidents",
			Code:    "REQUIRED",
			Severity: "warning",
		})
	}

	return errors
}

// ValidateAssessment validates assessment results
func (v *DefaultValidationService) ValidateAssessment(assessment *models.Assessment) []ValidationError {
	var errors []ValidationError

	if assessment == nil {
		errors = append(errors, ValidationError{
			Field:   "assessment",
			Message: "Assessment cannot be nil",
			Code:    "REQUIRED",
			Severity: "error",
		})
		return errors
	}

	if strings.TrimSpace(assessment.ID) == "" {
		errors = append(errors, ValidationError{
			Field:   "assessment.id",
			Message: "Assessment ID is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	if strings.TrimSpace(assessment.Name) == "" {
		errors = append(errors, ValidationError{
			Field:   "assessment.name",
			Message: "Assessment name is required",
			Code:    "REQUIRED",
			Severity: "error",
		})
	}

	// Validate assessment type
	validTypes := []string{"risk", "impact", "readiness", "compliance", "performance"}
	if !v.contains(validTypes, assessment.Type) {
		errors = append(errors, ValidationError{
			Field:   "assessment.type",
			Message: "Invalid assessment type",
			Code:    "INVALID_VALUE",
			Severity: "error",
		})
	}

	// Validate score range
	if assessment.Score < 0 || assessment.Score > 100 {
		errors = append(errors, ValidationError{
			Field:   "assessment.score",
			Message: "Assessment score must be between 0 and 100",
			Code:    "INVALID_RANGE",
			Severity: "error",
		})
	}

	return errors
}

// Helper function to check if slice contains string
func (v *DefaultValidationService) contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
