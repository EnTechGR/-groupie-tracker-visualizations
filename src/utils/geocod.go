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

type GeoLocation struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type OpenMeteoResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"results"`
}

// Fetch coordinates asynchronously using Goroutines
func GetCoordinatesAsync(locations []string) map[string]*GeoLocation {
	var wg sync.WaitGroup
	results := make(map[string]*GeoLocation)
	mu := sync.Mutex{} // Prevent race conditions when writing to results map
	ch := make(chan struct {
		location string
		geo      *GeoLocation
	}, len(locations))

	// Worker pool (limits concurrent requests to avoid API overload)
	workerLimit := 5
	sem := make(chan struct{}, workerLimit)

	for _, location := range locations {
		wg.Add(1)
		go func(loc string) {
			defer wg.Done()
			sem <- struct{}{} // Acquire worker slot
			defer func() { <-sem }() // Release worker slot

			geo, err := fetchCoordinates(loc)
			if err != nil {
				log.Printf("Failed to fetch %s: %v", loc, err)
				return
			}
			ch <- struct {
				location string
				geo      *GeoLocation
			}{location: loc, geo: geo}
		}(location)
	}

	// Close the channel once all goroutines finish
	go func() {
		wg.Wait()
		close(ch)
	}()

	// Collect results
	for res := range ch {
		mu.Lock()
		results[res.location] = res.geo
		mu.Unlock()
	}

	return results
}

// Function to fetch a single location's coordinates
func fetchCoordinates(location string) (*GeoLocation, error) {
	variations := []string{
		location,
		strings.ReplaceAll(location, ", ", ","),
		strings.Split(location, ",")[0],
	}

	for _, searchTerm := range variations {
		encodedLocation := url.QueryEscape(searchTerm)
		apiURL := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=10&language=en", encodedLocation)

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
			return &GeoLocation{
				Lat: result.Results[0].Latitude,
				Lng: result.Results[0].Longitude,
			}, nil
		}
	}

	return nil, fmt.Errorf("no coordinates found for location: %s", location)
}
