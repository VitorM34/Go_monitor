package repositories

import (
	"database/sql"
	"fmt"
	"service-monitor/internal/models"
	"time"

	"github.com/sirupsen/logrus"
)

type HealthCheckRepository struct {
	db *sql.DB
}

func NewHealthCheckRepository(db *sql.DB) *HealthCheckRepository {
	return &HealthCheckRepository{db: db}
}

func (r *HealthCheckRepository) Create(healthCheck *models.HealthCheck) error {
	query := `
		INSERT INTO health_checks (service_id, status, latency, error, timestamp)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	err := r.db.QueryRow(
		query,
		healthCheck.ServiceID,
		healthCheck.Status,
		healthCheck.Latency,
		healthCheck.Error,
		healthCheck.Timestamp,
	).Scan(&healthCheck.ID)

	if err != nil {
		logrus.WithError(err).WithField("service_id", healthCheck.ServiceID).Error("Failed to create health check")
		return fmt.Errorf("failed to create health check: %w", err)
	}

	return nil
}

func (r *HealthCheckRepository) GetByServiceID(serviceID int, limit int) ([]models.HealthCheck, error) {
	query := `
		SELECT id, service_id, status, latency, error, timestamp
		FROM health_checks
		WHERE service_id = $1
		ORDER BY timestamp DESC
		LIMIT $2`

	rows, err := r.db.Query(query, serviceID, limit)
	if err != nil {
		logrus.WithError(err).WithField("service_id", serviceID).Error("Failed to get health checks")
		return nil, fmt.Errorf("failed to get health checks: %w", err)
	}
	defer rows.Close()

	var healthChecks []models.HealthCheck
	for rows.Next() {
		var hc models.HealthCheck
		err := rows.Scan(
			&hc.ID,
			&hc.ServiceID,
			&hc.Status,
			&hc.Latency,
			&hc.Error,
			&hc.Timestamp,
		)
		if err != nil {
			logrus.WithError(err).Error("Failed to scan health check")
			continue
		}
		healthChecks = append(healthChecks, hc)
	}

	return healthChecks, nil
}

func (r *HealthCheckRepository) GetMetrics() ([]models.Metric, error) {
	query := `
		SELECT 
			s.id as service_id,
			s.name as service_name,
			COALESCE(
				ROUND(
					(COUNT(CASE WHEN hc.status = 'success' THEN 1 END) * 100.0 / NULLIF(COUNT(hc.id), 0))::numeric, 
					2
				), 
				0
			) as uptime,
			COALESCE(AVG(CASE WHEN hc.status = 'success' THEN hc.latency END), 0) as avg_latency,
			COUNT(hc.id) as total_checks,
			COUNT(CASE WHEN hc.status = 'success' THEN 1 END) as successful_checks,
			COUNT(CASE WHEN hc.status != 'success' THEN 1 END) as failed_checks,
			MAX(hc.timestamp) as last_check
		FROM services s
		LEFT JOIN health_checks hc ON s.id = hc.service_id 
			AND hc.timestamp >= NOW() - INTERVAL '24 hours'
		WHERE s.enabled = true
		GROUP BY s.id, s.name
		ORDER BY s.name`

	rows, err := r.db.Query(query)
	if err != nil {
		logrus.WithError(err).Error("Failed to get metrics")
		return nil, fmt.Errorf("failed to get metrics: %w", err)
	}
	defer rows.Close()

	var metrics []models.Metric
	for rows.Next() {
		var m models.Metric
		err := rows.Scan(
			&m.ServiceID,
			&m.ServiceName,
			&m.Uptime,
			&m.AvgLatency,
			&m.TotalChecks,
			&m.SuccessfulChecks,
			&m.FailedChecks,
			&m.LastCheck,
		)
		if err != nil {
			logrus.WithError(err).Error("Failed to scan metric")
			continue
		}
		metrics = append(metrics, m)
	}

	return metrics, nil
}

func (r *HealthCheckRepository) GetRecentFailures(serviceID int, since time.Time) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM health_checks
		WHERE service_id = $1 AND status != 'success' AND timestamp >= $2`

	var count int
	err := r.db.QueryRow(query, serviceID, since).Scan(&count)
	if err != nil {
		logrus.WithError(err).WithField("service_id", serviceID).Error("Failed to get recent failures")
		return 0, fmt.Errorf("failed to get recent failures: %w", err)
	}

	return count, nil
}

func (r *HealthCheckRepository) GetLatestByServiceID(serviceID int) (*models.HealthCheck, error) {
	query := `
		SELECT id, service_id, status, latency, error, timestamp
		FROM health_checks
		WHERE service_id = $1
		ORDER BY timestamp DESC
		LIMIT 1`

	hc := &models.HealthCheck{}
	err := r.db.QueryRow(query, serviceID).Scan(
		&hc.ID,
		&hc.ServiceID,
		&hc.Status,
		&hc.Latency,
		&hc.Error,
		&hc.Timestamp,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		logrus.WithError(err).WithField("service_id", serviceID).Error("Failed to get latest health check")
		return nil, fmt.Errorf("failed to get latest health check: %w", err)
	}

	return hc, nil
}

func (r *HealthCheckRepository) DeleteOld(olderThan time.Time) error {
	query := `DELETE FROM health_checks WHERE timestamp < $1`

	result, err := r.db.Exec(query, olderThan)
	if err != nil {
		logrus.WithError(err).Error("Failed to delete old health checks")
		return fmt.Errorf("failed to delete old health checks: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		logrus.WithField("rows_deleted", rowsAffected).Info("Old health checks deleted")
	}

	return nil
}
