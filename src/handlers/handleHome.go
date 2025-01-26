package handlers

import (
	"encoding/json"
	"groupie-tracker/data" // Import the package to fetch data about artists
	"groupie-tracker/filter"
	"groupie-tracker/models" // Import the package defining models like Artist
	"net/http"               // Package for handling HTTP requests and responses
	"text/template"          // Package for rendering templates
)

// Global variable for pre-parsed HTML templates
// The "template.Must" ensures that parsing the templates is completed at startup,
// and it will panic if there are errors in template files.
var Templates = template.Must(template.ParseGlob("templates/*.html"))

// HomeHandler handles requests to the home page ("/")
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Check if the requested URL path is "/" (the home page)
	if r.URL.Path != "/" {
		// If not, return a 404 Not Found response with an error message
		RenderErrorTemplate(w, http.StatusNotFound, "Page Not Found")
		return
	}

	// Fetch the list of artists from the data package
	artists, err := data.FetchArtists()
	// If there is an error fetching the data, return a 500 Internal Server Error response
	if err != nil {
		RenderErrorTemplate(w, http.StatusInternalServerError, "unable to fetch artists")
		return
	}

	availableLocations := filter.GetUniqueLocations(artists)
	// Prepare the data to pass to the HTML template
	// The data contains a slice of Artist objects
	data := struct {
		Artists            []models.Artist
		AvailableLocations []filter.LocationsByCountry
	}{
		Artists:            artists, // Use all artists, not filtered
		AvailableLocations: availableLocations,
	}

	// Render the "index.html" template with the prepared data
	err = Templates.ExecuteTemplate(w, "index.html", data)
	// If there's an error rendering the template, return a 500 Internal Server Error response
	if err != nil {
		RenderErrorTemplate(w, http.StatusInternalServerError, "could not execute template")
		return
	}
}

func FilterArtistsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}
	artists, err := data.FetchArtists()
	if err != nil {
		http.Error(w, "Unable to fetch artists", http.StatusInternalServerError)
		return
	}
	filters := filter.Filters{
		CreationDateMin: filter.GetIntParam(r, "CreationDateMin", 1960),
		CreationDateMax: filter.GetIntParam(r, "CreationDateMax", 2024),
		FirstAlbumMin:   filter.GetIntParam(r, "albumMin", 1960),
		FirstAlbumMax:   filter.GetIntParam(r, "albumMax", 2024),
		MemberMin:       filter.GetIntParam(r, "memberMin", 1),
		MemberMax:       filter.GetIntParam(r, "memberMax", 8),
		Locations:       r.Form["locations"],
	}
	filteredArtists := FilterArtists(artists, filters)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(filteredArtists)
}
func FilterArtists(artists []models.Artist, filters filter.Filters) []models.Artist {
	var filtered []models.Artist
	for _, artist := range artists {
		if !filter.InRange(artist.CreationDate, filters.CreationDateMin, filters.CreationDateMax) {
			continue
		}
		// Check first album date range
		if !filter.InAlbumRange(artist.FirstAlbum, filters.FirstAlbumMin, filters.FirstAlbumMax) {
			continue
		}
		if !filter.InRange(len(artist.Members), filters.MemberMin, filters.MemberMax) {
			continue
		}
		if !filter.CheckLocations(artist.LocationsData.Locations, filters.Locations) {
			continue
		}
		filtered = append(filtered, artist)
	}
	return filtered
}
