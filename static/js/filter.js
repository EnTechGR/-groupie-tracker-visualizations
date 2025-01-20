document.addEventListener('DOMContentLoaded', () => {
    const artistGrid = document.querySelector('.artist-grid');
    const filterForm = document.querySelector('.filter-content');
    const noResults = document.querySelector('.no-results');
    let debounceTimer;
    let hasUserInteracted = false;  // Add this flag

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
                // Clear grid and show error in case of failure
                artistGrid.innerHTML = '';
                artistGrid.style.display = 'none';
                noResults.style.display = 'block';
            });
    };
    
    // Handle range inputs
    const rangeSections = document.querySelectorAll('.range-filter');
    rangeSections.forEach(section => {
        const [minInput, maxInput] = section.querySelectorAll('input[type="range"]');
        const [minSpan, maxSpan] = section.querySelectorAll('.range-values span');

        const updateRangeValues = () => {
            const minVal = parseInt(minInput.value, 10);
            const maxVal = parseInt(maxInput.value, 10);

            if (minVal > maxVal) {
                minInput.value = maxVal;
            }
            if (maxVal < minVal) {
                maxInput.value = minVal;
            }

            minSpan.textContent = minInput.value;
            maxSpan.textContent = maxInput.value;
        };

        minInput.addEventListener('input', () => {
            hasUserInteracted = true;  // Set flag when user interacts
            updateRangeValues();
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(updateResults, 300);
        });

        maxInput.addEventListener('input', () => {
            hasUserInteracted = true;  // Set flag when user interacts
            updateRangeValues();
            clearTimeout(debounceTimer);
            debounceTimer = setTimeout(updateResults, 300);
        });

        // Just update the display values initially, don't trigger filter
        updateRangeValues();
    });

    // Handle location checkboxes
    const locationCheckboxes = document.querySelectorAll('input[type="checkbox"]');
    locationCheckboxes.forEach(checkbox => {
        checkbox.addEventListener('change', () => {
            hasUserInteracted = true;  // Set flag when user interacts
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

    // Handle filter toggle
    const filterToggle = document.getElementById('filter-toggle');
    const filterContent = document.querySelector('.filter-content');

    filterToggle.addEventListener('change', () => {
        filterContent.style.display = filterToggle.checked ? 'block' : 'none';
    });

    // Handle form reset
    filterForm.addEventListener('reset', (e) => {
        hasUserInteracted = true;  // Set flag when user resets
        setTimeout(() => {
            rangeSections.forEach(section => {
                const [minInput, maxInput] = section.querySelectorAll('input[type="range"]');
                const [minSpan, maxSpan] = section.querySelectorAll('.range-values span');
                minSpan.textContent = minInput.value;
                maxSpan.textContent = maxInput.value;
            });
            updateResults();
        }, 0);
    });

    // Handle form submit
    filterForm.addEventListener('submit', (e) => {
        e.preventDefault();
        hasUserInteracted = true;  // Set flag when user submits
        updateResults();
    });

    // Initialize filter display
    filterContent.style.display = filterToggle.checked ? 'block' : 'none';
});