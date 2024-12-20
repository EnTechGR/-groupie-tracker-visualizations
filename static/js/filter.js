// Handle dynamic updates for range sliders and location filtering
document.addEventListener('DOMContentLoaded', () => {
    // Get all range filter sections
    const rangeSections = document.querySelectorAll('.range-filter');

    rangeSections.forEach(section => {
        // Get range inputs and their corresponding display spans
        const [minInput, maxInput] = section.querySelectorAll('input[type="range"]');
        const [minSpan, maxSpan] = section.querySelectorAll('.range-values span');

        // Update displayed values
        const updateRangeValues = () => {
            const minVal = parseInt(minInput.value, 10);
            const maxVal = parseInt(maxInput.value, 10);

            // Ensure min doesn't exceed max
            if (minVal > maxVal) {
                minInput.value = maxVal;
            }

            // Ensure max isn't less than min
            if (maxVal < minVal) {
                maxInput.value = minVal;
            }

            // Update displayed values
            minSpan.textContent = minInput.value;
            maxSpan.textContent = maxInput.value;
        };

        // Attach event listeners for real-time updates
        minInput.addEventListener('input', updateRangeValues);
        maxInput.addEventListener('input', updateRangeValues);

        // Initialize on page load
        updateRangeValues();
    });

    // Handle country dropdowns
    const countryHeaders = document.querySelectorAll('.country-header');
    
    countryHeaders.forEach(header => {
        header.addEventListener('click', () => {
            // Toggle active class on header
            header.classList.toggle('active');
            
            // Toggle cities container
            const citiesContainer = header.nextElementSibling;
            citiesContainer.classList.toggle('active');
            
            // Close other country sections
            countryHeaders.forEach(otherHeader => {
                if (otherHeader !== header && otherHeader.classList.contains('active')) {
                    otherHeader.classList.remove('active');
                    otherHeader.nextElementSibling.classList.remove('active');
                }
            });
        });
    });

    // Handle dropdown toggle behavior
    const filterToggle = document.getElementById('filter-toggle');
    const filterContent = document.querySelector('.filter-content');

    filterToggle.addEventListener('change', () => {
        if (filterToggle.checked) {
            filterContent.style.display = 'block';
        } else {
            filterContent.style.display = 'none';
        }
    });

    // Initialize dropdown state on page load
    filterContent.style.display = filterToggle.checked ? 'block' : 'none';
});