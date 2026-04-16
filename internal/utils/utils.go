package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"weather-api/internal/models"
)

func GetCityCoordinates(cityName string) (float64, float64, error) {
	u, err := url.Parse("https://geocoding-api.open-meteo.com/v1/search")
	if err != nil {
		return 0, 0, err
	}

	q := u.Query()
	q.Set("name", cityName)
	q.Set("count", "1")
	u.RawQuery = q.Encode()

	resp, err := http.Get(u.String())
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	var geo models.GeocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&geo); err != nil {
		return 0, 0, err
	}

	if len(geo.Results) == 0 {
		return 0, 0, fmt.Errorf("city not found: %s", cityName)
	}

	return geo.Results[0].Latitude, geo.Results[0].Longitude, nil
}

func GetCities(countryName string) ([]models.Coordinates, error) {
	url := fmt.Sprintf("https://geodb-free-service.wirefreethought.com/v1/geo/countries/%s/places?types=CITY", countryName)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result models.GeoDBResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func GetCityByCoordinates(lat, lon float64) (string, error) {
	url := fmt.Sprintf("https://geodb-free-service.wirefreethought.com/v1/geo/locations/%f+%f/nearbyCities", lat, lon)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Data []struct {
			Name string `json:"name"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Data) == 0 {
		return "", fmt.Errorf("city not found")
	}

	return result.Data[0].Name, nil
}

func GetRecommendations(temp float64) string {
	if temp < 10 {
		return "холодно. рекомендуется тёплая одежда"
	} else if temp <= 20 {
		return "прохладно. рекомендуется куртка"
	}
	return "тепло. рекомендуется лёгкая одежда"
}
