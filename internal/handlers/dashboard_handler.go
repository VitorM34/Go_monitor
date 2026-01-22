package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"service-monitor/internal/models"
	"service-monitor/internal/services"

	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

type DashboardHandler struct {
	serviceService     *services.ServiceService
	healthCheckService *services.HealthCheckService
	incidentService    *services.IncidentService
	upgrader           websocket.Upgrader
}

func NewDashboardHandler(
	serviceService *services.ServiceService,
	healthCheckService *services.HealthCheckService,
	incidentService *services.IncidentService,
) *DashboardHandler {
	return &DashboardHandler{
		serviceService:     serviceService,
		healthCheckService: healthCheckService,
		incidentService:    incidentService,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for demo
			},
		},
	}
}

func (h *DashboardHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	// Get dashboard data
	data, err := h.getDashboardData()
	if err != nil {
		logrus.WithError(err).Error("Failed to get dashboard data")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Parse and execute template
	tmpl := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Service Monitor Dashboard</title>
    <link rel="icon" type="image/svg+xml" href="/static/favicon.svg">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.0.0/css/all.min.css" rel="stylesheet">
    <link href="/static/dashboard.css" rel="stylesheet">
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        
        body {
            font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            color: #333;
        }
        
        .dashboard-container {
            display: flex;
            min-height: 100vh;
        }
        
        /* Sidebar */
        .sidebar {
            width: 280px;
            background: rgba(255, 255, 255, 0.95);
            backdrop-filter: blur(20px);
            border-right: 1px solid rgba(255, 255, 255, 0.2);
            padding: 2rem 0;
            position: fixed;
            height: 100vh;
            overflow-y: auto;
            z-index: 1000;
            box-shadow: 4px 0 20px rgba(0, 0, 0, 0.1);
        }
        
        .sidebar-header {
            padding: 0 2rem 2rem;
            border-bottom: 1px solid rgba(0, 0, 0, 0.1);
            margin-bottom: 2rem;
        }
        
        .logo {
            display: flex;
            align-items: center;
            gap: 12px;
            font-size: 1.5rem;
            font-weight: 700;
            color: #667eea;
        }
        
        .logo i {
            font-size: 2rem;
        }
        
        .nav-menu {
            list-style: none;
            padding: 0 1rem;
        }
        
        .nav-item {
            margin-bottom: 0.5rem;
        }
        
        .nav-link {
            display: flex;
            align-items: center;
            gap: 12px;
            padding: 12px 16px;
            color: #64748b;
            text-decoration: none;
            border-radius: 12px;
            transition: all 0.3s ease;
            font-weight: 500;
        }
        
        .nav-link:hover, .nav-link.active {
            background: linear-gradient(135deg, #667eea, #764ba2);
            color: white;
            transform: translateX(4px);
        }
        
        .nav-link i {
            width: 20px;
            text-align: center;
        }
        
        /* Main Content */
        .main-content {
            flex: 1;
            margin-left: 280px;
            padding: 2rem;
        }
        
        .top-bar {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 2rem;
            background: rgba(255, 255, 255, 0.95);
            backdrop-filter: blur(20px);
            padding: 1.5rem 2rem;
            border-radius: 20px;
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
        }
        
        .page-title {
            font-size: 2rem;
            font-weight: 700;
            color: #1e293b;
        }
        
        .connection-status {
            display: flex;
            align-items: center;
            gap: 8px;
            padding: 8px 16px;
            border-radius: 20px;
            font-size: 0.875rem;
            font-weight: 600;
        }
        
        .connected { 
            background: linear-gradient(135deg, #10b981, #059669);
            color: white;
        }
        
        .disconnected { 
            background: linear-gradient(135deg, #ef4444, #dc2626);
            color: white;
        }
        
        /* Stats Cards */
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
            gap: 1.5rem;
            margin-bottom: 2rem;
        }
        
        .stat-card {
            background: rgba(255, 255, 255, 0.95);
            backdrop-filter: blur(20px);
            padding: 2rem;
            border-radius: 20px;
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
            border: 1px solid rgba(255, 255, 255, 0.2);
            position: relative;
            overflow: hidden;
            transition: all 0.3s ease;
        }
        
        .stat-card:hover {
            transform: translateY(-4px);
            box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
        }
        
        .stat-card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            height: 4px;
            background: var(--gradient);
        }
        
        .stat-card.total { --gradient: linear-gradient(135deg, #667eea, #764ba2); }
        .stat-card.up { --gradient: linear-gradient(135deg, #10b981, #059669); }
        .stat-card.down { --gradient: linear-gradient(135deg, #ef4444, #dc2626); }
        .stat-card.degraded { --gradient: linear-gradient(135deg, #f59e0b, #d97706); }
        
        .stat-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 1rem;
        }
        
        .stat-icon {
            width: 48px;
            height: 48px;
            border-radius: 12px;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 1.5rem;
            color: white;
            background: var(--gradient);
        }
        
        .stat-number {
            font-size: 2.5rem;
            font-weight: 800;
            color: #1e293b;
            margin-bottom: 0.5rem;
        }
        
        .stat-label {
            color: #64748b;
            font-size: 0.875rem;
            font-weight: 600;
            text-transform: uppercase;
            letter-spacing: 1px;
        }
        
        /* Services Grid */
        .services-section {
            margin-bottom: 2rem;
        }
        
        .section-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 1.5rem;
        }
        
        .section-title {
            font-size: 1.5rem;
            font-weight: 700;
            color: white;
            display: flex;
            align-items: center;
            gap: 12px;
        }
        
        .add-service-btn {
            background: rgba(255, 255, 255, 0.2);
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 12px;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.3s ease;
            backdrop-filter: blur(10px);
        }
        
        .add-service-btn:hover {
            background: rgba(255, 255, 255, 0.3);
            transform: translateY(-2px);
        }
        
        .services-grid {
            display: grid;
            grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
            gap: 1.5rem;
        }
        
        .service-card {
            background: rgba(255, 255, 255, 0.95);
            backdrop-filter: blur(20px);
            border-radius: 20px;
            padding: 1.5rem;
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
            border: 1px solid rgba(255, 255, 255, 0.2);
            position: relative;
            overflow: hidden;
            transition: all 0.3s ease;
        }
        
        .service-card:hover {
            transform: translateY(-4px);
            box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
        }
        
        .service-card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            right: 0;
            height: 4px;
            background: var(--status-color);
        }
        
        .service-card.up { --status-color: linear-gradient(135deg, #10b981, #059669); }
        .service-card.down { --status-color: linear-gradient(135deg, #ef4444, #dc2626); }
        .service-card.degraded { --status-color: linear-gradient(135deg, #f59e0b, #d97706); }
        .service-card.unknown { --status-color: linear-gradient(135deg, #6b7280, #4b5563); }
        
        .service-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 1rem;
        }
        
        .service-name {
            font-size: 1.25rem;
            font-weight: 700;
            color: #1e293b;
        }
        
        .service-status {
            padding: 6px 12px;
            border-radius: 20px;
            font-size: 0.75rem;
            font-weight: 700;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
        
        .status-up { 
            background: linear-gradient(135deg, #d1fae5, #a7f3d0);
            color: #065f46;
        }
        .status-down { 
            background: linear-gradient(135deg, #fee2e2, #fecaca);
            color: #991b1b;
        }
        .status-degraded { 
            background: linear-gradient(135deg, #fef3c7, #fde68a);
            color: #92400e;
        }
        .status-unknown { 
            background: linear-gradient(135deg, #f3f4f6, #e5e7eb);
            color: #374151;
        }
        
        .service-details {
            color: #64748b;
            font-size: 0.875rem;
            line-height: 1.6;
        }
        
        .service-detail-row {
            display: flex;
            justify-content: space-between;
            margin-bottom: 0.5rem;
        }
        
        .service-endpoint {
            background: #f8fafc;
            padding: 8px 12px;
            border-radius: 8px;
            font-family: 'JetBrains Mono', monospace;
            font-size: 0.8rem;
            margin: 0.5rem 0;
            word-break: break-all;
        }
        
        .service-metrics {
            display: flex;
            gap: 1rem;
            margin-top: 1rem;
            padding-top: 1rem;
            border-top: 1px solid #e2e8f0;
        }
        
        .metric {
            text-align: center;
        }
        
        .metric-value {
            font-weight: 700;
            color: #1e293b;
        }
        
        .metric-label {
            font-size: 0.75rem;
            color: #64748b;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
        
        /* Incidents Section */
        .incidents-section {
            background: rgba(255, 255, 255, 0.95);
            backdrop-filter: blur(20px);
            border-radius: 20px;
            padding: 2rem;
            box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
            border: 1px solid rgba(255, 255, 255, 0.2);
        }
        
        .incidents-header {
            display: flex;
            align-items: center;
            gap: 12px;
            margin-bottom: 1.5rem;
            font-size: 1.5rem;
            font-weight: 700;
            color: #1e293b;
        }
        
        .incident-card {
            background: #fef2f2;
            border: 1px solid #fecaca;
            border-left: 4px solid #ef4444;
            border-radius: 12px;
            padding: 1rem;
            margin-bottom: 1rem;
            transition: all 0.3s ease;
        }
        
        .incident-card:hover {
            transform: translateX(4px);
            box-shadow: 0 4px 12px rgba(239, 68, 68, 0.2);
        }
        
        .incident-title {
            font-weight: 700;
            color: #991b1b;
            margin-bottom: 0.5rem;
        }
        
        .incident-meta {
            font-size: 0.875rem;
            color: #7f1d1d;
            display: flex;
            gap: 1rem;
            flex-wrap: wrap;
        }
        
        .no-incidents {
            text-align: center;
            padding: 2rem;
            color: #64748b;
            font-size: 1.1rem;
        }
        
        /* Floating Action Button */
        .fab {
            position: fixed;
            bottom: 2rem;
            right: 2rem;
            width: 56px;
            height: 56px;
            background: linear-gradient(135deg, #667eea, #764ba2);
            color: white;
            border: none;
            border-radius: 50%;
            font-size: 1.5rem;
            cursor: pointer;
            box-shadow: 0 8px 32px rgba(102, 126, 234, 0.4);
            transition: all 0.3s ease;
            z-index: 1000;
        }
        
        .fab:hover {
            transform: translateY(-4px) scale(1.1);
            box-shadow: 0 12px 40px rgba(102, 126, 234, 0.6);
        }
        
        /* Responsive Design */
        @media (max-width: 768px) {
            .sidebar {
                transform: translateX(-100%);
                transition: transform 0.3s ease;
            }
            
            .sidebar.open {
                transform: translateX(0);
            }
            
            .main-content {
                margin-left: 0;
                padding: 1rem;
            }
            
            .stats-grid {
                grid-template-columns: 1fr;
            }
            
            .services-grid {
                grid-template-columns: 1fr;
            }
        }
        
        /* Loading Animation */
        .loading {
            display: inline-block;
            width: 20px;
            height: 20px;
            border: 3px solid rgba(255, 255, 255, 0.3);
            border-radius: 50%;
            border-top-color: #fff;
            animation: spin 1s ease-in-out infinite;
        }
        
        @keyframes spin {
            to { transform: rotate(360deg); }
        }
        
        /* Pulse Animation for Live Data */
        .pulse {
            animation: pulse 2s infinite;
        }
        
        @keyframes pulse {
            0% { opacity: 1; }
            50% { opacity: 0.7; }
            100% { opacity: 1; }
        }
    </style>
</head>
<body>
    <div class="dashboard-container">
        <!-- Sidebar -->
        <nav class="sidebar">
            <div class="sidebar-header">
                <div class="logo">
                    <i class="fas fa-shield-alt"></i>
                    <span>ServiceMonitor</span>
                </div>
            </div>
            <ul class="nav-menu">
                <li class="nav-item">
                    <a href="#" class="nav-link active">
                        <i class="fas fa-tachometer-alt"></i>
                        <span>Dashboard</span>
                    </a>
                </li>
                <li class="nav-item">
                    <a href="#" class="nav-link">
                        <i class="fas fa-server"></i>
                        <span>Services</span>
                    </a>
                </li>
                <li class="nav-item">
                    <a href="#" class="nav-link">
                        <i class="fas fa-chart-line"></i>
                        <span>Metrics</span>
                    </a>
                </li>
                <li class="nav-item">
                    <a href="#" class="nav-link">
                        <i class="fas fa-exclamation-triangle"></i>
                        <span>Incidents</span>
                    </a>
                </li>
                <li class="nav-item">
                    <a href="#" class="nav-link">
                        <i class="fas fa-bell"></i>
                        <span>Alerts</span>
                    </a>
                </li>
                <li class="nav-item">
                    <a href="#" class="nav-link">
                        <i class="fas fa-cog"></i>
                        <span>Settings</span>
                    </a>
                </li>
            </ul>
        </nav>
        
        <!-- Main Content -->
        <main class="main-content">
            <div class="top-bar">
                <h1 class="page-title">Dashboard Overview</h1>
                <div class="connection-status connected" id="connectionStatus">
                    <i class="fas fa-wifi"></i>
                    <span id="statusText">Connected</span>
                </div>
            </div>
            
            <!-- Stats Grid -->
            <div class="stats-grid">
                <div class="stat-card total">
                    <div class="stat-header">
                        <div>
                            <div class="stat-number">{{.TotalServices}}</div>
                            <div class="stat-label">Total Services</div>
                        </div>
                        <div class="stat-icon">
                            <i class="fas fa-server"></i>
                        </div>
                    </div>
                </div>
                <div class="stat-card up">
                    <div class="stat-header">
                        <div>
                            <div class="stat-number">{{.ServicesUp}}</div>
                            <div class="stat-label">Services Up</div>
                        </div>
                        <div class="stat-icon">
                            <i class="fas fa-check-circle"></i>
                        </div>
                    </div>
                </div>
                <div class="stat-card down">
                    <div class="stat-header">
                        <div>
                            <div class="stat-number">{{.ServicesDown}}</div>
                            <div class="stat-label">Services Down</div>
                        </div>
                        <div class="stat-icon">
                            <i class="fas fa-times-circle"></i>
                        </div>
                    </div>
                </div>
                <div class="stat-card degraded">
                    <div class="stat-header">
                        <div>
                            <div class="stat-number">{{.ServicesDegraded}}</div>
                            <div class="stat-label">Services Degraded</div>
                        </div>
                        <div class="stat-icon">
                            <i class="fas fa-exclamation-circle"></i>
                        </div>
                    </div>
                </div>
            </div>
            
            <!-- Services Section -->
            <div class="services-section">
                <div class="section-header">
                    <h2 class="section-title">
                        <i class="fas fa-server"></i>
                        Monitored Services
                    </h2>
                    <button class="add-service-btn">
                        <i class="fas fa-plus"></i>
                        Add Service
                    </button>
                </div>
                
                <div class="services-grid" id="servicesGrid">
                    {{range .Services}}
                    <div class="service-card {{.Status}}" data-service-id="{{.ID}}">
                        <div class="service-header">
                            <div class="service-name">{{.Name}}</div>
                            <div class="service-status status-{{.Status}}">
                                {{if eq .Status "up"}}
                                    <span class="status-indicator up"></span><i class="fas fa-check-circle"></i>
                                {{else if eq .Status "down"}}
                                    <span class="status-indicator down"></span><i class="fas fa-times-circle"></i>
                                {{else if eq .Status "degraded"}}
                                    <span class="status-indicator degraded"></span><i class="fas fa-exclamation-circle"></i>
                                {{else}}
                                    <span class="status-indicator unknown"></span><i class="fas fa-question-circle"></i>
                                {{end}}
                                {{.Status}}
                            </div>
                        </div>
                        <div class="service-details">
                            <div class="service-detail-row">
                                <strong>Type:</strong>
                                <span class="tooltip" data-tooltip="Protocol: {{.Type | title}}">{{.Type | title}}</span>
                            </div>
                            <div class="service-endpoint">{{.Endpoint}}</div>
                            <div class="service-detail-row">
                                <strong>Interval:</strong>
                                <span class="tooltip" data-tooltip="Check frequency">{{.Interval}}s</span>
                            </div>
                            {{if .LastCheck}}
                            <div class="service-detail-row">
                                <strong>Last Check:</strong>
                                <span class="tooltip" data-tooltip="{{.LastCheck.Format "2006-01-02 15:04:05"}}">{{.LastCheck.Format "15:04:05"}}</span>
                            </div>
                            {{end}}
                        </div>
                        <div class="service-metrics">
                            <div class="metric">
                                <div class="metric-value">99.9%</div>
                                <div class="metric-label">Uptime</div>
                            </div>
                            <div class="metric">
                                <div class="metric-value">45ms</div>
                                <div class="metric-label">Avg Response</div>
                            </div>
                            <div class="metric">
                                <div class="metric-value pulse">●</div>
                                <div class="metric-label">Live</div>
                            </div>
                        </div>
                    </div>
                    {{end}}
                </div>
            </div>
            
            <!-- Incidents Section -->
            <div class="incidents-section">
                <div class="incidents-header">
                    <i class="fas fa-exclamation-triangle"></i>
                    Recent Incidents
                </div>
                {{if .RecentIncidents}}
                    {{range .RecentIncidents}}
                    <div class="incident-card">
                        <div class="incident-title">{{.Title}}</div>
                        <div class="incident-meta">
                            <span><i class="fas fa-flag"></i> {{.Severity | title}}</span>
                            <span><i class="fas fa-info-circle"></i> {{.Status | title}}</span>
                            <span><i class="fas fa-clock"></i> {{.StartedAt.Format "Jan 02, 15:04"}}</span>
                        </div>
                    </div>
                    {{end}}
                {{else}}
                    <div class="no-incidents">
                        <i class="fas fa-check-circle" style="font-size: 3rem; color: #10b981; margin-bottom: 1rem;"></i>
                        <div>No recent incidents! 🎉</div>
                        <div style="font-size: 0.9rem; margin-top: 0.5rem;">All systems are running smoothly</div>
                    </div>
                {{end}}
            </div>
        </main>
    </div>
    
    <!-- Floating Action Button -->
    <button class="fab" onclick="location.reload()" title="Refresh Dashboard">
        <i class="fas fa-sync-alt"></i>
    </button>
    
    <script src="/static/dashboard.js"></script>
</body>
</html>
`

	t, err := template.New("dashboard").Parse(tmpl)
	if err != nil {
		logrus.WithError(err).Error("Failed to parse template")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	if err := t.Execute(w, data); err != nil {
		logrus.WithError(err).Error("Failed to execute template")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func (h *DashboardHandler) WebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		logrus.WithError(err).Error("Failed to upgrade WebSocket connection")
		return
	}
	defer conn.Close()

	logrus.Info("WebSocket client connected")

	// Send initial dashboard data
	data, err := h.getDashboardData()
	if err != nil {
		logrus.WithError(err).Error("Failed to get dashboard data for WebSocket")
		return
	}

	message := models.WebSocketMessage{
		Type: "dashboard_update",
		Data: data,
	}

	if err := conn.WriteJSON(message); err != nil {
		logrus.WithError(err).Error("Failed to send WebSocket message")
		return
	}

	// Keep connection alive and send periodic updates
	for {
		// Read message (ping/pong)
		_, _, err := conn.ReadMessage()
		if err != nil {
			logrus.WithError(err).Debug("WebSocket client disconnected")
			break
		}
	}
}

func (h *DashboardHandler) getDashboardData() (*models.DashboardData, error) {
	// Get services
	services, err := h.serviceService.GetAllServices()
	if err != nil {
		return nil, err
	}

	// Get recent incidents
	incidents, err := h.incidentService.GetAllIncidents(10)
	if err != nil {
		return nil, err
	}

	// Get metrics
	metrics, err := h.healthCheckService.GetMetrics()
	if err != nil {
		return nil, err
	}

	// Calculate service counts
	totalServices := len(services)
	servicesUp := 0
	servicesDown := 0
	servicesDegraded := 0

	for _, service := range services {
		switch service.Status {
		case models.ServiceStatusUp:
			servicesUp++
		case models.ServiceStatusDown:
			servicesDown++
		case models.ServiceStatusDegraded:
			servicesDegraded++
		}
	}

	// Determine system status
	systemStatus := "healthy"
	if servicesDown > 0 {
		systemStatus = "degraded"
	}
	if servicesDown > totalServices/2 {
		systemStatus = "critical"
	}

	return &models.DashboardData{
		Services:         services,
		RecentIncidents:  incidents,
		Metrics:          metrics,
		SystemStatus:     systemStatus,
		TotalServices:    totalServices,
		ServicesUp:       servicesUp,
		ServicesDown:     servicesDown,
		ServicesDegraded: servicesDegraded,
	}, nil
}

func (h *DashboardHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		logrus.WithError(err).Error("Failed to encode JSON response")
	}
}
