package services

import (
	"fmt"
	"service-monitor/internal/models"
	"service-monitor/internal/repositories"
	"time"

	"github.com/sirupsen/logrus"
)

type IncidentService struct {
	repo *repositories.IncidentRepository
}

func NewIncidentService(repo *repositories.IncidentRepository) *IncidentService {
	return &IncidentService{repo: repo}
}

func (s *IncidentService) CreateIncident(serviceID int, title, description string, severity models.IncidentSeverity) (*models.Incident, error) {
	// Check if there's already an open incident for this service
	existingIncident, err := s.repo.GetOpenByServiceID(serviceID)
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing incident: %w", err)
	}

	if existingIncident != nil {
		logrus.WithFields(logrus.Fields{
			"service_id":  serviceID,
			"incident_id": existingIncident.ID,
		}).Debug("Open incident already exists for service")
		return existingIncident, nil
	}

	incident := &models.Incident{
		ServiceID:   serviceID,
		Title:       title,
		Description: description,
		Severity:    severity,
		StartedAt:   time.Now(),
	}

	if err := s.repo.Create(incident); err != nil {
		return nil, fmt.Errorf("failed to create incident: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"incident_id": incident.ID,
		"service_id":  serviceID,
		"severity":    severity,
	}).Info("Incident created")

	return incident, nil
}

func (s *IncidentService) GetIncident(id int) (*models.Incident, error) {
	incident, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get incident: %w", err)
	}
	return incident, nil
}

func (s *IncidentService) GetAllIncidents(limit int) ([]models.Incident, error) {
	if limit <= 0 {
		limit = 50
	}

	incidents, err := s.repo.GetAll(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get incidents: %w", err)
	}
	return incidents, nil
}

func (s *IncidentService) GetIncidentsByServiceID(serviceID int, limit int) ([]models.Incident, error) {
	if limit <= 0 {
		limit = 20
	}

	incidents, err := s.repo.GetByServiceID(serviceID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get incidents by service: %w", err)
	}
	return incidents, nil
}

func (s *IncidentService) GetOpenIncident(serviceID int) (*models.Incident, error) {
	incident, err := s.repo.GetOpenByServiceID(serviceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get open incident: %w", err)
	}
	return incident, nil
}

func (s *IncidentService) ResolveIncident(id int) error {
	if err := s.repo.Resolve(id); err != nil {
		return fmt.Errorf("failed to resolve incident: %w", err)
	}

	logrus.WithField("incident_id", id).Info("Incident resolved")
	return nil
}

func (s *IncidentService) UpdateIncident(incident *models.Incident) error {
	if err := s.repo.Update(incident); err != nil {
		return fmt.Errorf("failed to update incident: %w", err)
	}

	logrus.WithField("incident_id", incident.ID).Info("Incident updated")
	return nil
}

func (s *IncidentService) DetermineSeverity(consecutiveFailures int, avgLatency float64) models.IncidentSeverity {
	// Simple severity determination logic
	if consecutiveFailures >= 5 {
		return models.IncidentSeverityCritical
	} else if consecutiveFailures >= 3 {
		return models.IncidentSeverityHigh
	} else if avgLatency > 5000 { // 5 seconds
		return models.IncidentSeverityMedium
	}
	return models.IncidentSeverityLow
}
