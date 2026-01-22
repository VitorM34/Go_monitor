package repositories

import (
	"database/sql"
	"fmt"
	"service-monitor/internal/models"
	"time"

	"github.com/sirupsen/logrus"
)

type AlertRepository struct {
	db *sql.DB
}

func NewAlertRepository(db *sql.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

func (r *AlertRepository) Create(alert *models.Alert) error {
	query := `
		INSERT INTO alerts (incident_id, type, recipient, message, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	alert.CreatedAt = time.Now()
	alert.Status = models.AlertStatusPending

	err := r.db.QueryRow(
		query,
		alert.IncidentID,
		alert.Type,
		alert.Recipient,
		alert.Message,
		alert.Status,
		alert.CreatedAt,
	).Scan(&alert.ID)

	if err != nil {
		logrus.WithError(err).WithField("incident_id", alert.IncidentID).Error("Failed to create alert")
		return fmt.Errorf("failed to create alert: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"alert_id":    alert.ID,
		"incident_id": alert.IncidentID,
		"type":        alert.Type,
	}).Info("Alert created")

	return nil
}

func (r *AlertRepository) GetByID(id int) (*models.Alert, error) {
	query := `
		SELECT id, incident_id, type, recipient, message, status, sent_at, created_at, error
		FROM alerts
		WHERE id = $1`

	alert := &models.Alert{}
	err := r.db.QueryRow(query, id).Scan(
		&alert.ID,
		&alert.IncidentID,
		&alert.Type,
		&alert.Recipient,
		&alert.Message,
		&alert.Status,
		&alert.SentAt,
		&alert.CreatedAt,
		&alert.Error,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("alert not found")
		}
		logrus.WithError(err).WithField("alert_id", id).Error("Failed to get alert")
		return nil, fmt.Errorf("failed to get alert: %w", err)
	}

	return alert, nil
}

func (r *AlertRepository) GetPending(limit int) ([]models.Alert, error) {
	query := `
		SELECT id, incident_id, type, recipient, message, status, sent_at, created_at, error
		FROM alerts
		WHERE status = 'pending'
		ORDER BY created_at ASC
		LIMIT $1`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		logrus.WithError(err).Error("Failed to get pending alerts")
		return nil, fmt.Errorf("failed to get pending alerts: %w", err)
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var alert models.Alert
		err := rows.Scan(
			&alert.ID,
			&alert.IncidentID,
			&alert.Type,
			&alert.Recipient,
			&alert.Message,
			&alert.Status,
			&alert.SentAt,
			&alert.CreatedAt,
			&alert.Error,
		)
		if err != nil {
			logrus.WithError(err).Error("Failed to scan alert")
			continue
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

func (r *AlertRepository) UpdateStatus(id int, status models.AlertStatus, sentAt *time.Time, errorMsg *string) error {
	query := `
		UPDATE alerts
		SET status = $2, sent_at = $3, error = $4
		WHERE id = $1`

	result, err := r.db.Exec(query, id, status, sentAt, errorMsg)
	if err != nil {
		logrus.WithError(err).WithField("alert_id", id).Error("Failed to update alert status")
		return fmt.Errorf("failed to update alert status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("alert not found")
	}

	logrus.WithFields(logrus.Fields{
		"alert_id": id,
		"status":   status,
	}).Info("Alert status updated")

	return nil
}

func (r *AlertRepository) GetByIncidentID(incidentID int) ([]models.Alert, error) {
	query := `
		SELECT id, incident_id, type, recipient, message, status, sent_at, created_at, error
		FROM alerts
		WHERE incident_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query, incidentID)
	if err != nil {
		logrus.WithError(err).WithField("incident_id", incidentID).Error("Failed to get alerts by incident")
		return nil, fmt.Errorf("failed to get alerts by incident: %w", err)
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var alert models.Alert
		err := rows.Scan(
			&alert.ID,
			&alert.IncidentID,
			&alert.Type,
			&alert.Recipient,
			&alert.Message,
			&alert.Status,
			&alert.SentAt,
			&alert.CreatedAt,
			&alert.Error,
		)
		if err != nil {
			logrus.WithError(err).Error("Failed to scan alert")
			continue
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}
