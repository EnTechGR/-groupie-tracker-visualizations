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
		Admin1    string  `json:"admin1"`
		Country   string  `json:"country"`
	} `json:"results"`
}

// GetCoordinatesAsync fetches coordinates for multiple locations concurrently.
// It prevents API overload by limiting the number of concurrent requests.
// GetCoordinatesAsync fetches coordinates for multiple locations concurrently with optional country codes.
func GetCoordinatesAsync(locations map[string]string) map[string]*GeoLocation {
	var wg sync.WaitGroup
	results := make(map[string]*GeoLocation)
	mu := sync.Mutex{}
	ch := make(chan struct {
		location string
		geo      *GeoLocation
	}, len(locations))

	workerLimit := 5
	sem := make(chan struct{}, workerLimit)

	for location, countryCode := range locations {
		wg.Add(1)
		go func(loc, code string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			geo, err := fetchCoordinates(loc, code)
			if err != nil {
				log.Printf("Failed to fetch coordinates for %s: %v", loc, err)
				return
			}

			ch <- struct {
				location string
				geo      *GeoLocation
			}{location: loc, geo: geo}
		}(location, countryCode)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for res := range ch {
		mu.Lock()
		results[res.location] = res.geo
		mu.Unlock()
	}

	return results
}

// fetchCoordinates queries the Open-Meteo API for the given location and returns its coordinates.
// It attempts multiple variations of the location name to improve accuracy.
// fetchCoordinates queries the Open-Meteo API for the given location and optional country code.
func fetchCoordinates(location, countryCode string) (*GeoLocation, error) {
	variations := []string{
		location,
		strings.ReplaceAll(location, ", ", ","),
		strings.Split(location, ",")[0],
		strings.ReplaceAll(location, " ", "-"),
		strings.ReplaceAll(strings.Split(location, ",")[0], " ", "-"),
	}

	for _, searchTerm := range variations {
		encodedLocation := url.QueryEscape(searchTerm)

		// ✅ Build base URL
		apiURL := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=100&language=en", encodedLocation)

		// ✅ Append correct countryCode param if provided
		if countryCode != "" {
			apiURL += fmt.Sprintf("&countryCode=%s", url.QueryEscape(countryCode))
		}

		// Debug print
		//fmt.Println("Fetching coordinates for:", searchTerm, "→", apiURL)

		client := &http.Client{Timeout: 5 * time.Second}
		req, err := http.NewRequest("GET", apiURL, nil)
		if err != nil {
			continue
		}

		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			continue
		}

		var result OpenMeteoResponse
		if err := json.Unmarshal(body, &result); err != nil {
			continue
		}

		if len(result.Results) > 0 {
			// Try to find a match where admin1 or name contains the search term
			searchLower := strings.ToLower(searchTerm)
			for _, r := range result.Results {
				if strings.Contains(strings.ToLower(r.Name), searchLower) ||
					strings.Contains(strings.ToLower(r.Admin1), searchLower) {
					return &GeoLocation{
						Lat: r.Latitude,
						Lng: r.Longitude,
					}, nil
				}
			}

			// Fallback: use first result
			return &GeoLocation{
				Lat: result.Results[0].Latitude,
				Lng: result.Results[0].Longitude,
			}, nil
		}

	}

	return nil, fmt.Errorf("no coordinates found for location: %s", location)
}

func InitCoordinates() map[string]*GeoLocation {
	locations := map[string]string{
		"Georgia, USA":         "US",
	}

	coords := GetCoordinatesAsync(locations)

	for loc, geo := range coords {
		log.Printf("%s => Lat: %.4f, Lng: %.4f", loc, geo.Lat, geo.Lng)
	}

	return coords
}
