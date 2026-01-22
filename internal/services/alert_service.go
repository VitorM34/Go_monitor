package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"service-monitor/internal/config"
	"service-monitor/internal/models"
	"service-monitor/internal/repositories"
	"time"

	"github.com/sirupsen/logrus"
)

type AlertService struct {
	repo   *repositories.AlertRepository
	config *config.Config
}

func NewAlertService(repo *repositories.AlertRepository, config *config.Config) *AlertService {
	return &AlertService{
		repo:   repo,
		config: config,
	}
}

func (s *AlertService) CreateAlert(incidentID int, alertType models.AlertType, recipient, message string) (*models.Alert, error) {
	alert := &models.Alert{
		IncidentID: incidentID,
		Type:       alertType,
		Recipient:  recipient,
		Message:    message,
	}

	if err := s.repo.Create(alert); err != nil {
		return nil, fmt.Errorf("failed to create alert: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"alert_id":    alert.ID,
		"incident_id": incidentID,
		"type":        alertType,
	}).Info("Alert created")

	return alert, nil
}

func (s *AlertService) SendAlert(alert *models.Alert) error {
	var err error

	switch alert.Type {
	case models.AlertTypeSlack:
		err = s.sendSlackAlert(alert)
	case models.AlertTypeEmail:
		err = s.sendEmailAlert(alert)
	case models.AlertTypeWebhook:
		err = s.sendWebhookAlert(alert)
	default:
		err = fmt.Errorf("unsupported alert type: %s", alert.Type)
	}

	now := time.Now()
	if err != nil {
		errorMsg := err.Error()
		s.repo.UpdateStatus(alert.ID, models.AlertStatusFailed, nil, &errorMsg)
		return fmt.Errorf("failed to send alert: %w", err)
	}

	s.repo.UpdateStatus(alert.ID, models.AlertStatusSent, &now, nil)
	logrus.WithField("alert_id", alert.ID).Info("Alert sent successfully")
	return nil
}

func (s *AlertService) GetPendingAlerts(limit int) ([]models.Alert, error) {
	if limit <= 0 {
		limit = 10
	}

	alerts, err := s.repo.GetPending(limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending alerts: %w", err)
	}

	return alerts, nil
}

func (s *AlertService) sendSlackAlert(alert *models.Alert) error {
	if s.config.SlackWebhookURL == "" {
		return fmt.Errorf("slack webhook URL not configured")
	}

	payload := map[string]interface{}{
		"text": alert.Message,
		"attachments": []map[string]interface{}{
			{
				"color": "danger",
				"fields": []map[string]interface{}{
					{
						"title": "Alert Type",
						"value": string(alert.Type),
						"short": true,
					},
					{
						"title": "Timestamp",
						"value": alert.CreatedAt.Format(time.RFC3339),
						"short": true,
					},
				},
			},
		},
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal slack payload: %w", err)
	}

	resp, err := http.Post(s.config.SlackWebhookURL, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to send slack webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack webhook returned status: %d", resp.StatusCode)
	}

	return nil
}

func (s *AlertService) sendEmailAlert(alert *models.Alert) error {
	// For demo purposes, we'll just log the email
	// In production, you would integrate with an SMTP server or email service
	logrus.WithFields(logrus.Fields{
		"to":      alert.Recipient,
		"subject": "Service Monitor Alert",
		"message": alert.Message,
	}).Info("Email alert sent (simulated)")

	return nil
}

func (s *AlertService) sendWebhookAlert(alert *models.Alert) error {
	if alert.Recipient == "" {
		return fmt.Errorf("webhook URL not specified")
	}

	payload := map[string]interface{}{
		"alert_id":    alert.ID,
		"incident_id": alert.IncidentID,
		"type":        alert.Type,
		"message":     alert.Message,
		"timestamp":   alert.CreatedAt.Format(time.RFC3339),
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal webhook payload: %w", err)
	}

	resp, err := http.Post(alert.Recipient, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status: %d", resp.StatusCode)
	}

	return nil
}

func (s *AlertService) ProcessPendingAlerts() error {
	alerts, err := s.GetPendingAlerts(10)
	if err != nil {
		return fmt.Errorf("failed to get pending alerts: %w", err)
	}

	for _, alert := range alerts {
		if err := s.SendAlert(&alert); err != nil {
			logrus.WithError(err).WithField("alert_id", alert.ID).Error("Failed to send alert")
		}
	}

	return nil
}
