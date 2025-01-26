document.addEventListener('DOMContentLoaded', () => {

    const filterToggleBtn = document.querySelector('.filter-toggle-btn');
    const filtersSidebar = document.querySelector('.filters-sidebar');
    
    // Create and append overlay
    const overlay = document.createElement('div');
    overlay.className = 'filters-overlay';
    document.body.appendChild(overlay);

    filterToggleBtn.addEventListener('click', () => {
        filtersSidebar.classList.toggle('active');
        overlay.classList.toggle('active');
    });

    // Close filters when clicking overlay
    overlay.addEventListener('click', () => {
        filtersSidebar.classList.remove('active');
        overlay.classList.remove('active');
    });

    const artistGrid = document.querySelector('.artist-grid');
    const filterForm = document.querySelector('.filter-content');
    const noResults = document.querySelector('.no-results');
    let debounceTimer;
    let hasUserInteracted = false;

    const updateResults = () => {
        const formData = new FormData(filterForm);
        const queryString = new URLSearchParams(formData).toString();
    
        // Show loading state
        artistGrid.style.opacity = '0.5';
    
        fetch(`/filter?${queryString}`)
            .then(response => response.json())
            .then(artists => {
                // Clear existing content first
                artistGrid.innerHTML = '';
                
                if (artists.length === 0) {
                    // No artists found
                    artistGrid.style.display = 'none';
                    noResults.style.display = 'block';
                } else {
                    // Artists found
                    const html = artists.map(artist => `
                        <a href="/artist/${artist.id}" class="artist-card">
                            <img src="${artist.image}" alt="${artist.name}" loading="lazy">
                            <div class="card-content">
                                <h2>${artist.name}</h2>
                                <p class="creation-date">Since ${artist.creationDate}</p>
                                <p class="first-album">First Album: ${artist.firstAlbum}</p>
                            </div>
                        </a>
                    `).join('');
                    
                    artistGrid.style.display = 'grid';
                    noResults.style.display = 'none';
                    artistGrid.innerHTML = html;
                }
                
                artistGrid.style.opacity = '1';
            })
            .catch(error => {
                console.error('Error:', error);
                artistGrid.style.opacity = '1';
                artistGrid.innerHTML = '';
                artistGrid.style.display = 'none';
                noResults.style.display = 'block';
            });
    };

    // Handle range inputs with dual slider functionality
    const rangeSections = document.querySelectorAll('.range-filter');
    rangeSections.forEach(section => {
        const minInput = section.querySelector('.range-min');
        const maxInput = section.querySelector('.range-max');
        const [minSpan, maxSpan] = section.querySelectorAll('.range-values span');
        const track = section.querySelector('.slider-track');

        const updateTrack = () => {
            const min = parseInt(minInput.value);
            const max = parseInt(maxInput.value);
            const percent1 = ((min - minInput.min) / (minInput.max - minInput.min)) * 100;
            const percent2 = ((max - minInput.min) / (minInput.max - minInput.min)) * 100;
            
            track.style.background = `linear-gradient(to right, 
                var(--primary-color) ${percent1}%, 
                var(--accent-color) ${percent1}%, 
                var(--accent-color) ${percent2}%, 
                var(--primary-color) ${percent2}%)`;
        };

        const updateRangeValues = () => {
            let minVal = parseInt(minInput.value);
            let maxVal = parseInt(maxInput.value);

            if (minVal > maxVal) {
                if (minInput === document.activeElement) {
                    maxVal = minVal;
                    maxInput.value = maxVal;
                } else {
                    minVal = maxVal;
                    minInput.value = minVal;
                }
            }

            minSpan.textContent = minVal;
            maxSpan.textContent = maxVal;
            updateTrack();
        };

        minInput.addEventListener('input', () => {
            hasUserInteracted = true;
            updateRangeValues();
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(updateResults, 300);
        });

        maxInput.addEventListener('input', () => {
            hasUserInteracted = true;
            updateRangeValues();
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(updateResults, 300);
        });

        // Initialize track and values
        updateRangeValues();
    });

    // Handle location checkboxes
    const locationCheckboxes = document.querySelectorAll('input[type="checkbox"]');
    locationCheckboxes.forEach(checkbox => {
        checkbox.addEventListener('change', () => {
            hasUserInteracted = true;
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(updateResults, 300);
        });
    });

    // Handle country dropdowns
    const countryHeaders = document.querySelectorAll('.country-header');
    countryHeaders.forEach(header => {
        header.addEventListener('click', () => {
            header.classList.toggle('active');
            const citiesContainer = header.nextElementSibling;
            citiesContainer.classList.toggle('active');
            
            countryHeaders.forEach(otherHeader => {
                if (otherHeader !== header && otherHeader.classList.contains('active')) {
                    otherHeader.classList.remove('active');
                    otherHeader.nextElementSibling.classList.remove('active');
                }
            });
        });
    });

    // Handle form reset
    filterForm.addEventListener('reset', (e) => {
        hasUserInteracted = true;
        setTimeout(() => {
            rangeSections.forEach(section => {
                const minInput = section.querySelector('.range-min');
                const maxInput = section.querySelector('.range-max');
                const [minSpan, maxSpan] = section.querySelectorAll('.range-values span');
                const track = section.querySelector('.slider-track');
                
                minSpan.textContent = minInput.value;
                maxSpan.textContent = maxInput.value;
                updateTrack();
            });
            updateResults();
        }, 0);
    });

    // Handle form submit
    filterForm.addEventListener('submit', (e) => {
        e.preventDefault();
        hasUserInteracted = true;
        updateResults();
    });
});

