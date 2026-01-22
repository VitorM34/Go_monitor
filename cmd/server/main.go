package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"service-monitor/internal/config"
	"service-monitor/internal/handlers"
	"service-monitor/internal/repositories"
	"service-monitor/internal/services"
	"service-monitor/internal/workers"
	"service-monitor/pkg/database"
	"service-monitor/pkg/logger"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

func main() {
	// Initialize logger
	logger.Init()

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		logrus.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(cfg.DatabaseURL); err != nil {
		logrus.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	serviceRepo := repositories.NewServiceRepository(db)
	healthCheckRepo := repositories.NewHealthCheckRepository(db)
	incidentRepo := repositories.NewIncidentRepository(db)
	alertRepo := repositories.NewAlertRepository(db)

	// Initialize services
	serviceService := services.NewServiceService(serviceRepo)
	healthCheckService := services.NewHealthCheckService(healthCheckRepo)
	incidentService := services.NewIncidentService(incidentRepo)
	alertService := services.NewAlertService(alertRepo, cfg)
	monitoringService := services.NewMonitoringService(
		serviceService,
		healthCheckService,
		incidentService,
		alertService,
	)

	// Initialize handlers
	serviceHandler := handlers.NewServiceHandler(serviceService)
	healthCheckHandler := handlers.NewHealthCheckHandler(healthCheckService)
	incidentHandler := handlers.NewIncidentHandler(incidentService)
	dashboardHandler := handlers.NewDashboardHandler(serviceService, healthCheckService, incidentService)

	// Setup routes
	router := setupRoutes(serviceHandler, healthCheckHandler, incidentHandler, dashboardHandler)

	// Start monitoring workers
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	monitoringWorker := workers.NewMonitoringWorker(monitoringService, cfg.WorkerPoolSize)
	go monitoringWorker.Start(ctx)

	// Start HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logrus.Infof("Server starting on port %d", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logrus.Errorf("Server forced to shutdown: %v", err)
	}

	logrus.Info("Server exited")
}

func setupRoutes(
	serviceHandler *handlers.ServiceHandler,
	healthCheckHandler *handlers.HealthCheckHandler,
	incidentHandler *handlers.IncidentHandler,
	dashboardHandler *handlers.DashboardHandler,
) *mux.Router {
	router := mux.NewRouter()

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Services
	api.HandleFunc("/services", serviceHandler.CreateService).Methods("POST")
	api.HandleFunc("/services", serviceHandler.GetServices).Methods("GET")
	api.HandleFunc("/services/{id}", serviceHandler.GetService).Methods("GET")
	api.HandleFunc("/services/{id}", serviceHandler.UpdateService).Methods("PUT")
	api.HandleFunc("/services/{id}", serviceHandler.DeleteService).Methods("DELETE")

	// Health checks
	api.HandleFunc("/services/{id}/healthchecks", healthCheckHandler.GetHealthChecks).Methods("GET")
	api.HandleFunc("/metrics", healthCheckHandler.GetMetrics).Methods("GET")

	// Incidents
	api.HandleFunc("/incidents", incidentHandler.GetIncidents).Methods("GET")
	api.HandleFunc("/incidents/{id}", incidentHandler.GetIncident).Methods("GET")

	// Health endpoint
	api.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
	}).Methods("GET")

	// Dashboard routes
	router.HandleFunc("/", dashboardHandler.Dashboard).Methods("GET")
	router.HandleFunc("/ws", dashboardHandler.WebSocket).Methods("GET")

	// Static files
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static/"))))

	// Middleware
	router.Use(loggingMiddleware)
	router.Use(corsMiddleware)

	return router
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logrus.WithFields(logrus.Fields{
			"method":   r.Method,
			"path":     r.URL.Path,
			"duration": time.Since(start),
			"ip":       r.RemoteAddr,
		}).Info("HTTP request")
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
