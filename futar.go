package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"time"
)

const futarBaseURL = "https://futar.bkk.hu/api/query/v1/ws/otp/api/where"

var httpClient = &http.Client{Timeout: 10 * time.Second}

func fetchDepartures(apiKey string, lat, lon float64, radius int) ([]StopGroup, bool, error) {
	u := fmt.Sprintf("%s/arrivals-and-departures-for-location.json", futarBaseURL)

	params := url.Values{}
	params.Set("key", apiKey)
	params.Set("lat", strconv.FormatFloat(lat, 'f', 6, 64))
	params.Set("lon", strconv.FormatFloat(lon, 'f', 6, 64))
	params.Set("radius", strconv.Itoa(radius))
	params.Set("minutesBefore", "0")
	params.Set("minutesAfter", "120")
	params.Set("onlyDepartures", "true")

	resp, err := httpClient.Get(u + "?" + params.Encode())
	if err != nil {
		return nil, false, fmt.Errorf("FUTAR API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("FUTAR API returned status %d", resp.StatusCode)
	}

	var apiResp FutarResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, false, fmt.Errorf("failed to decode FUTAR response: %w", err)
	}

	if apiResp.Status != "OK" {
		return nil, false, fmt.Errorf("FUTAR API status: %s", apiResp.Status)
	}

	// Group by stop name (not ID) to consolidate platforms of the same physical stop
	stopMap := make(map[string]*StopGroup)

	for _, rg := range apiResp.Data.List {
		route, routeOk := apiResp.Data.References.Routes[rg.RouteID]

		for _, st := range rg.StopTimes {
			depEpoch := st.DepartureTime
			isRealtime := false
			if st.PredictedDepartureTime > 0 {
				depEpoch = st.PredictedDepartureTime
				isRealtime = true
			}

			depTime := time.Unix(depEpoch, 0)
			minutesAway := int(time.Until(depTime).Minutes())

			if minutesAway < -1 {
				continue
			}

			headsign := st.StopHeadsign
			if headsign == "" {
				headsign = rg.Headsign
			}

			dep := Departure{
				Headsign:      headsign,
				DepartureTime: depTime,
				IsRealtime:    isRealtime,
				MinutesAway:   minutesAway,
				Canceled:      st.Canceled,
			}

			if routeOk {
				dep.RouteName = route.ShortName
				dep.RouteType = route.Type
				dep.RouteColor = route.Color
				dep.TextColor = route.TextColor
			}

			stopName := st.StopID
			if stop, ok := apiResp.Data.References.Stops[st.StopID]; ok {
				stopName = stop.Name
			}

			sg, exists := stopMap[stopName]
			if !exists {
				sg = &StopGroup{
					StopName: stopName,
					StopID:   st.StopID,
				}
				stopMap[stopName] = sg
			}
			sg.Departures = append(sg.Departures, dep)
		}
	}

	// Sort departures within each stop, then collect and sort stops by name
	groups := make([]StopGroup, 0, len(stopMap))
	for _, sg := range stopMap {
		sort.Slice(sg.Departures, func(i, j int) bool {
			return sg.Departures[i].DepartureTime.Before(sg.Departures[j].DepartureTime)
		})
		groups = append(groups, *sg)
	}
	sort.SliceStable(groups, func(i, j int) bool {
		if groups[i].StopName != groups[j].StopName {
			return groups[i].StopName < groups[j].StopName
		}
		return groups[i].StopID < groups[j].StopID
	})

	return groups, apiResp.Data.LimitExceeded, nil
}
