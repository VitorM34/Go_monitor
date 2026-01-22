package repositories

import (
	"database/sql"
	"fmt"
	"service-monitor/internal/models"
	"time"

	"github.com/sirupsen/logrus"
)

type ServiceRepository struct {
	db *sql.DB
}

func NewServiceRepository(db *sql.DB) *ServiceRepository {
	return &ServiceRepository{db: db}
}

func (r *ServiceRepository) Create(service *models.Service) error {
	query := `
		INSERT INTO services (name, type, endpoint, interval, timeout, expected_status, status, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id`

	now := time.Now()
	service.CreatedAt = now
	service.UpdatedAt = now
	service.Status = models.ServiceStatusUnknown
	service.Enabled = true

	err := r.db.QueryRow(
		query,
		service.Name,
		service.Type,
		service.Endpoint,
		service.Interval,
		service.Timeout,
		service.ExpectedStatus,
		service.Status,
		service.Enabled,
		service.CreatedAt,
		service.UpdatedAt,
	).Scan(&service.ID)

	if err != nil {
		logrus.WithError(err).Error("Failed to create service")
		return fmt.Errorf("failed to create service: %w", err)
	}

	logrus.WithField("service_id", service.ID).Info("Service created")
	return nil
}

func (r *ServiceRepository) GetByID(id int) (*models.Service, error) {
	query := `
		SELECT id, name, type, endpoint, interval, timeout, expected_status, status, last_check, enabled, created_at, updated_at
		FROM services
		WHERE id = $1`

	service := &models.Service{}
	err := r.db.QueryRow(query, id).Scan(
		&service.ID,
		&service.Name,
		&service.Type,
		&service.Endpoint,
		&service.Interval,
		&service.Timeout,
		&service.ExpectedStatus,
		&service.Status,
		&service.LastCheck,
		&service.Enabled,
		&service.CreatedAt,
		&service.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("service not found")
		}
		logrus.WithError(err).WithField("service_id", id).Error("Failed to get service")
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	return service, nil
}

func (r *ServiceRepository) GetAll() ([]models.Service, error) {
	query := `
		SELECT id, name, type, endpoint, interval, timeout, expected_status, status, last_check, enabled, created_at, updated_at
		FROM services
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		logrus.WithError(err).Error("Failed to get services")
		return nil, fmt.Errorf("failed to get services: %w", err)
	}
	defer rows.Close()

	var services []models.Service
	for rows.Next() {
		var service models.Service
		err := rows.Scan(
			&service.ID,
			&service.Name,
			&service.Type,
			&service.Endpoint,
			&service.Interval,
			&service.Timeout,
			&service.ExpectedStatus,
			&service.Status,
			&service.LastCheck,
			&service.Enabled,
			&service.CreatedAt,
			&service.UpdatedAt,
		)
		if err != nil {
			logrus.WithError(err).Error("Failed to scan service")
			continue
		}
		services = append(services, service)
	}

	return services, nil
}

func (r *ServiceRepository) GetEnabled() ([]models.Service, error) {
	query := `
		SELECT id, name, type, endpoint, interval, timeout, expected_status, status, last_check, enabled, created_at, updated_at
		FROM services
		WHERE enabled = true
		ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		logrus.WithError(err).Error("Failed to get enabled services")
		return nil, fmt.Errorf("failed to get enabled services: %w", err)
	}
	defer rows.Close()

	var services []models.Service
	for rows.Next() {
		var service models.Service
		err := rows.Scan(
			&service.ID,
			&service.Name,
			&service.Type,
			&service.Endpoint,
			&service.Interval,
			&service.Timeout,
			&service.ExpectedStatus,
			&service.Status,
			&service.LastCheck,
			&service.Enabled,
			&service.CreatedAt,
			&service.UpdatedAt,
		)
		if err != nil {
			logrus.WithError(err).Error("Failed to scan service")
			continue
		}
		services = append(services, service)
	}

	return services, nil
}

func (r *ServiceRepository) Update(service *models.Service) error {
	query := `
		UPDATE services
		SET name = $2, type = $3, endpoint = $4, interval = $5, timeout = $6, expected_status = $7, status = $8, last_check = $9, enabled = $10, updated_at = $11
		WHERE id = $1`

	service.UpdatedAt = time.Now()

	result, err := r.db.Exec(
		query,
		service.ID,
		service.Name,
		service.Type,
		service.Endpoint,
		service.Interval,
		service.Timeout,
		service.ExpectedStatus,
		service.Status,
		service.LastCheck,
		service.Enabled,
		service.UpdatedAt,
	)

	if err != nil {
		logrus.WithError(err).WithField("service_id", service.ID).Error("Failed to update service")
		return fmt.Errorf("failed to update service: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("service not found")
	}

	logrus.WithField("service_id", service.ID).Info("Service updated")
	return nil
}

func (r *ServiceRepository) UpdateStatus(id int, status models.ServiceStatus, lastCheck time.Time) error {
	query := `
		UPDATE services
		SET status = $2, last_check = $3, updated_at = $4
		WHERE id = $1`

	result, err := r.db.Exec(query, id, status, lastCheck, time.Now())
	if err != nil {
		logrus.WithError(err).WithField("service_id", id).Error("Failed to update service status")
		return fmt.Errorf("failed to update service status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("service not found")
	}

	return nil
}

func (r *ServiceRepository) Delete(id int) error {
	query := `DELETE FROM services WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		logrus.WithError(err).WithField("service_id", id).Error("Failed to delete service")
		return fmt.Errorf("failed to delete service: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("service not found")
	}

	logrus.WithField("service_id", id).Info("Service deleted")
	return nil
}
