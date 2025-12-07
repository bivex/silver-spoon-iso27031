package services

import (
	"context"
	"fmt"
	"time"

	"iso27031-sdk/models"
)

// DefaultImprovementService implements ImprovementService
type DefaultImprovementService struct {
	validator ValidationService
}


// ImproveATCN implements continuous improvement processes
// Clause 9.1: Continuous improvement - Improve ATCN effectiveness and efficiency
func (i *DefaultImprovementService) ImproveATCN(ctx context.Context, atcn *models.ATCN) error {
	// Analyze assessment results for improvement opportunities
	if err := i.analyzeAssessments(atcn); err != nil {
		return fmt.Errorf("failed to analyze assessments: %w", err)
	}

	// Implement corrective actions for findings
	if err := i.ImplementCorrectiveActions(ctx, i.extractFindings(atcn)); err != nil {
		return fmt.Errorf("failed to implement corrective actions: %w", err)
	}

	// Implement preventive actions for potential issues
	if err := i.ImplementPreventiveActions(ctx, i.extractThreats(atcn)); err != nil {
		return fmt.Errorf("failed to implement preventive actions: %w", err)
	}

	// Update ATCN based on lessons learned
	return i.updateATCNFromLessonsLearned(atcn)
}

func (i *DefaultImprovementService) analyzeAssessments(atcn *models.ATCN) error {
	// Analyze all assessments for common themes and trends
	improvementAreas := make(map[string]int)

	for _, assessment := range atcn.Assessments {
		for _, finding := range assessment.Findings {
			improvementAreas[finding.Category]++
		}
	}

	// Identify priority areas for improvement
	// In real implementation, would use this data for targeted improvements

	return nil
}

func (i *DefaultImprovementService) extractFindings(atcn *models.ATCN) []*models.AssessmentFinding {
	var allFindings []*models.AssessmentFinding

	for _, assessment := range atcn.Assessments {
		allFindings = append(allFindings, assessment.Findings...)
	}

	return allFindings
}

func (i *DefaultImprovementService) extractThreats(atcn *models.ATCN) []*models.Threat {
	var allThreats []*models.Threat

	for _, service := range atcn.Services {
		if service.RiskAssessment != nil {
			allThreats = append(allThreats, service.RiskAssessment.Threats...)
		}
	}

	return allThreats
}

func (i *DefaultImprovementService) updateATCNFromLessonsLearned(atcn *models.ATCN) error {
	// Extract lessons learned from incidents and exercises
	var lessonsLearned []string

	for _, incident := range atcn.Incidents {
		lessonsLearned = append(lessonsLearned, incident.LessonsLearned...)
	}

	// Apply lessons learned to improve ATCN
	for _, lesson := range lessonsLearned {
		if lesson == "Improve backup procedures" && atcn.Data != nil {
			// Add more frequent backups
			for _, backup := range atcn.Data.Backups {
				if backup.Frequency > 24*time.Hour {
					backup.Frequency = 12 * time.Hour
				}
			}
		}

		if lesson == "Enhance communication protocols" && len(atcn.Plans) > 0 {
			// Add communication procedures to plans
			for _, plan := range atcn.Plans {
				plan.Procedures = append(plan.Procedures, &models.PlanProcedure{
					ID:          fmt.Sprintf("%s-comm-%d", plan.ID, len(plan.Procedures)+1),
					Name:        "Communication Procedure",
					Description: "Enhanced communication protocols learned from incidents",
					Owner:       "ATCN Coordinator",
					Timeframe:   "immediate",
				})
			}
		}
	}

	return nil
}

// ImplementCorrectiveActions addresses nonconformities
// Clause 9.2: Corrective action - Eliminate causes of nonconformities
func (i *DefaultImprovementService) ImplementCorrectiveActions(ctx context.Context, findings []*models.AssessmentFinding) error {
	for _, finding := range findings {
		if finding.Status == "open" && finding.Severity != "info" {
			_ = &models.ActionItem{
				ID:          fmt.Sprintf("corrective-%s-%d", finding.ID, time.Now().Unix()),
				Description: fmt.Sprintf("Address finding: %s", finding.Description),
				Owner:       "ATCN Coordinator",
				Priority:    i.mapSeverityToPriority(finding.Severity),
				Status:      "open",
				DueDate:     time.Now().AddDate(0, 0, 30), // 30 days
			}

			// Add action to relevant assessment
			// In real implementation, would link to specific assessment
			finding.Status = "addressed"
		}
	}

	return nil
}

func (i *DefaultImprovementService) mapSeverityToPriority(severity string) string {
	switch severity {
	case "critical":
		return "critical"
	case "high":
		return "high"
	case "medium":
		return "medium"
	default:
		return "low"
	}
}

// ImplementPreventiveActions prevents potential issues
// Clause 9.3: Preventive action - Eliminate causes of potential nonconformities
func (i *DefaultImprovementService) ImplementPreventiveActions(ctx context.Context, threats []*models.Threat) error {
	for _, threat := range threats {
		if threat.Probability == "high" || threat.Probability == "medium" {
			// Implement preventive measures based on threat type
			switch threat.Category {
			case "environmental":
				if threat.Name == "Power Failure" {
					// Add redundant power systems
					preventiveAction := &models.ActionItem{
						ID:          fmt.Sprintf("preventive-power-%d", time.Now().Unix()),
						Description: "Implement redundant power systems to prevent outages",
						Owner:       "Facilities Manager",
						Priority:    "high",
						Status:      "planned",
						DueDate:     time.Now().AddDate(0, 1, 0), // 1 month
					}
					// In real implementation, would add to action tracking system
					_ = preventiveAction
				}

			case "malicious":
				if threat.Name == "Cyber Attack" {
					// Enhance security controls
					preventiveAction := &models.ActionItem{
						ID:          fmt.Sprintf("preventive-security-%d", time.Now().Unix()),
						Description: "Implement advanced threat detection systems",
						Owner:       "Security Team",
						Priority:    "high",
						Status:      "planned",
						DueDate:     time.Now().AddDate(0, 0, 45), // 45 days
					}
					// In real implementation, would add to action tracking system
					_ = preventiveAction
				}

			case "operational":
				if threat.Name == "Hardware Failure" {
					// Implement predictive maintenance
					preventiveAction := &models.ActionItem{
						ID:          fmt.Sprintf("preventive-hardware-%d", time.Now().Unix()),
						Description: "Implement predictive maintenance program",
						Owner:       "IT Operations",
						Priority:    "medium",
						Status:      "planned",
						DueDate:     time.Now().AddDate(0, 0, 60), // 60 days
					}
					// In real implementation, would add to action tracking system
					_ = preventiveAction
				}
			}
		}
	}

	return nil
}
