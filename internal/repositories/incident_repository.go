package repositories

import (
	"database/sql"
	"fmt"
	"service-monitor/internal/models"
	"time"

	"github.com/sirupsen/logrus"
)

type IncidentRepository struct {
	db *sql.DB
}

func NewIncidentRepository(db *sql.DB) *IncidentRepository {
	return &IncidentRepository{db: db}
}

func (r *IncidentRepository) Create(incident *models.Incident) error {
	query := `
		INSERT INTO incidents (service_id, title, description, severity, status, started_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`

	now := time.Now()
	incident.CreatedAt = now
	incident.UpdatedAt = now
	incident.Status = models.IncidentStatusOpen

	err := r.db.QueryRow(
		query,
		incident.ServiceID,
		incident.Title,
		incident.Description,
		incident.Severity,
		incident.Status,
		incident.StartedAt,
		incident.CreatedAt,
		incident.UpdatedAt,
	).Scan(&incident.ID)

	if err != nil {
		logrus.WithError(err).WithField("service_id", incident.ServiceID).Error("Failed to create incident")
		return fmt.Errorf("failed to create incident: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"incident_id": incident.ID,
		"service_id":  incident.ServiceID,
		"severity":    incident.Severity,
	}).Info("Incident created")

	return nil
}

func (r *IncidentRepository) GetByID(id int) (*models.Incident, error) {
	query := `
		SELECT id, service_id, title, description, severity, status, started_at, resolved_at, created_at, updated_at
		FROM incidents
		WHERE id = $1`

	incident := &models.Incident{}
	err := r.db.QueryRow(query, id).Scan(
		&incident.ID,
		&incident.ServiceID,
		&incident.Title,
		&incident.Description,
		&incident.Severity,
		&incident.Status,
		&incident.StartedAt,
		&incident.ResolvedAt,
		&incident.CreatedAt,
		&incident.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("incident not found")
		}
		logrus.WithError(err).WithField("incident_id", id).Error("Failed to get incident")
		return nil, fmt.Errorf("failed to get incident: %w", err)
	}

	return incident, nil
}

func (r *IncidentRepository) GetAll(limit int) ([]models.Incident, error) {
	query := `
		SELECT id, service_id, title, description, severity, status, started_at, resolved_at, created_at, updated_at
		FROM incidents
		ORDER BY started_at DESC
		LIMIT $1`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		logrus.WithError(err).Error("Failed to get incidents")
		return nil, fmt.Errorf("failed to get incidents: %w", err)
	}
	defer rows.Close()

	var incidents []models.Incident
	for rows.Next() {
		var incident models.Incident
		err := rows.Scan(
			&incident.ID,
			&incident.ServiceID,
			&incident.Title,
			&incident.Description,
			&incident.Severity,
			&incident.Status,
			&incident.StartedAt,
			&incident.ResolvedAt,
			&incident.CreatedAt,
			&incident.UpdatedAt,
		)
		if err != nil {
			logrus.WithError(err).Error("Failed to scan incident")
			continue
		}
		incidents = append(incidents, incident)
	}

	return incidents, nil
}

func (r *IncidentRepository) GetByServiceID(serviceID int, limit int) ([]models.Incident, error) {
	query := `
		SELECT id, service_id, title, description, severity, status, started_at, resolved_at, created_at, updated_at
		FROM incidents
		WHERE service_id = $1
		ORDER BY started_at DESC
		LIMIT $2`

	rows, err := r.db.Query(query, serviceID, limit)
	if err != nil {
		logrus.WithError(err).WithField("service_id", serviceID).Error("Failed to get incidents by service")
		return nil, fmt.Errorf("failed to get incidents by service: %w", err)
	}
	defer rows.Close()

	var incidents []models.Incident
	for rows.Next() {
		var incident models.Incident
		err := rows.Scan(
			&incident.ID,
			&incident.ServiceID,
			&incident.Title,
			&incident.Description,
			&incident.Severity,
			&incident.Status,
			&incident.StartedAt,
			&incident.ResolvedAt,
			&incident.CreatedAt,
			&incident.UpdatedAt,
		)
		if err != nil {
			logrus.WithError(err).Error("Failed to scan incident")
			continue
		}
		incidents = append(incidents, incident)
	}

	return incidents, nil
}

func (r *IncidentRepository) GetOpenByServiceID(serviceID int) (*models.Incident, error) {
	query := `
		SELECT id, service_id, title, description, severity, status, started_at, resolved_at, created_at, updated_at
		FROM incidents
		WHERE service_id = $1 AND status = 'open'
		ORDER BY started_at DESC
		LIMIT 1`

	incident := &models.Incident{}
	err := r.db.QueryRow(query, serviceID).Scan(
		&incident.ID,
		&incident.ServiceID,
		&incident.Title,
		&incident.Description,
		&incident.Severity,
		&incident.Status,
		&incident.StartedAt,
		&incident.ResolvedAt,
		&incident.CreatedAt,
		&incident.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		logrus.WithError(err).WithField("service_id", serviceID).Error("Failed to get open incident")
		return nil, fmt.Errorf("failed to get open incident: %w", err)
	}

	return incident, nil
}

func (r *IncidentRepository) Update(incident *models.Incident) error {
	query := `
		UPDATE incidents
		SET title = $2, description = $3, severity = $4, status = $5, resolved_at = $6, updated_at = $7
		WHERE id = $1`

	incident.UpdatedAt = time.Now()

	result, err := r.db.Exec(
		query,
		incident.ID,
		incident.Title,
		incident.Description,
		incident.Severity,
		incident.Status,
		incident.ResolvedAt,
		incident.UpdatedAt,
	)

	if err != nil {
		logrus.WithError(err).WithField("incident_id", incident.ID).Error("Failed to update incident")
		return fmt.Errorf("failed to update incident: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("incident not found")
	}

	logrus.WithField("incident_id", incident.ID).Info("Incident updated")
	return nil
}

func (r *IncidentRepository) Resolve(id int) error {
	query := `
		UPDATE incidents
		SET status = 'resolved', resolved_at = $2, updated_at = $3
		WHERE id = $1 AND status = 'open'`

	now := time.Now()
	result, err := r.db.Exec(query, id, now, now)
	if err != nil {
		logrus.WithError(err).WithField("incident_id", id).Error("Failed to resolve incident")
		return fmt.Errorf("failed to resolve incident: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("incident not found or already resolved")
	}

	logrus.WithField("incident_id", id).Info("Incident resolved")
	return nil
}
