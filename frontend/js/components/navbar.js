// Navigation component

const Navbar = {
    template: `
        <nav class="bottom-nav">
            <div class="nav-item" data-page="stats" data-media-type="banani-button">
                <div style="width: 24px; height: 24px; display: flex; align-items: center; justify-content: center;">
                    <iconify-icon icon="lucide:bar-chart-2" class="nav-icon"></iconify-icon>
                </div>
            </div>
            <div class="nav-item" data-page="workout" data-media-type="banani-button">
                <div style="width: 24px; height: 24px; display: flex; align-items: center; justify-content: center;">
                    <iconify-icon icon="lucide:plus-circle" class="nav-icon" style="font-size: 28px;"></iconify-icon>
                </div>
            </div>
            <div class="nav-item" data-page="profile" data-media-type="banani-button">
                <div style="width: 24px; height: 24px; display: flex; align-items: center; justify-content: center;">
                    <iconify-icon icon="lucide:user" class="nav-icon"></iconify-icon>
                </div>
            </div>
        </nav>
    `,

    pages: {
        stats: 'states.html',
        workout: 'workout.html',
        profile: 'profils.html'
    },

    render(container) {
        container.insertAdjacentHTML('beforeend', this.template);
        this.attachEvents();
        this.setActivePage();
    },

    attachEvents() {
        document.querySelectorAll('.nav-item[data-page]').forEach(item => {
            item.addEventListener('click', (e) => {
                const page = e.currentTarget.dataset.page;
                this.navigate(page);
            });
        });
    },

    navigate(page) {
        const url = this.pages[page];
        if (url) {
            window.location.href = url;
        }
    },

    setActivePage() {
        const currentPage = window.location.pathname.split('/').pop().replace('.html', '');
        const pageMap = {
            'states': 'stats',
            'workout': 'workout',
            'profils': 'profile'
        };
        
        const activePage = pageMap[currentPage];
        if (activePage) {
            document.querySelectorAll('.nav-item[data-page]').forEach(item => {
                item.classList.toggle('active', item.dataset.page === activePage);
            });
        }
    }
};

window.Navbar = Navbar;
