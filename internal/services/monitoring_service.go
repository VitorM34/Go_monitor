package services

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"service-monitor/internal/models"
	"time"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type MonitoringService struct {
	serviceService     *ServiceService
	healthCheckService *HealthCheckService
	incidentService    *IncidentService
	alertService       *AlertService
}

func NewMonitoringService(
	serviceService *ServiceService,
	healthCheckService *HealthCheckService,
	incidentService *IncidentService,
	alertService *AlertService,
) *MonitoringService {
	return &MonitoringService{
		serviceService:     serviceService,
		healthCheckService: healthCheckService,
		incidentService:    incidentService,
		alertService:       alertService,
	}
}

func (s *MonitoringService) CheckService(ctx context.Context, service *models.Service) (*models.HealthCheck, error) {
	start := time.Now()

	var status models.HealthCheckStatus
	var errorMsg *string

	switch service.Type {
	case models.ServiceTypeHTTP:
		err := s.checkHTTP(ctx, service)
		if err != nil {
			status = models.HealthCheckStatusFailure
			msg := err.Error()
			errorMsg = &msg
		} else {
			status = models.HealthCheckStatusSuccess
		}
	case models.ServiceTypeTCP:
		err := s.checkTCP(ctx, service)
		if err != nil {
			status = models.HealthCheckStatusFailure
			msg := err.Error()
			errorMsg = &msg
		} else {
			status = models.HealthCheckStatusSuccess
		}
	case models.ServiceTypeGRPC:
		err := s.checkGRPC(ctx, service)
		if err != nil {
			status = models.HealthCheckStatusFailure
			msg := err.Error()
			errorMsg = &msg
		} else {
			status = models.HealthCheckStatusSuccess
		}
	default:
		status = models.HealthCheckStatusFailure
		msg := fmt.Sprintf("unsupported service type: %s", service.Type)
		errorMsg = &msg
	}

	latency := time.Since(start).Milliseconds()

	healthCheck := &models.HealthCheck{
		ServiceID: service.ID,
		Status:    status,
		Latency:   latency,
		Error:     errorMsg,
		Timestamp: time.Now(),
	}

	// Save health check
	if err := s.healthCheckService.CreateHealthCheck(healthCheck); err != nil {
		logrus.WithError(err).WithField("service_id", service.ID).Error("Failed to save health check")
	}

	// Update service status and handle incidents
	s.updateServiceStatus(service, healthCheck)

	return healthCheck, nil
}

func (s *MonitoringService) checkHTTP(ctx context.Context, service *models.Service) error {
	client := &http.Client{
		Timeout: time.Duration(service.Timeout) * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", service.Endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if service.ExpectedStatus > 0 && resp.StatusCode != service.ExpectedStatus {
		return fmt.Errorf("unexpected status code: got %d, expected %d", resp.StatusCode, service.ExpectedStatus)
	}

	return nil
}

func (s *MonitoringService) checkTCP(ctx context.Context, service *models.Service) error {
	dialer := &net.Dialer{
		Timeout: time.Duration(service.Timeout) * time.Second,
	}

	conn, err := dialer.DialContext(ctx, "tcp", service.Endpoint)
	if err != nil {
		return fmt.Errorf("tcp connection failed: %w", err)
	}
	defer conn.Close()

	return nil
}

func (s *MonitoringService) checkGRPC(ctx context.Context, service *models.Service) error {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(service.Timeout)*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, service.Endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("grpc connection failed: %w", err)
	}
	defer conn.Close()

	// Simple connection test - in production you might want to call a health check method
	return nil
}

