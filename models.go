package main

import "time"

// Config holds application configuration from environment variables.
type Config struct {
	APIKey         string
	ListenAddr     string
	DefaultLat     float64
	DefaultLon     float64
	DefaultRadius  int
	RefreshSeconds int
}

// --- FUTAR API response types ---

type FutarResponse struct {
	CurrentTime int64  `json:"currentTime"`
	Status      string `json:"status"`
	Code        int    `json:"code"`
	Data        FutarData `json:"data"`
}

type FutarData struct {
	List          []FutarRouteGroup `json:"list"`
	OutOfRange    bool              `json:"outOfRange"`
	LimitExceeded bool             `json:"limitExceeded"`
	References    FutarRefs         `json:"references"`
}

type FutarRouteGroup struct {
	RouteID   string          `json:"routeId"`
	Headsign  string          `json:"headsign"`
	StopTimes []FutarStopTime `json:"stopTimes"`
}

type FutarStopTime struct {
	StopID                 string `json:"stopId"`
	StopHeadsign           string `json:"stopHeadsign"`
	ArrivalTime            int64  `json:"arrivalTime"`
	DepartureTime          int64  `json:"departureTime"`
	PredictedArrivalTime   int64  `json:"predictedArrivalTime"`
	PredictedDepartureTime int64  `json:"predictedDepartureTime"`
	TripID                 string `json:"tripId"`
	Canceled               bool   `json:"canceled"`
}

type FutarRefs struct {
	Routes map[string]FutarRoute `json:"routes"`
	Stops  map[string]FutarStop  `json:"stops"`
	Trips  map[string]FutarTrip  `json:"trips"`
}

type FutarRoute struct {
	ID        string `json:"id"`
	ShortName string `json:"shortName"`
	Type      string `json:"type"`
	Color     string `json:"color"`
	TextColor string `json:"textColor"`
}

type FutarStop struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

type FutarTrip struct {
	ID           string `json:"id"`
	RouteID      string `json:"routeId"`
	TripHeadsign string `json:"tripHeadsign"`
}

// --- Geocoding types ---

type NominatimResult struct {
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
}

// --- View model types ---

type Departure struct {
	RouteName     string
	RouteType     string
	RouteColor    string
	TextColor     string
	Headsign      string
	DepartureTime time.Time
	IsRealtime    bool
	MinutesAway   int
	Canceled      bool
}

type StopGroup struct {
	StopName   string
	StopID     string
	Departures []Departure
}

type PageData struct {
	StopGroups     []StopGroup
	Query          string
	Lat            float64
	Lon            float64
	Radius         int
	RefreshSeconds int
	Error          string
	LastUpdated    time.Time
	LimitExceeded  bool
}
