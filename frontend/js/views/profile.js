// Profile view logic

const ProfileView = {
    profileData: null,
    
    init() {
        this.loadProfile();
    },
    
    async loadProfile() {
        try {
            this.profileData = await api.getProfile();
            this.render();
        } catch (err) {
            // Error handled
        }
    },
    
    render() {
        this.renderUserInfo();
        this.renderStats();
    },
    
    renderUserInfo() {
        const nameEl = document.querySelector('.user-name');
        const handleEl = document.querySelector('.user-handle');
        
        if (nameEl) {
            nameEl.textContent = `User ${this.profileData.telegram_id}`;
        }
        
        if (handleEl && this.profileData.created_at) {
            const date = new Date(this.profileData.created_at);
            handleEl.textContent = `Member since ${date.getFullYear()}`;
        }
    },
    
    renderStats() {
        const statValues = document.querySelectorAll('.stat-value');
        
        if (statValues.length >= 2) {
            // Workouts count
            statValues[0].textContent = this.profileData.total_workouts || 0;
            
            // Volume (in tons)
            const volumeTons = (this.profileData.total_weight_lifted || 0) / 1000;
            statValues[1].textContent = volumeTons.toFixed(1) + 't';
        }
    }
};

window.ProfileView = ProfileView;
