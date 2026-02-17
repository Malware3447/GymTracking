// API client for Gym Tracking App
// TODO: Добавить валидацию initData с bot_token в продакшене

const API_BASE = '/api';

// Get Telegram WebApp initData
function getInitData() {
    if (window.Telegram && window.Telegram.WebApp) {
        return window.Telegram.WebApp.initData;
    }
    return '';
}

// Get user ID for development
function getUserId() {
    // For development - using fixed user ID
    // In production, extract from validated initData
    return '123456789';
}

// API request helper
async function apiRequest(endpoint, options = {}) {
    const url = `${API_BASE}${endpoint}`;
    
    const headers = {
        'Content-Type': 'application/json',
        ...options.headers
    };

    // Add auth headers
    const initData = getInitData();
    if (initData) {
        headers['X-Telegram-Init-Data'] = initData;
    } else {
        // Development fallback
        headers['X-Telegram-User-ID'] = getUserId();
    }

    try {
        const response = await fetch(url, {
            ...options,
            headers
        });

        if (!response.ok) {
            const error = await response.json().catch(() => ({ error: 'Request failed' }));
            throw new Error(error.error || `HTTP ${response.status}`);
        }

        return response.json();
    } catch (err) {
        // API Error occurred - shown to user via showError
        showError(err.message);
        throw err;
    }
}

// Show error using Telegram WebApp or alert
function showError(message) {
    if (window.Telegram && window.Telegram.WebApp) {
        window.Telegram.WebApp.showAlert(message);
    } else {
        alert(message);
    }
}

// API Methods
const api = {
    // Profile
    getProfile: () => apiRequest('/profile'),

    // Workouts
    getWorkout: (date) => apiRequest(`/workouts/${date}`),

    // Exercises
    getExerciseSuggestions: (query = '', limit = 10) => 
        apiRequest(`/exercises/suggestions?q=${encodeURIComponent(query)}&limit=${limit}`),
    
    createExercise: (data) => apiRequest('/exercises', {
        method: 'POST',
        body: JSON.stringify(data)
    }),

    // Sets
    getExerciseSets: (date, exerciseId) => 
        apiRequest(`/workouts/${date}/exercises/${exerciseId}/sets`),
    
    createSet: (date, exerciseId, data) => 
        apiRequest(`/workouts/${date}/exercises/${exerciseId}/sets`, {
            method: 'POST',
            body: JSON.stringify(data)
        }),

    // Statistics
    getExerciseStatistics: (exerciseId, period = '30d') => 
        apiRequest(`/exercises/${exerciseId}/statistics?period=${period}`)
};

// Export for use in other modules
window.api = api;
window.showError = showError;
