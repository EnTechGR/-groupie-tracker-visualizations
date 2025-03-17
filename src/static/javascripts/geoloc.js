async function initMap() {
    const map = L.map('map').setView([20, 0], 2);
    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
        attribution: '© OpenStreetMap contributors'
    }).addTo(map);

    const locations = window.locationsData; // Fetching from a global variable injected in HTML

    if (!Array.isArray(locations) || locations.length === 0) {
        console.error("No valid locations found!");
        return;
    }

    // 🔹 Step 1: Sort locations by earliest date
    function parseCustomDate(dateStr) {
        let parts = dateStr.split("-"); // Split "26-01-2020" into ["26", "01", "2020"]
        if (parts.length === 3) {
            return new Date(parts[2], parts[1] - 1, parts[0]); // Convert to YYYY, MM (0-based), DD
        }
        return null;
    }
    
    locations.sort((a, b) => {
        let dateA = parseCustomDate(a.dates[0]);
        let dateB = parseCustomDate(b.dates[0]);
    
        if (!dateA || !dateB || isNaN(dateA) || isNaN(dateB)) {
            console.warn("Invalid date detected:", a.dates[0], b.dates[0]);
            return 0;
        }
    
        return dateA - dateB;
    });

    // 🔹 Step 2: Create markers and store them
    let markers = [];
    let coordinates = [];

    locations.forEach(location => {
        if (location.lat && location.lng) {
            let marker = L.marker([location.lat, location.lng])
                .bindPopup(`<h3 style="color:black">${location.name}</h3><p>Dates: <br> ${location.dates.join(', <br>')}</p>`);
            
            markers.push(marker);
            coordinates.push([location.lng, location.lat]); // Turf uses [lng, lat]
        }
    });

    // 🔹 Step 3: Initialize empty path (NO full path at start)
    let geojsonLayer = L.geoJSON(null, { 
        style: { color: 'blue', weight: 3 }
    }).addTo(map);

    // 🔹 Step 4: Add slider
    let slider = document.getElementById("time-slider");
    let output = document.getElementById("time-label");

    noUiSlider.create(slider, {
        start: 0,
        step: 1,
        range: {
            min: 0,
            max: markers.length - 1
        }
    });

    slider.noUiSlider.on("update", (values) => {
        let index = Math.round(values[0]);
        output.textContent = `Concert: ${locations[index].name} on ${locations[index].dates[0]}`;
        
        // Show only markers up to the selected index
        markers.forEach((marker, i) => {
            if (i <= index) {
                marker.addTo(map);
            } else {
                marker.remove();
            }
        });
    
        // 🔹 Prevent error: Only draw path if there are at least 2 points
        let partialCoordinates = coordinates.slice(0, index + 1);
        if (partialCoordinates.length > 1) {
            let line = turf.lineString(partialCoordinates);
            geojsonLayer.clearLayers(); // Remove old path
            geojsonLayer.addData(line); // Add updated path
        } else {
            geojsonLayer.clearLayers(); // Ensure path is cleared if only 1 point exists
        }
    
        map.setView([locations[index].lat, locations[index].lng], 6);
    });
    

    // Initialize with first concert
    markers[0].addTo(map);
    map.setView([locations[0].lat, locations[0].lng], 6);
}

window.onload = initMap;
