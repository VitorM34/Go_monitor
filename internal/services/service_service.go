package services

import (
	"fmt"
	"service-monitor/internal/models"
	"service-monitor/internal/repositories"
	"time"

	"github.com/sirupsen/logrus"
)

type ServiceService struct {
	repo *repositories.ServiceRepository
}

func NewServiceService(repo *repositories.ServiceRepository) *ServiceService {
	return &ServiceService{repo: repo}
}

func (s *ServiceService) CreateService(req *models.CreateServiceRequest) (*models.Service, error) {
	// Validate request
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	service := &models.Service{
		Name:           req.Name,
		Type:           req.Type,
		Endpoint:       req.Endpoint,
		Interval:       req.Interval,
		Timeout:        req.Timeout,
		ExpectedStatus: req.ExpectedStatus,
	}

	// Set default expected status for HTTP services
	if service.Type == models.ServiceTypeHTTP && service.ExpectedStatus == 0 {
		service.ExpectedStatus = 200
	}

	if err := s.repo.Create(service); err != nil {
		return nil, fmt.Errorf("failed to create service: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"service_id": service.ID,
		"name":       service.Name,
		"type":       service.Type,
		"endpoint":   service.Endpoint,
	}).Info("Service created successfully")

	return service, nil
}

func (s *ServiceService) GetService(id int) (*models.Service, error) {
	service, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get service: %w", err)
	}
	return service, nil
}

func (s *ServiceService) GetAllServices() ([]models.Service, error) {
	services, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to get services: %w", err)
	}
	return services, nil
}

func (s *ServiceService) GetEnabledServices() ([]models.Service, error) {
	services, err := s.repo.GetEnabled()
	if err != nil {
		return nil, fmt.Errorf("failed to get enabled services: %w", err)
	}
	return services, nil
}

func (s *ServiceService) UpdateService(id int, req *models.UpdateServiceRequest) (*models.Service, error) {
	// Get existing service
	service, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	// Update fields if provided
	if req.Name != nil {
		service.Name = *req.Name
	}
	if req.Type != nil {
		service.Type = *req.Type
	}
	if req.Endpoint != nil {
		service.Endpoint = *req.Endpoint
	}
	if req.Interval != nil {
		service.Interval = *req.Interval
	}
	if req.Timeout != nil {
		service.Timeout = *req.Timeout
	}
	if req.ExpectedStatus != nil {
		service.ExpectedStatus = *req.ExpectedStatus
	}
	if req.Enabled != nil {
		service.Enabled = *req.Enabled
	}

	// Validate updated service
	if err := s.validateService(service); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	if err := s.repo.Update(service); err != nil {
		return nil, fmt.Errorf("failed to update service: %w", err)
	}

	logrus.WithField("service_id", id).Info("Service updated successfully")
	return service, nil
}

func (s *ServiceService) DeleteService(id int) error {
	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete service: %w", err)
	}

	logrus.WithField("service_id", id).Info("Service deleted successfully")
	return nil
}

func (s *ServiceService) UpdateServiceStatus(id int, status models.ServiceStatus) error {
	if err := s.repo.UpdateStatus(id, status, time.Now()); err != nil {
		return fmt.Errorf("failed to update service status: %w", err)
	}
	return nil
}

func (s *ServiceService) validateCreateRequest(req *models.CreateServiceRequest) error {
	if req.Name == "" {
		return fmt.Errorf("name is required")
	}
	if req.Endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	if req.Interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	if req.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if req.Timeout >= req.Interval {
		return fmt.Errorf("timeout must be less than interval")
	}

	// Validate service type
	switch req.Type {
	case models.ServiceTypeHTTP, models.ServiceTypeTCP, models.ServiceTypeGRPC:
		// Valid types
	default:
		return fmt.Errorf("invalid service type: %s", req.Type)
	}

	return nil
}

func (s *ServiceService) validateService(service *models.Service) error {
	if service.Name == "" {
		return fmt.Errorf("name is required")
	}
	if service.Endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	if service.Interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	if service.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if service.Timeout >= service.Interval {
		return fmt.Errorf("timeout must be less than interval")
	}

	// Validate service type
	switch service.Type {
	case models.ServiceTypeHTTP, models.ServiceTypeTCP, models.ServiceTypeGRPC:
		// Valid types
	default:
		return fmt.Errorf("invalid service type: %s", service.Type)
	}

	return nil
}
