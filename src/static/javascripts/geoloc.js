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
    locations.sort((a, b) => new Date(a.dates[0]) - new Date(b.dates[0]));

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

    // 🔹 Step 3: Create a path using Turf.js
    if (coordinates.length > 1) {
        let line = turf.lineString(coordinates);
        let geojsonLayer = L.geoJSON(line, {
            style: { color: 'blue', weight: 3 }
        }).addTo(map);
    }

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

        map.setView([locations[index].lat, locations[index].lng], 6);
    });

    // Initialize with first concert
    markers[0].addTo(map);
    map.setView([locations[0].lat, locations[0].lng], 6);
}

window.onload = initMap;
