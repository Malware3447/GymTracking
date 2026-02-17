// Timer view logic

const TimerView = {
    date: null,
    exerciseId: null,
    restSeconds: 120,
    timeRemaining: 0,
    timerInterval: null,
    sets: [],
    
    init() {
        // Get params from URL
        const params = state.getUrlParams();
        this.date = params.get('workout_date') || state.getLocalDate();
        this.exerciseId = parseInt(params.get('exercise_id')) || 0;
        this.restSeconds = parseInt(params.get('rest_seconds')) || 120;
        
        if (!this.exerciseId) {
            state.navigate('workout.html', { workout_date: this.date });
            return;
        }
        
        // Initialize timer
        this.timeRemaining = this.restSeconds;
        
        // Load data
        this.loadData();
        
        // Attach events
        this.attachEvents();
        
        // Start timer
        this.startTimer();
    },
    
    async loadData() {
        try {
            const data = await api.getExerciseSets(this.date, this.exerciseId);
            this.sets = data.sets || [];
            this.render();
        } catch (err) {
            // Error handled
        }
    },
    
    render() {
        this.renderHeader();
        this.renderSets();
        this.updateTimerDisplay();
    },
    
    renderHeader() {
        const titleEl = document.querySelector('.exercise-title');
        const subtitleEl = document.querySelector('.exercise-subtitle');
        
        if (titleEl && this.sets.length > 0) {
            // Get exercise name from first set (we need to fetch it)
            titleEl.textContent = 'Rest Timer';
        }
        if (subtitleEl) {
            subtitleEl.textContent = 'Recover and prepare for next set';
        }
    },
    
    renderSets() {
        const listEl = document.querySelector('.set-list');
        if (!listEl) return;
        
        if (this.sets.length === 0) {
            listEl.innerHTML = '<div style="text-align: center; color: var(--text-muted); padding: 20px;">No sets logged yet</div>';
            return;
        }
        
        listEl.innerHTML = this.sets.slice(0, 3).map((set, index) => `
            <div class="set-card" data-media-type="banani-button">
                <div class="set-left">
                    <div class="set-index">${this.sets.length - index}</div>
                    <div class="set-details">
                        <div class="weight-pill">${set.weight}kg</div>
                        <span class="reps-text">x ${set.reps} reps</span>
                    </div>
                </div>
                <div class="set-time">${state.timeAgo(set.timestamp)}</div>
            </div>
        `).join('');
    },
    
    startTimer() {
        this.updateTimerDisplay();
        this.updateProgressRing();
        
        this.timerInterval = setInterval(() => {
            this.timeRemaining--;
            this.updateTimerDisplay();
            this.updateProgressRing();
            
            if (this.timeRemaining <= 0) {
                this.timerComplete();
            }
        }, 1000);
    },
    
    updateTimerDisplay() {
        const timerEl = document.querySelector('.timer-value');
        if (timerEl) {
            timerEl.textContent = state.formatTimer(this.timeRemaining);
        }
    },
    
    updateProgressRing() {
        const ring = document.querySelector('.timer-ring');
        if (!ring) return;
        
        const progress = (this.restSeconds - this.timeRemaining) / this.restSeconds;
        const percentage = Math.min(100, Math.max(0, progress * 100));
        
        ring.style.background = `conic-gradient(var(--primary) 0% ${percentage}%, #1c1c21 ${percentage}% 100%)`;
    },
    
    timerComplete() {
        this.stopTimer();
        
        // Vibrate if supported
        if (navigator.vibrate) {
            navigator.vibrate([200, 100, 200]);
        }
        
        // Show notification
        if (window.Telegram && window.Telegram.WebApp) {
            window.Telegram.WebApp.showAlert('Rest time is over! Ready for next set?');
        }
    },
    
    stopTimer() {
        if (this.timerInterval) {
            clearInterval(this.timerInterval);
            this.timerInterval = null;
        }
    },
    
    attachEvents() {
        // +30s button
        const add30Btn = document.querySelector('.btn-secondary');
        if (add30Btn) {
            add30Btn.addEventListener('click', () => {
                this.timeRemaining += 30;
                this.updateTimerDisplay();
            });
        }
        
        // Skip Rest button
        const skipBtn = document.querySelector('.btn-primary');
        if (skipBtn) {
            skipBtn.addEventListener('click', () => {
                this.stopTimer();
                this.goBack();
            });
        }
    },
    
    goBack() {
        // Navigate back to entry page
        state.navigate('entry.html', {
            workout_date: this.date,
            exercise_id: this.exerciseId
        });
    }
};

// Cleanup on page unload
window.addEventListener('beforeunload', () => {
    if (TimerView.timerInterval) {
        clearInterval(TimerView.timerInterval);
    }
});

window.TimerView = TimerView;
