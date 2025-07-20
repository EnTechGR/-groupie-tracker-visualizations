package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// GeoLocation represents the latitude and longitude of a location.
type GeoLocation struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// OpenMeteoResponse defines the expected response structure from the Open-Meteo API.
type OpenMeteoResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"results"`
}

// GetCoordinatesAsync fetches coordinates for multiple locations concurrently.
// It prevents API overload by limiting the number of concurrent requests.
func GetCoordinatesAsync(locations []string) map[string]*GeoLocation {
	var wg sync.WaitGroup
	results := make(map[string]*GeoLocation) // Stores fetched coordinates
	mu := sync.Mutex{}                       // Ensures safe concurrent writes to results map
	ch := make(chan struct {
		location string
		geo      *GeoLocation
	}, len(locations)) // Buffered channel to collect results

	// Worker pool limit to control concurrent API calls
	workerLimit := 5
	sem := make(chan struct{}, workerLimit)

	// Launch a Goroutine for each location
	for _, location := range locations {
		wg.Add(1)
		go func(loc string) {
			defer wg.Done()
			sem <- struct{}{}          // Acquire worker slot
			defer func() { <-sem }()   // Release worker slot after completion

			geo, err := fetchCoordinates(loc) // Fetch coordinates
			if err != nil {
				log.Printf("Failed to fetch coordinates for %s: %v", loc, err)
				return
			}

			// Send the result to the channel
			ch <- struct {
				location string
				geo      *GeoLocation
			}{location: loc, geo: geo}
		}(location)
	}

	// Close the channel once all Goroutines finish execution
	go func() {
		wg.Wait()
		close(ch)
	}()

	// Collect results from the channel
	for res := range ch {
		mu.Lock()
		results[res.location] = res.geo
		mu.Unlock()
	}

	return results
}

// fetchCoordinates queries the Open-Meteo API for the given location and returns its coordinates.
// It attempts multiple variations of the location name to improve accuracy.
func fetchCoordinates(location string) (*GeoLocation, error) {
	// Generate variations of the location name to improve match accuracy
	variations := []string{
		location,                              // Original name
		strings.ReplaceAll(location, ", ", ","), // Remove spaces after commas
		strings.Split(location, ",")[0],       // Use only the city name if available
		strings.ReplaceAll(location, " ", "-"), // Replace spaces with dashes
		strings.ReplaceAll(strings.Split(location, ",")[0], " ", "-"), // City name with dashes
	}

	// Try fetching coordinates using each variation
	for _, searchTerm := range variations {
		encodedLocation := url.QueryEscape(searchTerm) // Encode location for URL
		apiURL := fmt.Sprintf(
			"https://geocoding-api.open-meteo.com/v1/search?name=%s&count=100&language=en",
			encodedLocation,
		)

		// Create an HTTP client with timeout
		client := &http.Client{Timeout: 5 * time.Second}

		// Prepare the GET request
		req, err := http.NewRequest("GET", apiURL, nil)
		if err != nil {
			continue // Skip to next variation if request creation fails
		}

		// Send request and handle response
		resp, err := client.Do(req)
		if err != nil {
			continue // Skip to next variation if request fails
		}
		defer resp.Body.Close() // Ensure response body is closed after function exits

		// Read response body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			continue // Skip to next variation if reading response fails
		}

		// Parse JSON response
		var result OpenMeteoResponse
		if err := json.Unmarshal(body, &result); err != nil {
			continue // Skip if JSON parsing fails
		}

		// If valid coordinates found, return them
		if len(result.Results) > 0 {
			return &GeoLocation{
				Lat: result.Results[0].Latitude,
				Lng: result.Results[0].Longitude,
			}, nil
		}
	}

	// Return an error if no valid coordinates were found
	return nil, fmt.Errorf("no coordinates found for location: %s", location)
}
