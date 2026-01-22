package services

import (
	"fmt"
	"service-monitor/internal/models"
	"service-monitor/internal/repositories"

	"github.com/sirupsen/logrus"
)

type HealthCheckService struct {
	repo *repositories.HealthCheckRepository
}

func NewHealthCheckService(repo *repositories.HealthCheckRepository) *HealthCheckService {
	return &HealthCheckService{repo: repo}
}

func (s *HealthCheckService) CreateHealthCheck(healthCheck *models.HealthCheck) error {
	if err := s.repo.Create(healthCheck); err != nil {
		return fmt.Errorf("failed to create health check: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"service_id": healthCheck.ServiceID,
		"status":     healthCheck.Status,
		"latency":    healthCheck.Latency,
	}).Debug("Health check created")

	return nil
}

func (s *HealthCheckService) GetHealthChecksByServiceID(serviceID int, limit int) ([]models.HealthCheck, error) {
	if limit <= 0 {
		limit = 100
	}

	healthChecks, err := s.repo.GetByServiceID(serviceID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get health checks: %w", err)
	}

	return healthChecks, nil
}

func (s *HealthCheckService) GetMetrics() ([]models.Metric, error) {
	metrics, err := s.repo.GetMetrics()
	if err != nil {
		return nil, fmt.Errorf("failed to get metrics: %w", err)
	}

	return metrics, nil
}

func (s *HealthCheckService) GetLatestHealthCheck(serviceID int) (*models.HealthCheck, error) {
	healthCheck, err := s.repo.GetLatestByServiceID(serviceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest health check: %w", err)
	}

	return healthCheck, nil
}
