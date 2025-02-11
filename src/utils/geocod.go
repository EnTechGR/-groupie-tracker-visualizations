package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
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
    log.Printf("Getting coordinates for location: %s", location)
    encodedLocation := url.QueryEscape(location)
    apiURL := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1", encodedLocation)

    client := &http.Client{
        Timeout: 10 * time.Second,
    }

    req, err := http.NewRequest("GET", apiURL, nil)
    if err != nil {
        log.Printf("Error creating request: %v", err)
        return nil, err
    }

    resp, err := client.Do(req)
    if err != nil {
        log.Printf("Error making request: %v", err)
        return nil, err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        log.Printf("Error reading response body: %v", err)
        return nil, err
    }

    log.Printf("Raw response for %s: %s", location, string(body))

    var result OpenMeteoResponse
    if err := json.Unmarshal(body, &result); err != nil {
        log.Printf("Error unmarshaling JSON: %v", err)
        return nil, err
    }

    if len(result.Results) == 0 {
        log.Printf("No results found for location: %s", location)
        return nil, fmt.Errorf("no coordinates found for location: %s", location)
    }

    location_data := result.Results[0]
    log.Printf("Successfully found coordinates for %s: lat=%f, lng=%f", 
        location, location_data.Latitude, location_data.Longitude)

    return &GeoLocation{
        Lat: location_data.Latitude,
        Lng: location_data.Longitude,
    }, nil
}