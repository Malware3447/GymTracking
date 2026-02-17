// Statistics view logic

const StatsView = {
    currentExerciseId: null,
    currentPeriod: '30d',
    statistics: null,
    
    init() {
        // Get exercise from URL or use default
        const params = state.getUrlParams();
        this.currentExerciseId = parseInt(params.get('exercise_id')) || null;
        this.currentPeriod = params.get('period') || '30d';
        
        // Attach events
        this.attachEvents();
        
        // Load data if exercise selected
        if (this.currentExerciseId) {
            this.loadStatistics();
        } else {
            this.showExerciseSelector();
        }
    },
    
    async loadStatistics() {
        try {
            this.statistics = await api.getExerciseStatistics(this.currentExerciseId, this.currentPeriod);
            this.render();
        } catch (err) {
            // Error handled
        }
    },
    
    render() {
        this.renderHeader();
        this.renderChart();
        this.renderRecords();
    },
    
    renderHeader() {
        const selector = document.querySelector('.selector-value');
        if (selector && this.statistics) {
            selector.innerHTML = `${state.escapeHtml(this.statistics.exercise_name)} <iconify-icon icon="lucide:chevron-down" style="font-size: 16px; opacity: 0.7;"></iconify-icon>`;
        }
        
        // Update chart title and value
        const graphValue = document.querySelector('.graph-value');
        if (graphValue && this.statistics && this.statistics.records.max_one_rm) {
            graphValue.textContent = Math.round(this.statistics.records.max_one_rm.value) + ' kg';
        }
    },
    
    renderChart() {
        if (!this.statistics || !this.statistics.chart_data || this.statistics.chart_data.length === 0) {
            return;
        }
        
        const chartData = this.statistics.chart_data;
        const svg = document.querySelector('.chart-svg');
        if (!svg) return;
        
        // Find min/max for scaling
        const maxOneRM = Math.max(...chartData.map(d => d.max_one_rm));
        const minOneRM = Math.min(...chartData.map(d => d.max_one_rm));
        const range = maxOneRM - minOneRM || 1;
        
        // Generate SVG path
        const width = 300;
        const height = 150;
        const padding = 20;
        
        const points = chartData.map((d, i) => {
            const x = (i / (chartData.length - 1 || 1)) * (width - padding * 2) + padding;
            const y = height - padding - ((d.max_one_rm - minOneRM) / range) * (height - padding * 2);
            return `${x},${y}`;
        });
        
        // Create smooth curve
        const pathD = this.createSmoothPath(points);
        
        // Update SVG
        const line = svg.querySelector('.chart-line');
        const area = svg.querySelector('.chart-area');
        
        if (line) line.setAttribute('d', pathD);
        if (area) {
            area.setAttribute('d', pathD + ` L${width},${height} L0,${height} Z`);
        }
        
        // Update labels
        const labels = document.querySelector('.chart-labels');
        if (labels) {
            const step = Math.ceil(chartData.length / 5);
            labels.innerHTML = chartData.filter((_, i) => i % step === 0).map(d => {
                const date = new Date(d.date);
                return `<span>${date.toLocaleDateString('en-US', { month: 'short' })}</span>`;
            }).join('');
        }
    },
    
    createSmoothPath(points) {
        if (points.length < 2) return '';
        
        // Simple line path
        return 'M' + points.join(' L');
    },
    
    renderRecords() {
        if (!this.statistics || !this.statistics.records) return;
        
        const records = this.statistics.records;
        const statCards = document.querySelectorAll('.stat-card');
        
        // Update record cards if they exist
        if (statCards.length >= 4) {
            // Personal Record
            if (records.max_one_rm && statCards[0]) {
                statCards[0].querySelector('.stat-value').textContent = Math.round(records.max_one_rm.value) + ' kg';
                const date = new Date(records.max_one_rm.date);
                statCards[0].querySelector('.stat-sub').textContent = date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
            }
            
            // Total Volume
            if (records.max_volume && statCards[1]) {
                statCards[1].querySelector('.stat-value').textContent = (records.max_volume.value / 1000).toFixed(1) + ' T';
            }
        }
    },
    
    showExerciseSelector() {
        // Show a message to select an exercise
        const content = document.querySelector('.content');
        if (content) {
            content.innerHTML = '<div style="text-align: center; padding: 40px; color: var(--muted-foreground);">Select an exercise to view statistics</div>' + content.innerHTML;
        }
    },
    
    attachEvents() {
        // Exercise selector
        const selector = document.querySelector('.exercise-selector');
        if (selector) {
            selector.addEventListener('click', () => {
                // Open exercise picker
                ExercisePicker.open((exercise) => {
                    this.currentExerciseId = exercise.id;
                    this.loadStatistics();
                });
            });
        }
    }
};

window.StatsView = StatsView;
