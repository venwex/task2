package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"weather-api/internal/utils"

	"weather-api/internal/service"
)

type WeatherClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewWeatherClient(httpClient *http.Client) *WeatherClient {
	return &WeatherClient{
		httpClient: httpClient,
		baseURL:    "https://api.open-meteo.com/v1/forecast",
	}
}

type openMeteoResponse struct {
	CurrentWeather struct {
		Temperature float64 `json:"temperature"`
		Windspeed   float64 `json:"windspeed"`
		Weathercode int     `json:"weathercode"`
		Time        string  `json:"time"`
	} `json:"current_weather"`
}

func (c *WeatherClient) GetCurrentWeather(ctx context.Context, lat, lon float64) (*service.ProviderWeatherResponse, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}

	q := u.Query()
	q.Set("latitude", fmt.Sprintf("%.4f", lat))
	q.Set("longitude", fmt.Sprintf("%.4f", lon))
	q.Set("current_weather", "true")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call external api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("external api returned status: %d", resp.StatusCode)
	}

	var result openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode external api response: %w", err)
	}

	city, err := utils.GetCityByCoordinates(lat, lon)
	if err != nil {
		return nil, fmt.Errorf("get city coordinates: %w", err)
	}

	return &service.ProviderWeatherResponse{
		Name:        city,
		Temperature: result.CurrentWeather.Temperature,
		WindSpeed:   result.CurrentWeather.Windspeed,
		WeatherCode: result.CurrentWeather.Weathercode,
		Time:        result.CurrentWeather.Time,
	}, nil
}

func (c *WeatherClient) GetWeatherByCity(ctx context.Context, cityName string) (*service.ProviderWeatherResponse, error) {
	lat, lon, err := utils.GetCityCoordinates(cityName)
	if err != nil {
		return nil, fmt.Errorf("get city coordinates: %w", err)
	}

	resp, err := c.GetCurrentWeather(ctx, lat, lon)
	if err != nil {
		return nil, fmt.Errorf("get current weather: %w", err)
	}

	resp.Name = cityName
	resp.Lat = lat
	resp.Lon = lon
	return resp, nil
}

func (c *WeatherClient) GetWeatherByCountry(ctx context.Context, countryName string) ([]*service.ProviderWeatherResponse, error) {
	cities, err := utils.GetCities(countryName)
	if err != nil {
		return nil, fmt.Errorf("get cities: %w", err)
	}

	weatherCities := make([]*service.ProviderWeatherResponse, 0)

	for _, city := range cities {
		weatherCity, err := c.GetCurrentWeather(ctx, city.Lat, city.Lon)
		if err != nil {
			return nil, fmt.Errorf("get weather for city %s: %w", city.Name, err)
		}

		weatherCity.Name = city.Name
		weatherCity.Lat = city.Lat
		weatherCity.Lon = city.Lon

		weatherCities = append(weatherCities, weatherCity)
	}

	return weatherCities, nil
}

func (c *WeatherClient) GetWeatherTop(ctx context.Context, countryName string) ([]*service.ProviderWeatherResponse, error) {
	result, err := c.GetWeatherByCountry(ctx, countryName)
	if err != nil {
		return nil, fmt.Errorf("get city: %w", err)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Temperature > result[j].Temperature
	})

	if len(result) > 3 {
		result = result[:3]
	}

	return result, nil
}
