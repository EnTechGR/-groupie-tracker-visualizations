package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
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

func GetCoordinates(location string) (*GeoLocation, error) {
	// Try different variations of the location name
	variations := []string{
		location,
		strings.ReplaceAll(location, ", ", ","), // Try without space after comma
		strings.Split(location, ",")[0],         // Try just the city name
	}

	for _, searchTerm := range variations {
		log.Printf("Trying variation: %s", searchTerm)
		encodedLocation := url.QueryEscape(searchTerm)
		apiURL := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=10&language=en", encodedLocation)

		client := &http.Client{
			Timeout: 10 * time.Second,
		}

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

		//log.Printf("Raw response for %s: %s", searchTerm, string(body))

		var result OpenMeteoResponse
		if err := json.Unmarshal(body, &result); err != nil {
			continue
		}

		if len(result.Results) > 0 {
			location_data := result.Results[0]
			//log.Printf("Successfully found coordinates for %s: lat=%f, lng=%f",
			//	location, location_data.Latitude, location_data.Longitude)

			return &GeoLocation{
				Lat: location_data.Latitude,
				Lng: location_data.Longitude,
			}, nil
		}
	}

	// If we get here, none of the variations worked
	return nil, fmt.Errorf("no coordinates found for location: %s", location)
}