func (s *MonitoringService) updateServiceStatus(service *models.Service, healthCheck *models.HealthCheck) {
	var newStatus models.ServiceStatus

	if healthCheck.Status == models.HealthCheckStatusSuccess {
		newStatus = models.ServiceStatusUp

		// Check if there's an open incident to resolve
		if incident, err := s.incidentService.GetOpenIncident(service.ID); err == nil && incident != nil {
			if err := s.incidentService.ResolveIncident(incident.ID); err != nil {
				logrus.WithError(err).WithField("incident_id", incident.ID).Error("Failed to resolve incident")
			} else {
				// Send recovery alert
				message := fmt.Sprintf("🟢 Service '%s' has recovered", service.Name)
				s.alertService.CreateAlert(incident.ID, models.AlertTypeSlack, "", message)
			}
		}
	} else {
		// Determine if this is a degraded or down status
		if healthCheck.Latency > 5000 { // 5 seconds
			newStatus = models.ServiceStatusDegraded
		} else {
			newStatus = models.ServiceStatusDown
		}

		// Check if we need to create an incident
		s.handleServiceFailure(service, healthCheck)
	}

	// Update service status
	if err := s.serviceService.UpdateServiceStatus(service.ID, newStatus); err != nil {
		logrus.WithError(err).WithField("service_id", service.ID).Error("Failed to update service status")
	}
}

func (s *MonitoringService) handleServiceFailure(service *models.Service, healthCheck *models.HealthCheck) {
	// Check if there's already an open incident
	incident, err := s.incidentService.GetOpenIncident(service.ID)
	if err != nil {
		logrus.WithError(err).WithField("service_id", service.ID).Error("Failed to check for open incident")
		return
	}

	if incident != nil {
		// Incident already exists, no need to create a new one
		return
	}

	// Determine severity based on recent failures
	severity := s.determineSeverity(service.ID)

	// Create incident
	title := fmt.Sprintf("Service '%s' is experiencing issues", service.Name)
	description := fmt.Sprintf("Service check failed with error: %s", *healthCheck.Error)

	incident, err = s.incidentService.CreateIncident(service.ID, title, description, severity)
	if err != nil {
		logrus.WithError(err).WithField("service_id", service.ID).Error("Failed to create incident")
		return
	}

	// Create alerts
	s.createIncidentAlerts(incident, service)
}

func (s *MonitoringService) determineSeverity(serviceID int) models.IncidentSeverity {
	// Get recent health checks to determine severity
	healthChecks, err := s.healthCheckService.GetHealthChecksByServiceID(serviceID, 10)
	if err != nil {
		return models.IncidentSeverityMedium
	}

	consecutiveFailures := 0
	totalLatency := int64(0)

	for _, hc := range healthChecks {
		if hc.Status != models.HealthCheckStatusSuccess {
			consecutiveFailures++
		} else {
			break
		}
		totalLatency += hc.Latency
	}

	avgLatency := float64(0)
	if len(healthChecks) > 0 {
		avgLatency = float64(totalLatency) / float64(len(healthChecks))
	}

	return s.incidentService.DetermineSeverity(consecutiveFailures, avgLatency)
}

func (s *MonitoringService) createIncidentAlerts(incident *models.Incident, service *models.Service) {
	var emoji string
	switch incident.Severity {
	case models.IncidentSeverityCritical:
		emoji = "🔴"
	case models.IncidentSeverityHigh:
		emoji = "🟠"
	case models.IncidentSeverityMedium:
		emoji = "🟡"
	default:
		emoji = "🔵"
	}

	message := fmt.Sprintf("%s ALERT: %s\n\nService: %s\nEndpoint: %s\nSeverity: %s\nTime: %s",
		emoji,
		incident.Title,
		service.Name,
		service.Endpoint,
		incident.Severity,
		incident.StartedAt.Format(time.RFC3339),
	)

	// Create Slack alert if configured
	if _, err := s.alertService.CreateAlert(incident.ID, models.AlertTypeSlack, "", message); err != nil {
		logrus.WithError(err).Error("Failed to create Slack alert")
	}

	// Create email alert (simulated)
	if _, err := s.alertService.CreateAlert(incident.ID, models.AlertTypeEmail, "admin@example.com", message); err != nil {
		logrus.WithError(err).Error("Failed to create email alert")
	}
}
