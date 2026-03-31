package main

import (
	"embed"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
)

//go:embed templates/*
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

var tmpl = template.Must(template.New("").Funcs(template.FuncMap{
	"minus5": func(n int) int { return n - 5 },
}).ParseFS(templateFS, "templates/*.html"))

func handleIndex(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pd := parseDepartureRequest(r, cfg)

		if pd.Lat != 0 && pd.Lon != 0 {
			groups, limitExceeded, err := fetchDepartures(cfg.APIKey, pd.Lat, pd.Lon, pd.Radius)
			if err != nil {
				log.Printf("FUTAR error: %v", err)
				pd.Error = "Failed to fetch departures: " + err.Error()
			} else {
				pd.StopGroups = groups
				pd.LimitExceeded = limitExceeded
			}
		}

		pd.LastUpdated = time.Now()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "index.html", pd); err != nil {
			log.Printf("Template error: %v", err)
		}
	}
}

func handleDepartures(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pd := parseDepartureRequest(r, cfg)

		if pd.Lat != 0 && pd.Lon != 0 {
			groups, limitExceeded, err := fetchDepartures(cfg.APIKey, pd.Lat, pd.Lon, pd.Radius)
			if err != nil {
				log.Printf("FUTAR error: %v", err)
				pd.Error = "Failed to fetch departures: " + err.Error()
			} else {
				pd.StopGroups = groups
				pd.LimitExceeded = limitExceeded
			}
		}

		pd.LastUpdated = time.Now()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.ExecuteTemplate(w, "departures", pd); err != nil {
			log.Printf("Template error: %v", err)
		}
	}
}

func handleGeocode() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if q == "" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("[]"))
			return
		}

		results, err := geocodeSuggestions(q, 5)
		if err != nil {
			log.Printf("Geocode error: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte("[]"))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}

func parseDepartureRequest(r *http.Request, cfg Config) PageData {
	q := r.URL.Query()
	pd := PageData{
		Query:          q.Get("q"),
		Radius:         cfg.DefaultRadius,
		RefreshSeconds: cfg.RefreshSeconds,
	}

	// Parse radius if provided
	if rStr := q.Get("radius"); rStr != "" {
		if rv, err := strconv.Atoi(rStr); err == nil && rv > 0 {
			pd.Radius = rv
		}
	}

	// If lat/lon provided directly, use them
	if latStr, lonStr := q.Get("lat"), q.Get("lon"); latStr != "" && lonStr != "" {
		lat, errLat := strconv.ParseFloat(latStr, 64)
		lon, errLon := strconv.ParseFloat(lonStr, 64)
		if errLat == nil && errLon == nil {
			pd.Lat = lat
			pd.Lon = lon
			return pd
		}
	}

	// If address query provided, geocode it
	if pd.Query != "" {
		lat, lon, displayName, err := geocode(pd.Query)
		if err != nil {
			pd.Error = "Could not find address: " + err.Error()
		} else {
			pd.Lat = lat
			pd.Lon = lon
			pd.Query = displayName
		}
		return pd
	}

	// Fall back to defaults
	pd.Lat = cfg.DefaultLat
	pd.Lon = cfg.DefaultLon
	return pd
}
