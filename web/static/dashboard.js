// Enhanced Dashboard JavaScript

class ServiceMonitorDashboard {
    constructor() {
        this.ws = null;
        this.reconnectInterval = null;
        this.updateInterval = null;
        this.isConnected = false;
        
        this.init();
    }
    
    init() {
        this.setupWebSocket();
        this.setupEventListeners();
        this.setupAutoRefresh();
        this.addInteractiveEffects();
        this.setupNotifications();
    }
    
    setupWebSocket() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/ws`;
        
        this.ws = new WebSocket(wsUrl);
        
        this.ws.onopen = () => {
            console.log('🟢 WebSocket connected');
            this.updateConnectionStatus(true);
            this.clearReconnectInterval();
        };
        
        this.ws.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                this.handleWebSocketMessage(data);
            } catch (error) {
                console.error('Error parsing WebSocket message:', error);
            }
        };
        
        this.ws.onclose = () => {
            console.log('🔴 WebSocket disconnected');
            this.updateConnectionStatus(false);
            this.scheduleReconnect();
        };
        
        this.ws.onerror = (error) => {
            console.error('WebSocket error:', error);
        };
    }
    
    handleWebSocketMessage(data) {
        switch (data.type) {
            case 'dashboard_update':
                this.updateDashboard(data.data);
                break;
            case 'service_status_change':
                this.updateServiceStatus(data.data);
                break;
            case 'new_incident':
                this.showIncidentNotification(data.data);
                break;
            default:
                console.log('Unknown message type:', data.type);
        }
    }
    
    updateConnectionStatus(connected) {
        this.isConnected = connected;
        const statusElement = document.getElementById('connectionStatus');
        const statusText = document.getElementById('statusText');
        
        if (connected) {
            statusElement.className = 'connection-status connected';
            statusText.innerHTML = '<i class="fas fa-wifi"></i> Connected';
        } else {
            statusElement.className = 'connection-status disconnected';
            statusText.innerHTML = '<i class="fas fa-wifi"></i> Disconnected';
        }
    }
    
    scheduleReconnect() {
        if (this.reconnectInterval) return;
        
        this.reconnectInterval = setInterval(() => {
            console.log('Attempting to reconnect...');
            this.setupWebSocket();
        }, 5000);
    }
    
    clearReconnectInterval() {
        if (this.reconnectInterval) {
            clearInterval(this.reconnectInterval);
            this.reconnectInterval = null;
        }
    }
    
    updateDashboard(data) {
        // Update statistics with smooth animation
        this.animateStatUpdate('.stat-card.total .stat-number', data.total_services || 0);
        this.animateStatUpdate('.stat-card.up .stat-number', data.services_up || 0);
        this.animateStatUpdate('.stat-card.down .stat-number', data.services_down || 0);
        this.animateStatUpdate('.stat-card.degraded .stat-number', data.services_degraded || 0);
        
        // Update last refresh time
        this.updateLastRefreshTime();
    }
    
    animateStatUpdate(selector, newValue) {
        const element = document.querySelector(selector);
        if (!element) return;
        
        const currentValue = parseInt(element.textContent) || 0;
        
        if (currentValue !== newValue) {
            element.style.transform = 'scale(1.1)';
            element.style.color = '#667eea';
            
            setTimeout(() => {
                element.textContent = newValue;
                element.style.transform = 'scale(1)';
                element.style.color = '';
            }, 150);
        }
    }
    
    updateServiceStatus(serviceData) {
        const serviceCard = document.querySelector(`[data-service-id="${serviceData.id}"]`);
        if (serviceCard) {
            // Update service card status
            serviceCard.className = `service-card ${serviceData.status}`;
            
            const statusElement = serviceCard.querySelector('.service-status');
            if (statusElement) {
                statusElement.className = `service-status status-${serviceData.status}`;
                statusElement.innerHTML = this.getStatusIcon(serviceData.status) + serviceData.status;
            }
            
            // Add visual feedback
            serviceCard.style.transform = 'scale(1.02)';
            setTimeout(() => {
                serviceCard.style.transform = '';
            }, 300);
        }
    }
    
    getStatusIcon(status) {
        const icons = {
            up: '<i class="fas fa-check-circle"></i> ',
            down: '<i class="fas fa-times-circle"></i> ',
            degraded: '<i class="fas fa-exclamation-circle"></i> ',
            unknown: '<i class="fas fa-question-circle"></i> '
        };
        return icons[status] || icons.unknown;
    }
    
    showIncidentNotification(incident) {
        if ('Notification' in window && Notification.permission === 'granted') {
            new Notification('New Incident', {
                body: incident.title,
                icon: '/static/favicon.ico',
                tag: `incident-${incident.id}`
            });
        }
        
        // Show in-app notification
        this.showToast(`🚨 ${incident.title}`, 'error');
    }
    
    showToast(message, type = 'info') {
        const toast = document.createElement('div');
        toast.className = `toast toast-${type}`;
        toast.innerHTML = `
            <div class="toast-content">
                <span>${message}</span>
                <button class="toast-close" onclick="this.parentElement.parentElement.remove()">
                    <i class="fas fa-times"></i>
                </button>
            </div>
        `;
        
        // Add toast styles if not already present
        if (!document.querySelector('#toast-styles')) {
            const styles = document.createElement('style');
            styles.id = 'toast-styles';
            styles.textContent = `
                .toast {
                    position: fixed;
                    top: 20px;
                    right: 20px;
                    background: white;
                    border-radius: 12px;
                    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
                    z-index: 10000;
                    animation: slideInRight 0.3s ease-out;
                    max-width: 400px;
                }
                .toast-error { border-left: 4px solid #ef4444; }
                .toast-success { border-left: 4px solid #10b981; }
                .toast-info { border-left: 4px solid #3b82f6; }
                .toast-content {
                    display: flex;
                    justify-content: space-between;
                    align-items: center;
                    padding: 1rem;
                }
                .toast-close {
                    background: none;
                    border: none;
                    cursor: pointer;
                    color: #64748b;
                    margin-left: 1rem;
                }
                @keyframes slideInRight {
                    from { transform: translateX(100%); opacity: 0; }
                    to { transform: translateX(0); opacity: 1; }
                }
            `;
            document.head.appendChild(styles);
        }
        
        document.body.appendChild(toast);
        
        // Auto remove after 5 seconds
        setTimeout(() => {
            if (toast.parentElement) {
                toast.remove();
            }
        }, 5000);
    }
    
    setupEventListeners() {
        // Mobile menu toggle
        const menuToggle = document.createElement('button');
        menuToggle.className = 'mobile-menu-toggle';
        menuToggle.innerHTML = '<i class="fas fa-bars"></i>';
        menuToggle.style.cssText = `
            display: none;
            position: fixed;
            top: 1rem;
            left: 1rem;
            z-index: 1001;
            background: rgba(255, 255, 255, 0.9);
            border: none;
            border-radius: 8px;
            padding: 12px;
            cursor: pointer;
            backdrop-filter: blur(10px);
        `;
        
        menuToggle.addEventListener('click', () => {
            document.querySelector('.sidebar').classList.toggle('open');
        });
        
        document.body.appendChild(menuToggle);
        
        // Show mobile menu toggle on small screens
        const mediaQuery = window.matchMedia('(max-width: 768px)');
        const handleMediaQuery = (e) => {
            menuToggle.style.display = e.matches ? 'block' : 'none';
        };
        mediaQuery.addListener(handleMediaQuery);
        handleMediaQuery(mediaQuery);
        
        // Close sidebar when clicking outside on mobile
        document.addEventListener('click', (e) => {
            if (window.innerWidth <= 768) {
                const sidebar = document.querySelector('.sidebar');
                const menuToggle = document.querySelector('.mobile-menu-toggle');
                
                if (!sidebar.contains(e.target) && !menuToggle.contains(e.target)) {
                    sidebar.classList.remove('open');
                }
            }
        });
        
        // Keyboard shortcuts
        document.addEventListener('keydown', (e) => {
            if (e.ctrlKey || e.metaKey) {
                switch (e.key) {
                    case 'r':
                        e.preventDefault();
                        this.refreshDashboard();
                        break;
                    case 'k':
                        e.preventDefault();
                        this.focusSearch();
                        break;
                }
            }
        });
    }
    
    setupAutoRefresh() {
        // Refresh every 30 seconds
        this.updateInterval = setInterval(() => {
            if (this.isConnected) {
                this.refreshDashboard();
            }
        }, 30000);
    }
    
    refreshDashboard() {
        // Add loading state
        const fab = document.querySelector('.fab');
        if (fab) {
            fab.innerHTML = '<div class="loading"></div>';
            fab.style.pointerEvents = 'none';
        }
        
        // Simulate refresh (in real app, this would fetch new data)
        setTimeout(() => {
            location.reload();
        }, 500);
    }
    
    addInteractiveEffects() {
        // Add hover effects to cards
        const cards = document.querySelectorAll('.service-card, .stat-card');
        cards.forEach(card => {
            card.addEventListener('mouseenter', function() {
                this.style.transform = 'translateY(-4px)';
            });
            
            card.addEventListener('mouseleave', function() {
                this.style.transform = 'translateY(0)';
            });
        });
        
        // Add click effects to buttons
        const buttons = document.querySelectorAll('button, .nav-link');
        buttons.forEach(button => {
            button.addEventListener('click', function(e) {
                // Create ripple effect
                const ripple = document.createElement('span');
                const rect = this.getBoundingClientRect();
                const size = Math.max(rect.width, rect.height);
                const x = e.clientX - rect.left - size / 2;
                const y = e.clientY - rect.top - size / 2;
                
                ripple.style.cssText = `
                    position: absolute;
                    width: ${size}px;
                    height: ${size}px;
                    left: ${x}px;
                    top: ${y}px;
                    background: rgba(255, 255, 255, 0.3);
                    border-radius: 50%;
                    transform: scale(0);
                    animation: ripple 0.6s linear;
                    pointer-events: none;
                `;
                
                this.style.position = 'relative';
                this.style.overflow = 'hidden';
                this.appendChild(ripple);
                
                setTimeout(() => ripple.remove(), 600);
            });
        });
        
        // Add ripple animation
        if (!document.querySelector('#ripple-styles')) {
            const styles = document.createElement('style');
            styles.id = 'ripple-styles';
            styles.textContent = `
                @keyframes ripple {
                    to {
                        transform: scale(4);
                        opacity: 0;
                    }
                }
            `;
            document.head.appendChild(styles);
        }
    }
    
    setupNotifications() {
        // Request notification permission
        if ('Notification' in window && Notification.permission === 'default') {
            Notification.requestPermission();
        }
    }
    
    updateLastRefreshTime() {
        const now = new Date();
        const timeString = now.toLocaleTimeString();
        
        // Add or update last refresh indicator
        let refreshIndicator = document.querySelector('.last-refresh');
        if (!refreshIndicator) {
            refreshIndicator = document.createElement('div');
            refreshIndicator.className = 'last-refresh';
            refreshIndicator.style.cssText = `
                position: fixed;
                bottom: 1rem;
                left: 1rem;
                background: rgba(255, 255, 255, 0.9);
                padding: 8px 12px;
                border-radius: 20px;
                font-size: 0.75rem;
                color: #64748b;
                backdrop-filter: blur(10px);
                z-index: 1000;
            `;
            document.body.appendChild(refreshIndicator);
        }
        
        refreshIndicator.textContent = `Last updated: ${timeString}`;
    }
    
    // Cleanup method
    destroy() {
        if (this.ws) {
            this.ws.close();
        }
        if (this.reconnectInterval) {
            clearInterval(this.reconnectInterval);
        }
        if (this.updateInterval) {
            clearInterval(this.updateInterval);
        }
    }
}

// Initialize dashboard when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    window.dashboard = new ServiceMonitorDashboard();
});

// Cleanup on page unload
window.addEventListener('beforeunload', () => {
    if (window.dashboard) {
        window.dashboard.destroy();
    }
});