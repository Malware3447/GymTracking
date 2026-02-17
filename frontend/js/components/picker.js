// Exercise picker/modal component

const ExercisePicker = {
    modalContainer: null,
    onSelect: null,
    
    async open(onSelectCallback) {
        this.onSelect = onSelectCallback;
        
        // Load modal template
        try {
            const response = await fetch('pattern/exercise_modal.html');
            const html = await response.text();
            this.render(html);
        } catch (err) {
            // Error handled
            showError('Failed to load exercise picker');
        }
    },
    
    render(html) {
        // Create modal container
        this.modalContainer = document.createElement('div');
        this.modalContainer.id = 'exercisePickerModal';
        this.modalContainer.innerHTML = html;
        document.body.appendChild(this.modalContainer);
        
        // Initialize modal functionality
        this.initModal();
        
        // Load suggestions
        this.loadSuggestions();
    },
    
    initModal() {
        const modal = this.modalContainer.querySelector('.modal-backdrop');
        const closeBtn = this.modalContainer.querySelector('.close-btn');
        const input = this.modalContainer.querySelector('.input-field');
        const startBtn = this.modalContainer.querySelector('.start-btn');
        
        // Close on backdrop click
        modal.addEventListener('click', (e) => {
            if (e.target === modal) {
                this.close();
            }
        });
        
        // Close button
        closeBtn.addEventListener('click', () => this.close());
        
        // Input handling
        input.contentEditable = true;
        input.textContent = '';
        input.setAttribute('placeholder', 'e.g. Deadlift');
        
        input.addEventListener('input', (e) => {
            const value = e.target.textContent.trim();
            this.loadSuggestions(value);
        });
        
        // Start button
        startBtn.addEventListener('click', () => {
            const name = input.textContent.trim();
            if (name) {
                this.selectExercise(name);
            }
        });
    },
    
    async loadSuggestions(query = '') {
        try {
            const data = await api.getExerciseSuggestions(query, 10);
            this.renderSuggestions(data.suggestions);
        } catch (err) {
            // Error handled
        }
    },
    
    renderSuggestions(suggestions) {
        const grid = this.modalContainer.querySelector('.suggestions-grid');
        if (!grid) return;
        
        const defaultChips = ['Bench Press', 'Squat', 'Deadlift', 'Overhead Press', 'Pull Up', 'Dips'];
        const chips = suggestions.length > 0 
            ? suggestions.map(s => s.name)
            : defaultChips;
        
        grid.innerHTML = chips.map((name, i) => `
            <div class="chip ${i === 0 ? 'active' : ''}" data-name="${state.escapeHtml(name)}" data-media-type="banani-button">
                ${state.escapeHtml(name)}
            </div>
        `).join('');
        
        // Add click handlers
        grid.querySelectorAll('.chip').forEach(chip => {
            chip.addEventListener('click', () => {
                const name = chip.dataset.name;
                const input = this.modalContainer.querySelector('.input-field');
                input.textContent = name;
                
                // Update active state
                grid.querySelectorAll('.chip').forEach(c => c.classList.remove('active'));
                chip.classList.add('active');
            });
        });
    },
    
    async selectExercise(name) {
        try {
            // Create or get exercise
            const exercise = await api.createExercise({ name });
            
            if (this.onSelect) {
                this.onSelect(exercise);
            }
            
            this.close();
        } catch (err) {
            // Error handled
        }
    },
    
    close() {
        if (this.modalContainer) {
            this.modalContainer.remove();
            this.modalContainer = null;
        }
    }
};

window.ExercisePicker = ExercisePicker;
