package handlers

import (
	"encoding/json"
	"groupie-tracker/data"
	"groupie-tracker/filter"
	"groupie-tracker/models"
	"net/http"
)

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
