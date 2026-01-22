package models

import (
	"time"
)

// ServiceType represents the type of service being monitored
type ServiceType string

const (
	ServiceTypeHTTP ServiceType = "http"
	ServiceTypeTCP  ServiceType = "tcp"
	ServiceTypeGRPC ServiceType = "grpc"
)

// ServiceStatus represents the current status of a service
type ServiceStatus string

const (
	ServiceStatusUp       ServiceStatus = "up"
	ServiceStatusDown     ServiceStatus = "down"
	ServiceStatusDegraded ServiceStatus = "degraded"
	ServiceStatusUnknown  ServiceStatus = "unknown"
)

// Service represents a monitored service
type Service struct {
	ID             int           `json:"id" db:"id"`
	Name           string        `json:"name" db:"name"`
	Type           ServiceType   `json:"type" db:"type"`
	Endpoint       string        `json:"endpoint" db:"endpoint"`
	Interval       int           `json:"interval" db:"interval"`               // seconds
	Timeout        int           `json:"timeout" db:"timeout"`                 // seconds
	ExpectedStatus int           `json:"expected_status" db:"expected_status"` // for HTTP
	Status         ServiceStatus `json:"status" db:"status"`
	LastCheck      *time.Time    `json:"last_check" db:"last_check"`
	CreatedAt      time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at" db:"updated_at"`
	Enabled        bool          `json:"enabled" db:"enabled"`
}

// HealthCheckStatus represents the result of a health check
type HealthCheckStatus string

const (
	HealthCheckStatusSuccess HealthCheckStatus = "success"
	HealthCheckStatusFailure HealthCheckStatus = "failure"
	HealthCheckStatusTimeout HealthCheckStatus = "timeout"
)

// HealthCheck represents a single health check result
type HealthCheck struct {
	ID        int               `json:"id" db:"id"`
	ServiceID int               `json:"service_id" db:"service_id"`
	Status    HealthCheckStatus `json:"status" db:"status"`
	Latency   int64             `json:"latency" db:"latency"` // milliseconds
	Error     *string           `json:"error" db:"error"`
	Timestamp time.Time         `json:"timestamp" db:"timestamp"`
}

// IncidentSeverity represents the severity of an incident
type IncidentSeverity string

const (
	IncidentSeverityLow      IncidentSeverity = "low"
	IncidentSeverityMedium   IncidentSeverity = "medium"
	IncidentSeverityHigh     IncidentSeverity = "high"
	IncidentSeverityCritical IncidentSeverity = "critical"
)

// IncidentStatus represents the status of an incident
type IncidentStatus string

const (
	IncidentStatusOpen     IncidentStatus = "open"
	IncidentStatusResolved IncidentStatus = "resolved"
)

// Incident represents a service incident
type Incident struct {
	ID          int              `json:"id" db:"id"`
	ServiceID   int              `json:"service_id" db:"service_id"`
	Title       string           `json:"title" db:"title"`
	Description string           `json:"description" db:"description"`
	Severity    IncidentSeverity `json:"severity" db:"severity"`
	Status      IncidentStatus   `json:"status" db:"status"`
	StartedAt   time.Time        `json:"started_at" db:"started_at"`
	ResolvedAt  *time.Time       `json:"resolved_at" db:"resolved_at"`
	CreatedAt   time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at" db:"updated_at"`
}

// AlertType represents the type of alert
type AlertType string

const (
	AlertTypeSlack   AlertType = "slack"
	AlertTypeEmail   AlertType = "email"
	AlertTypeWebhook AlertType = "webhook"
)

// AlertStatus represents the status of an alert
type AlertStatus string

const (
	AlertStatusPending AlertStatus = "pending"
	AlertStatusSent    AlertStatus = "sent"
	AlertStatusFailed  AlertStatus = "failed"
)

// Alert represents an alert notification
type Alert struct {
	ID         int         `json:"id" db:"id"`
	IncidentID int         `json:"incident_id" db:"incident_id"`
	Type       AlertType   `json:"type" db:"type"`
	Recipient  string      `json:"recipient" db:"recipient"`
	Message    string      `json:"message" db:"message"`
	Status     AlertStatus `json:"status" db:"status"`
	SentAt     *time.Time  `json:"sent_at" db:"sent_at"`
	CreatedAt  time.Time   `json:"created_at" db:"created_at"`
	Error      *string     `json:"error" db:"error"`
}

// NotificationChannel represents a notification channel configuration
type NotificationChannel struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Type      AlertType `json:"type" db:"type"`
	Config    string    `json:"config" db:"config"` // JSON configuration
	Enabled   bool      `json:"enabled" db:"enabled"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Metric represents aggregated metrics for a service
type Metric struct {
	ServiceID        int        `json:"service_id" db:"service_id"`
	ServiceName      string     `json:"service_name" db:"service_name"`
	Uptime           float64    `json:"uptime" db:"uptime"`           // percentage
	AvgLatency       float64    `json:"avg_latency" db:"avg_latency"` // milliseconds
	TotalChecks      int        `json:"total_checks" db:"total_checks"`
	SuccessfulChecks int        `json:"successful_checks" db:"successful_checks"`
	FailedChecks     int        `json:"failed_checks" db:"failed_checks"`
	LastCheck        *time.Time `json:"last_check" db:"last_check"`
}

// CreateServiceRequest represents the request to create a new service
type CreateServiceRequest struct {
	Name           string      `json:"name"`
	Type           ServiceType `json:"type"`
	Endpoint       string      `json:"endpoint"`
	Interval       int         `json:"interval"`
	Timeout        int         `json:"timeout"`
	ExpectedStatus int         `json:"expected_status,omitempty"`
}

// UpdateServiceRequest represents the request to update a service
type UpdateServiceRequest struct {
	Name           *string      `json:"name,omitempty"`
	Type           *ServiceType `json:"type,omitempty"`
	Endpoint       *string      `json:"endpoint,omitempty"`
	Interval       *int         `json:"interval,omitempty"`
	Timeout        *int         `json:"timeout,omitempty"`
	ExpectedStatus *int         `json:"expected_status,omitempty"`
	Enabled        *bool        `json:"enabled,omitempty"`
}

// DashboardData represents data for the dashboard
type DashboardData struct {
	Services         []Service  `json:"services"`
	RecentIncidents  []Incident `json:"recent_incidents"`
	Metrics          []Metric   `json:"metrics"`
	SystemStatus     string     `json:"system_status"`
	TotalServices    int        `json:"total_services"`
	ServicesUp       int        `json:"services_up"`
	ServicesDown     int        `json:"services_down"`
	ServicesDegraded int        `json:"services_degraded"`
}

// WebSocketMessage represents a WebSocket message
type WebSocketMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}
