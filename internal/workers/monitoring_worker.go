package workers

import (
	"context"
	"service-monitor/internal/models"
	"service-monitor/internal/services"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

type MonitoringWorker struct {
	monitoringService *services.MonitoringService
	workerPoolSize    int

	// Channels for work distribution
	serviceChan chan int
	stopChan    chan struct{}
	wg          sync.WaitGroup
}

func NewMonitoringWorker(monitoringService *services.MonitoringService, workerPoolSize int) *MonitoringWorker {
	return &MonitoringWorker{
		monitoringService: monitoringService,
		workerPoolSize:    workerPoolSize,
		serviceChan:       make(chan int, workerPoolSize*2),
		stopChan:          make(chan struct{}),
	}
}

func (w *MonitoringWorker) Start(ctx context.Context) {
	logrus.WithField("worker_pool_size", w.workerPoolSize).Info("Starting monitoring worker")

	// Start worker goroutines
	for i := 0; i < w.workerPoolSize; i++ {
		w.wg.Add(1)
		go w.worker(ctx, i)
	}

	// Start scheduler
	w.wg.Add(1)
	go w.scheduler(ctx)

	// Start alert processor
	w.wg.Add(1)
	go w.alertProcessor(ctx)

	// Wait for context cancellation
	<-ctx.Done()
	logrus.Info("Shutting down monitoring worker")

	close(w.stopChan)
	w.wg.Wait()

	logrus.Info("Monitoring worker stopped")
}

func (w *MonitoringWorker) scheduler(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(10 * time.Second) // Check every 10 seconds
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopChan:
			return
		case <-ticker.C:
			w.scheduleChecks(ctx)
		}
	}
}

func (w *MonitoringWorker) scheduleChecks(ctx context.Context) {
	// For now, we'll create a simple check - in a real implementation,
	// you would get services from a service layer
	logrus.Debug("Scheduling service checks")

	// This is a placeholder - in the real implementation, you would:
	// 1. Get enabled services from the database
	// 2. Check if it's time to run each check
	// 3. Queue services for checking

	// For demonstration, we'll just log
	select {
	case <-ctx.Done():
		return
	default:
		// Queue a dummy service check
		select {
		case w.serviceChan <- 1:
			logrus.Debug("Queued service check")
		default:
			logrus.Warn("Worker pool is busy, skipping check")
		}
	}
}

func (w *MonitoringWorker) shouldRunCheck(service *models.Service, now time.Time) bool {
	if service.LastCheck == nil {
		return true // Never checked before
	}

	nextCheck := service.LastCheck.Add(time.Duration(service.Interval) * time.Second)
	return now.After(nextCheck)
}

func (w *MonitoringWorker) worker(ctx context.Context, workerID int) {
	defer w.wg.Done()

	logrus.WithField("worker_id", workerID).Debug("Worker started")

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopChan:
			return
		case serviceID := <-w.serviceChan:
			w.processService(ctx, serviceID, workerID)
		}
	}
}

func (w *MonitoringWorker) processService(ctx context.Context, serviceID int, workerID int) {
	logrus.WithFields(logrus.Fields{
		"worker_id":  workerID,
		"service_id": serviceID,
	}).Debug("Processing service check")

	// Create timeout context for this check
	checkCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Simulate a service check
	select {
	case <-checkCtx.Done():
		logrus.WithField("service_id", serviceID).Warn("Service check timed out")
	case <-time.After(100 * time.Millisecond):
		logrus.WithFields(logrus.Fields{
			"worker_id":  workerID,
			"service_id": serviceID,
			"status":     "success",
			"latency":    100,
		}).Debug("Service check completed")
	}
}

func (w *MonitoringWorker) alertProcessor(ctx context.Context) {
	defer w.wg.Done()

	ticker := time.NewTicker(30 * time.Second) // Process alerts every 30 seconds
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stopChan:
			return
		case <-ticker.C:
			logrus.Debug("Processing pending alerts")
			// In a real implementation, this would process pending alerts
		}
	}
}
