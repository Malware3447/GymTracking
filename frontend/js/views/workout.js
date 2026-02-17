// Workout view logic

const WorkoutView = {
    date: null,
    workoutData: null,
    
    init() {
        // Get date from URL or use today
        const params = state.getUrlParams();
        this.date = params.get('workout_date') || state.getLocalDate();
        
        // Update date display
        this.updateDateDisplay();
        
        // Load workout data
        this.loadWorkout();
        
        // Attach events
        this.attachEvents();
    },
    
    updateDateDisplay() {
        const dateLabel = document.getElementById('dateLabel');
        if (dateLabel) {
            dateLabel.textContent = state.formatDate(this.date);
        }
    },
    
    async loadWorkout() {
        try {
            this.workoutData = await api.getWorkout(this.date);
            this.render();
        } catch (err) {
            // Error handled
        }
    },
    
    render() {
        this.renderSummary();
        this.renderExercises();
    },
    
    renderSummary() {
        const totalVolume = this.workoutData.exercises.reduce((sum, ex) => sum + ex.total_volume, 0);
        
        const volumeEl = document.getElementById('totalVolume');
        const durationEl = document.getElementById('duration');
        
        if (volumeEl) volumeEl.textContent = Math.round(totalVolume).toLocaleString();
        if (durationEl) durationEl.textContent = this.workoutData.duration_minutes || 0;
    },
    
    renderExercises() {
        const listEl = document.getElementById('exercisesList');
        const emptyEl = document.getElementById('emptyState');
        
        if (!listEl) return;
        
        if (this.workoutData.exercises.length === 0) {
            listEl.innerHTML = '';
            if (emptyEl) emptyEl.style.display = 'block';
            return;
        }
        
        if (emptyEl) emptyEl.style.display = 'none';
        
        listEl.innerHTML = this.workoutData.exercises.map(ex => `
            <div class="exercise-card" data-exercise-id="${ex.exercise_id}" data-media-type="banani-button">
                <div class="card-left">
                    <div class="exercise-name">${state.escapeHtml(ex.name)}</div>
                    <div class="exercise-meta">
                        ${ex.muscle_group ? `<span class="meta-badge">${state.escapeHtml(ex.muscle_group)}</span>` : ''}
                        <span>${ex.sets_count} sets</span>
                    </div>
                </div>
                <div class="card-right">
                    <div class="set-count">${ex.sets_count}</div>
                    <div class="set-label">SETS</div>
                </div>
            </div>
        `).join('');
        
        // Add click handlers
        listEl.querySelectorAll('.exercise-card').forEach(card => {
            card.addEventListener('click', () => {
                const exerciseId = card.dataset.exerciseId;
                state.navigate('entry.html', { workout_date: this.date, exercise_id: exerciseId });
            });
        });
    },
    
    attachEvents() {
        // Date selector
        const dateSelector = document.getElementById('dateSelector');
        if (dateSelector) {
            dateSelector.addEventListener('click', () => {
                const newDate = prompt('Enter date (YYYY-MM-DD):', this.date);
                if (newDate && /^\d{4}-\d{2}-\d{2}$/.test(newDate)) {
                    this.date = newDate;
                    window.history.replaceState({}, '', `?workout_date=${this.date}`);
                    this.updateDateDisplay();
                    this.loadWorkout();
                }
            });
        }
        
        // Add exercise button
        const addBtn = document.getElementById('addExerciseBtn');
        if (addBtn) {
            addBtn.addEventListener('click', () => {
                ExercisePicker.open((exercise) => {
                    // Navigate to entry page with new exercise
                    state.navigate('entry.html', { 
                        workout_date: this.date, 
                        exercise_id: exercise.id 
                    });
                });
            });
        }
    }
};

window.WorkoutView = WorkoutView;
