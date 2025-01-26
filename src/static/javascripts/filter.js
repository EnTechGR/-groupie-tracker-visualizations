document.addEventListener('DOMContentLoaded', () => {

    const filterToggleBtn = document.querySelector('.filter-toggle-btn');
    const sidebar = document.querySelector('.filters-sidebar');
    const contentWrapper = document.querySelector('.content-wrapper');
    
    // Create and append overlay
    const overlay = document.createElement('div');
    overlay.className = 'filters-overlay';
    document.body.appendChild(overlay);

    filterToggleBtn.addEventListener('click', () => {
        sidebar.classList.toggle('active');
        contentWrapper.classList.toggle('with-sidebar');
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