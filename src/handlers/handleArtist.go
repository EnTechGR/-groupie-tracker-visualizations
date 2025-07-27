package handlers

import (
	"encoding/json"          // Import the package for fetching artist data
	"groupie-tracker/models" // Import the models package which contains the Artist struct
	"groupie-tracker/utils"  // Import utils for async coordinate fetching

	//"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Struct to store location details with coordinates
type LocationWithCoords struct {
	Name  string   `json:"name"`
	Lat   float64  `json:"lat"`
	Lng   float64  `json:"lng"`
	Dates []string `json:"dates"`
}

// HandleArtist processes artist details requests
func HandleArtist(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/artist/")
	if id == "" {
		RenderErrorTemplate(w, http.StatusBadRequest, "Invalid artist ID")
		return
	}

	idInt, err := strconv.Atoi(id)
	if err != nil || idInt <= 0 {
		RenderErrorTemplate(w, http.StatusBadRequest, "Invalid artist ID")
		return
	}

	if idInt > len(Artists) {
		RenderErrorTemplate(w, http.StatusBadRequest, "Artist ID does not exist")
		return
	}

	// Find the selected artist
	var artistSelected *models.Artist
	for _, artist := range Artists {
		if artist.ID == idInt {
			artistSelected = &artist
			break
		}
	}

	if artistSelected == nil {
		log.Printf("Artist not found")
		RenderErrorTemplate(w, http.StatusNotFound, "Artist not found")
		return
	}

	// Extract unique locations from artist's concert data
	locationCountryMap := make(map[string]string)
	for location := range artistSelected.RelationsData.DatesLocations {
		locationCountryMap[location] = deriveCountryCode(location)
	}

	// Fetch coordinates asynchronously
	coordinatesMap := utils.GetCoordinatesAsync(locationCountryMap)

	// Map fetched coordinates to artist locations
	var locations []LocationWithCoords
	for location, dates := range artistSelected.RelationsData.DatesLocations {
		coords, found := coordinatesMap[location]
		if !found || coords == nil {
			log.Printf("Skipping location without coordinates: %s", location)
			continue
		}
		locations = append(locations, LocationWithCoords{
			Name:  location,
			Lat:   coords.Lat,
			Lng:   coords.Lng,
			Dates: dates,
		})
	}

	// Convert locations to JSON
	locationsJSON, err := json.Marshal(locations)
	if err != nil {
		log.Printf("Error marshaling locations: %v", err)
		RenderErrorTemplate(w, http.StatusInternalServerError, "Error processing location data")
		return
	}

	// Prepare template data
	data := struct {
		Artist    *models.Artist
		Locations string
	}{
		Artist:    artistSelected,
		Locations: string(locationsJSON),
	}

	// Render the template
	err = Templates.ExecuteTemplate(w, "artist.html", data)
	if err != nil {
		log.Printf("Error rendering template: %v", err)
		RenderErrorTemplate(w, http.StatusInternalServerError, "could not execute template")
	}
}

// deriveCountryCode tries to extract the country code from a location string.
func deriveCountryCode(location string) string {
    countryCodeMap := map[string]string{
        "USA":         "US",
        "United States": "US",
        "New Zealand": "NZ",
        "Japan":       "JP",
        // Add more mappings as needed
    }

    parts := strings.Split(location, ",")
    if len(parts) > 1 {
        country := strings.TrimSpace(parts[len(parts)-1])
        if code, ok := countryCodeMap[country]; ok {
            return code
        }
    }

    return "" // fallback if no match
}