class SearchHandler {
    constructor() {
        this.searchInput = document.getElementById('searchInput');
        this.suggestionsContainer = document.getElementById('suggestions');
        this.setupEventListeners();
    }

    setupEventListeners() {
        // Input event with debounce
        this.searchInput.addEventListener('input', this.debounce((e) => {
            this.fetchSuggestions(e.target.value);
        }, 300));

        // Enter key handling
        this.searchInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.performSearch(e.target.value);
            }
        });

        // Click outside to close suggestions
        document.addEventListener('click', (e) => {
            if (!this.searchInput.contains(e.target) && !this.suggestionsContainer.contains(e.target)) {
                this.suggestionsContainer.style.display = 'none';
            }
        });

        // Suggestion click handling
        this.suggestionsContainer.addEventListener('click', (e) => {
            e.preventDefault();
            const suggestionItem = e.target.closest('.suggestion-item');
            if (suggestionItem) {
                window.location.href = suggestionItem.href;
            }
        });
    }

    debounce(func, wait) {
        let timeout;
        return function(...args) {
            clearTimeout(timeout);
            timeout = setTimeout(() => func.apply(this, args), wait);
        };
    }

    async fetchSuggestions(query) {
        if (!query.trim()) {
            this.suggestionsContainer.style.display = 'none';
            return;
        }

        try {
            const response = await fetch(`/suggest?q=${encodeURIComponent(query)}`);
            if (!response.ok) throw new Error('Network response was not ok');
            const suggestions = await response.json();
            this.displaySuggestions(suggestions);
        } catch (error) {
            console.error('Error fetching suggestions:', error);
        }
    }

    displaySuggestions(suggestions) {
        if (!suggestions.length) {
            this.suggestionsContainer.style.display = 'none';
            return;
        }

        this.suggestionsContainer.innerHTML = suggestions.map(suggestion => `
            <a href="${suggestion.url}" class="suggestion-item">
                <span class="suggestion-text">${suggestion.text}</span>
                <span class="suggestion-type">${suggestion.type}</span>
            </a>
        `).join('');

        this.suggestionsContainer.style.display = 'block';
    }

    performSearch(query) {
        window.location.href = `/search?q=${encodeURIComponent(query)}`;
    }
}

// Initialize search handler when the DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    new SearchHandler();
});