// Global state management for Gym Tracking App

const state = {
    // User data
    user: null,
    
    // Current workout data
    currentDate: null,
    currentWorkout: null,
    
    // Current exercise data
    currentExercise: null,
    exerciseSets: [],
    
    // UI state
    isLoading: false,
    
    // Timer state
    timerEndTime: null,
    timerInterval: null,
    
    // Initialize state
    init() {
        this.currentDate = this.getLocalDate();
    },
    
    // Get local date in YYYY-MM-DD format (Canada locale gives YYYY-MM-DD)
    getLocalDate() {
        return new Date().toLocaleDateString('en-CA');
    },
    
    // Format date for display
    formatDate(dateStr) {
        const today = this.getLocalDate();
        if (dateStr === today) return 'Today';
        
        const date = new Date(dateStr + 'T00:00:00');
        return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
    },
    
    // Format time ago
    timeAgo(timestamp) {
        const date = new Date(timestamp);
        const now = new Date();
        const diffMs = now - date;
        const diffMins = Math.floor(diffMs / 60000);
        
        if (diffMins < 1) return 'Just now';
        if (diffMins < 60) return `${diffMins}m ago`;
        
        const diffHours = Math.floor(diffMins / 60);
        if (diffHours < 24) return `${diffHours}h ago`;
        
        return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
    },
    
    // Format timer display (mm:ss)
    formatTimer(seconds) {
        const mins = Math.floor(seconds / 60);
        const secs = seconds % 60;
        return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
    },
    
    // Calculate 1RM using Brzycki formula
    calculateOneRM(weight, reps) {
        if (reps <= 0 || reps >= 37) return weight;
        return weight * (36 / (37 - reps));
    },
    
    // Escape HTML
    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    },
    
    // Get URL parameters
    getUrlParams() {
        return new URLSearchParams(window.location.search);
    },
    
    // Navigate to page with params
    navigate(page, params = {}) {
        const queryString = Object.entries(params)
            .map(([k, v]) => `${k}=${encodeURIComponent(v)}`)
            .join('&');
        window.location.href = queryString ? `${page}?${queryString}` : page;
    }
};

// Initialize on load
state.init();

// Export
window.state = state;
