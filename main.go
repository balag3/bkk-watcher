package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

func main() {
	cfg := loadConfig()

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticFS)))
	mux.HandleFunc("GET /api/departures", handleDepartures(cfg))
	mux.HandleFunc("GET /api/geocode", handleGeocode())
	mux.HandleFunc("GET /", handleIndex(cfg))

	log.Printf("BKK Watcher listening on %s", cfg.ListenAddr)
	log.Fatal(http.ListenAndServe(cfg.ListenAddr, mux))
}

func loadConfig() Config {
	apiKey := os.Getenv("BKK_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "BKK_API_KEY environment variable is required")
		os.Exit(1)
	}

	cfg := Config{
		APIKey:         apiKey,
		ListenAddr:     envOrDefault("LISTEN_ADDR", ":8080"),
		DefaultLat:     envFloatOrDefault("DEFAULT_LAT", 47.4979),
		DefaultLon:     envFloatOrDefault("DEFAULT_LON", 19.0402),
		DefaultRadius:  envIntOrDefault("DEFAULT_RADIUS", 500),
		RefreshSeconds: envIntOrDefault("REFRESH_SECONDS", 30),
	}
	return cfg
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envFloatOrDefault(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
