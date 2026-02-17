// Entry view logic (log sets for exercise)

const EntryView = {
    date: null,
    exerciseId: null,
    exerciseData: null,
    sets: [],
    currentWeight: 80,
    currentReps: 10,
    
    init() {
        // Get params from URL
        const params = state.getUrlParams();
        this.date = params.get('workout_date') || state.getLocalDate();
        this.exerciseId = parseInt(params.get('exercise_id')) || 0;
        
        if (!this.exerciseId) {
            showError('No exercise selected');
            state.navigate('workout.html', { workout_date: this.date });
            return;
        }
        
        // Load data
        this.loadData();
        
        // Attach events
        this.attachEvents();
    },
    
    async loadData() {
        try {
            const data = await api.getExerciseSets(this.date, this.exerciseId);
            this.exerciseData = data;
            this.sets = data.sets || [];
            this.render();
        } catch (err) {
            // Error handled
        }
    },
    
    render() {
        this.renderHeader();
        this.renderWeight();
        this.renderReps();
        this.renderSets();
    },
    
    renderHeader() {
        const titleEl = document.getElementById('exerciseTitle');
        const subtitleEl = document.getElementById('exerciseSubtitle');
        
        if (titleEl) titleEl.textContent = this.exerciseData.exercise_name || 'Unknown';
        if (subtitleEl) {
            const pr = this.exerciseData.personal_record;
            subtitleEl.textContent = pr ? `PR: ${pr.weight}kg x ${pr.reps}` : 'Log your sets';
        }
    },
    
    renderWeight() {
        const weightEl = document.getElementById('weightValue');
        if (weightEl) weightEl.textContent = this.currentWeight;
    },
    
    renderReps() {
        const repsEl = document.getElementById('repsCount');
        if (repsEl) repsEl.textContent = this.currentReps;
    },
    
    renderSets() {
        const listEl = document.getElementById('setsList');
        const subtitleEl = document.querySelector('.history-subtitle');
        
        if (!listEl) return;
        
        if (subtitleEl) {
            subtitleEl.textContent = `${this.sets.length} sets completed`;
        }
        
        if (this.sets.length === 0) {
            listEl.innerHTML = '<div style="text-align: center; color: var(--text-muted); padding: 20px;">No sets yet. Log your first set!</div>';
            return;
        }
        
        listEl.innerHTML = this.sets.map((set, index) => `
            <div class="set-card" data-media-type="banani-button">
                <div class="set-left">
                    <div class="set-index">${this.sets.length - index}</div>
                    <div class="set-details">
                        <span class="weight-pill">${set.weight}kg</span>
                        <span class="reps-text">x ${set.reps} reps</span>
                    </div>
                </div>
                <div class="set-time">${state.timeAgo(set.timestamp)}</div>
            </div>
        `).join('');
    },
    
    attachEvents() {
        // Weight adjustment (ruler click)
        const ruler = document.querySelector('.ruler-container');
        if (ruler) {
            ruler.addEventListener('click', (e) => {
                const rect = ruler.getBoundingClientRect();
                const x = e.clientX - rect.left;
                const percent = x / rect.width;
                
                // Map to weight range 20-200kg
                this.currentWeight = Math.round(20 + percent * 180);
                this.renderWeight();
            });
        }
        
        // Reps buttons
        const minusBtn = document.getElementById('repsMinus');
        const plusBtn = document.getElementById('repsPlus');
        
        if (minusBtn) {
            minusBtn.addEventListener('click', () => {
                if (this.currentReps > 1) {
                    this.currentReps--;
                    this.renderReps();
                }
            });
        }
        
        if (plusBtn) {
            plusBtn.addEventListener('click', () => {
                if (this.currentReps < 100) {
                    this.currentReps++;
                    this.renderReps();
                }
            });
        }
        
        // Log set button
        const logBtn = document.getElementById('logSetBtn');
        if (logBtn) {
            logBtn.addEventListener('click', () => this.logSet());
        }
    },
    
    async logSet() {
        try {
            const result = await api.createSet(this.date, this.exerciseId, {
                weight: this.currentWeight,
                reps: this.currentReps
            });
            
            // Add to sets list
            this.sets.unshift({
                set_id: result.set_id,
                weight: result.weight,
                reps: result.reps,
                timestamp: result.timestamp,
                one_rm: result.one_rm
            });
            
            this.renderSets();
            
            // Navigate to timer
            state.navigate('timer.html', {
                workout_date: this.date,
                exercise_id: this.exerciseId,
                rest_seconds: result.rest_timer_seconds
            });
            
        } catch (err) {
            // Error handled
        }
    }
};

window.EntryView = EntryView;
