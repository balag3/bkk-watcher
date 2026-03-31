package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

const nominatimURL = "https://nominatim.openstreetmap.org/search"

func geocode(query string) (float64, float64, string, error) {
	results, err := geocodeSuggestions(query, 1)
	if err != nil {
		return 0, 0, "", err
	}
	if len(results) == 0 {
		return 0, 0, "", fmt.Errorf("no results found for %q", query)
	}

	lat, _ := strconv.ParseFloat(results[0].Lat, 64)
	lon, _ := strconv.ParseFloat(results[0].Lon, 64)
	return lat, lon, results[0].DisplayName, nil
}

func geocodeSuggestions(query string, limit int) ([]NominatimResult, error) {
	params := url.Values{}
	params.Set("q", query)
	params.Set("format", "jsonv2")
	params.Set("limit", strconv.Itoa(limit))
	params.Set("countrycodes", "hu")
	params.Set("viewbox", "18.9,47.6,19.2,47.35")
	params.Set("bounded", "0")

	req, err := http.NewRequest("GET", nominatimURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("geocode request build failed: %w", err)
	}
	req.Header.Set("User-Agent", "BKK-Watcher/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("geocode request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocode returned status %d", resp.StatusCode)
	}

	var results []NominatimResult
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode geocode response: %w", err)
	}

	return results, nil
}
