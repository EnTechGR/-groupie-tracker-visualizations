package handlers

import (
	"encoding/json"
	"groupie-tracker/data"   // Import the package for fetching artist data
	"groupie-tracker/models" // Import the models package which contains the Artist struct
	"groupie-tracker/utils"
	"html/template" // Package for string manipulation
	"log"           // Package for logging errors or messages
	"net/http"      // Package for handling HTTP requests and responses
	"strconv"       // Package for converting strings to integers
	"strings"
)

type LocationWithCoords struct {
	Name  string   `json:"name"`
	Lat   float64  `json:"lat"`
	Lng   float64  `json:"lng"`
	Dates []string `json:"dates"`
}

// HandleArtist is an HTTP handler function that processes requests for artist details
func HandleArtist(w http.ResponseWriter, r *http.Request) {
	// Extract the artist ID from the URL path by trimming the "/artist/" prefix
	id := strings.TrimPrefix(r.URL.Path, "/artist/")

	// If the ID is empty, return a 400 Bad Request response with an error message
	if id == "" {
		RenderErrorTemplate(w, http.StatusBadRequest, "Invalid artist ID")
		return
	}

	// Convert the extracted ID from string to integer
	idInt, err := strconv.Atoi(id)
	// If conversion fails or the ID is non-positive, return a 400 Bad Request response
	if err != nil || idInt <= 0 {
		RenderErrorTemplate(w, http.StatusBadRequest, "Invalid artist ID")
		return
	}

	// Declare a variable to hold the selected artist
	var artistSelected *models.Artist

	// Fetch the list of all artists
	artists, err := data.FetchArtists()
	// If there's an error fetching data, return a 500 Internal Server Error response
	if err != nil {
		RenderErrorTemplate(w, http.StatusInternalServerError, "unable to fetch artists")
		return
	}

	// If the provided artist ID exceeds the number of available artists, return a 400 Bad Request response
	if idInt > len(artists) {
		RenderErrorTemplate(w, http.StatusBadRequest, "Artist ID does not exist")
		return
	}

	// Iterate through the list of artists to find the one matching the given ID
	for _, artist := range artists {
		if artist.ID == idInt {
			artistSelected = &artist // Assign the matched artist to the artistSelected variable
			break
		}
	}

	// Inside HandleArtist function, after finding artistSelected
	if artistSelected == nil {
		log.Printf("Artist is nil")
		RenderErrorTemplate(w, http.StatusNotFound, "Artist not found")
		return
	}

	// Debug log for RelationsData
	//log.Printf("Artist Relations Data: %+v", artistSelected.RelationsData)
	//log.Printf("Dates Locations: %+v", artistSelected.RelationsData.DatesLocations)

	// Get coordinates for each location
	var locations []LocationWithCoords
	for location, dates := range artistSelected.RelationsData.DatesLocations {
		//log.Printf("Processing location: %s with dates: %v", location, dates)
		coords, err := utils.GetCoordinates(location)
		if err != nil {
			log.Printf("Error getting coordinates for %s: %v", location, err)
			continue
		}

		locationWithCoords := LocationWithCoords{
			Name:  location,
			Lat:   coords.Lat,
			Lng:   coords.Lng,
			Dates: dates,
		}
		locations = append(locations, locationWithCoords)
		//log.Printf("Added location with coordinates: %+v", locationWithCoords)
	}

	var locationsJSON []byte
	if len(locations) == 0 {
		locationsJSON = []byte("[]") // Empty array instead of null
	} else {
		var err error
		locationsJSON, err = json.Marshal(locations)
		if err != nil {
			log.Printf("Error marshaling locations: %v", err)
			RenderErrorTemplate(w, http.StatusInternalServerError, "Error processing location data")
			return
		}
	}

	//log.Printf("Final JSON string: %s", string(locationsJSON))

	data := struct {
		Artist    *models.Artist
		Locations template.JS
	}{
		Artist:    artistSelected,
		Locations: template.JS(string(locationsJSON)),
	}
	// Render the artist details using the "artist.html" template
	err = Templates.ExecuteTemplate(w, "artist.html", data)
	// If there's an error rendering the template, log the error and return a 500 Internal Server Error response
	if err != nil {
		log.Printf("Error rendering template: %v", err) // Log the specific error for debugging
		RenderErrorTemplate(w, http.StatusInternalServerError, "could not execute template")
		return
	}
}
