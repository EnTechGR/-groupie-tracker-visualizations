package filter

import (
	"groupie-tracker/models"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

type Filters struct {
	CreationDateMin int
	CreationDateMax int
	FirstAlbumMin   int
	FirstAlbumMax   int
	MemberMin       int
	MemberMax       int
	Locations       []string
}

// Location represents a structured location with city and country
type LocationsByCountry struct {
	Country string
	Cities  []string
}

func InRange(value, min, max int) bool {
	return value >= min && value <= max
}

func ContainsInt(arr []int, val int) bool {
	for _, a := range arr {
		if a == val {
			return true
		}
	}
	return false
}

func ContainsLocation(filters []string, location string) bool {
	location = strings.ToLower(location)

	for _, filter := range filters {
		if strings.Contains(location, strings.ToLower(filter)) {
			return true
		}
	}
	return false
}

func GetIntParam(r *http.Request, param string, defaultVal int) int {
	val := r.FormValue(param)
	if val == "" {
		return defaultVal
	}

	intVal, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}

	return intVal
}

func GetIntArrayParam(r *http.Request, param string) []int {
	values := r.Form[param]

	var result []int
	for _, v := range values {
		if intVal, err := strconv.Atoi(v); err == nil {
			result = append(result, intVal)
		}
	}
	return result
}

// Helper function to check if album date is in range
func InAlbumRange(albumDate string, min, max int) bool {
	// Extract year from album date (format: "DD-MM-YYYY")
	parts := strings.Split(albumDate, "-")
	if len(parts) != 3 {
		return false
	}

	year, err := strconv.Atoi(parts[2]) // Get the year (last part)
	if err != nil {
		return false
	}

	return year >= min && year <= max
}

// CheckLocations verifies if an artist has all the selected locations
func CheckLocations(artistLocations []string, filterLocations []string) bool {
	// If no locations selected, return true (no filtering)
	if len(filterLocations) == 0 {
		return true
	}

	// Check if all selected locations are present for this artist
	for _, filterLoc := range filterLocations {
		locationFound := false
		for _, artistLoc := range artistLocations {
			// Extract the city name from the artist location
			parts := strings.Split(artistLoc, ",")
			city := strings.TrimSpace(parts[0])
			if city == filterLoc {
				locationFound = true
				break
			}
		}
		if !locationFound {
			return false
		}
	}
	return true
}

func GetUniqueLocations(artists []models.Artist) []LocationsByCountry {
	// Map to store cities by country
	locationMap := make(map[string]map[string]bool)

	for _, artist := range artists {
		for _, location := range artist.LocationsData.Locations {
			parts := strings.Split(location, ",")
			if len(parts) == 2 {
				city := strings.TrimSpace(parts[0])
				country := strings.TrimSpace(parts[1])

				// Initialize country map if it doesn't exist
				if _, exists := locationMap[country]; !exists {
					locationMap[country] = make(map[string]bool)
				}
				locationMap[country][city] = true
			}
		}
	}

	// Convert map to sorted slice
	var locations []LocationsByCountry
	for country, cities := range locationMap {
		cityList := make([]string, 0, len(cities))
		for city := range cities {
			cityList = append(cityList, city)
		}
		sort.Strings(cityList)
		locations = append(locations, LocationsByCountry{
			Country: country,
			Cities:  cityList,
		})
	}

	// Sort by country name
	sort.Slice(locations, func(i, j int) bool {
		return locations[i].Country < locations[j].Country
	})

	return locations
}
