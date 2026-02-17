// Main application entry point

const App = {
    init() {
        // Initialize Telegram WebApp
        this.initTelegram();
        
        // Initialize current view based on page
        this.initView();
    },
    
    initTelegram() {
        if (window.Telegram && window.Telegram.WebApp) {
            const tg = window.Telegram.WebApp;
            
            // Expand to full height
            tg.expand();
            
            // Set header color to match app
            tg.setHeaderColor('#0b0f19');
            tg.setBackgroundColor('#0b0f19');
            
            // Ready event
            tg.ready();
            
            // WebApp initialized
        } else {
            // Running outside Telegram WebApp
        }
    },
    
    initView() {
        // Determine current page and initialize appropriate view
        const path = window.location.pathname;
        const page = path.split('/').pop().replace('.html', '') || 'index';
        
        // Initializing view for page
        
        switch (page) {
            case 'workout':
                if (window.WorkoutView) WorkoutView.init();
                break;
            case 'entry':
                if (window.EntryView) EntryView.init();
                break;
            case 'timer':
                if (window.TimerView) TimerView.init();
                break;
            case 'profils':
                if (window.ProfileView) ProfileView.init();
                break;
            case 'states':
                if (window.StatsView) StatsView.init();
                break;
            case 'index':
                // Redirect to workout page
                window.location.href = 'workout.html';
                break;
        }
        
        // Render navbar on all pages
        const navContainer = document.querySelector('.export-wrapper');
        if (navContainer && window.Navbar) {
            Navbar.render(navContainer);
        }
    }
};

// Initialize app when DOM is ready
document.addEventListener('DOMContentLoaded', () => {
    App.init();
});

window.App = App;
