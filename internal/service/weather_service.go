package service

import (
	"context"
	"fmt"
	"sort"
	"weather-api/internal/utils"
)

type WeatherProvider interface {
	GetCurrentWeather(ctx context.Context, lat, lon float64) (*ProviderWeatherResponse, error)
	GetWeatherByCity(ctx context.Context, cityName string) (*ProviderWeatherResponse, error)
	GetWeatherByCountry(ctx context.Context, countryCode string) ([]*ProviderWeatherResponse, error)
	GetWeatherTop(ctx context.Context, countryName string) ([]*ProviderWeatherResponse, error)
}

type ProviderWeatherResponse struct {
	Name        string
	Temperature float64
	WindSpeed   float64
	WeatherCode int
	Time        string
	Lat         float64
	Lon         float64
}

type WeatherResult struct {
	Name           string  `json:"name"`
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	Temperature    float64 `json:"temperature"`
	Recommendation string  `json:"recommendation"`
	WindSpeed      float64 `json:"wind_speed"`
	WeatherCode    int     `json:"weather_code"`
	Time           string  `json:"time"`
	Description    string  `json:"description"`
}

type WeatherService struct {
	provider WeatherProvider
}

func NewWeatherService(provider WeatherProvider) *WeatherService {
	return &WeatherService{
		provider: provider,
	}
}

func (s *WeatherService) GetWeather(ctx context.Context, lat, lon float64) (*WeatherResult, error) {
	resp, err := s.provider.GetCurrentWeather(ctx, lat, lon)
	if err != nil {
		return nil, fmt.Errorf("get weather from provider: %w", err)
	}

	r := utils.GetRecommendations(resp.Temperature)
	return &WeatherResult{
		Name:           resp.Name,
		Latitude:       lat,
		Longitude:      lon,
		Temperature:    resp.Temperature,
		Recommendation: r,
		WindSpeed:      resp.WindSpeed,
		WeatherCode:    resp.WeatherCode,
		Time:           resp.Time,
		Description:    mapWeatherCode(resp.WeatherCode),
	}, nil
}

func (s *WeatherService) GetWeatherByCity(ctx context.Context, cityName string) (*WeatherResult, error) {
	resp, err := s.provider.GetWeatherByCity(ctx, cityName)
	if err != nil {
		return nil, fmt.Errorf("get weather by city from provider: %w", err)
	}

	r := utils.GetRecommendations(resp.Temperature)
	return &WeatherResult{
		Name:           resp.Name,
		Latitude:       resp.Lat,
		Longitude:      resp.Lon,
		Temperature:    resp.Temperature,
		Recommendation: r,
		WindSpeed:      resp.WindSpeed,
		WeatherCode:    resp.WeatherCode,
		Time:           resp.Time,
		Description:    mapWeatherCode(resp.WeatherCode),
	}, nil
}

func (s *WeatherService) GetWeatherByCountry(ctx context.Context, countryName string) ([]*WeatherResult, error) {
	resp, err := s.provider.GetWeatherByCountry(ctx, countryName)
	if err != nil {
		return nil, fmt.Errorf("get provider weather by country from provider: %w", err)
	}

	var result []*WeatherResult
	for _, w := range resp {
		r := utils.GetRecommendations(w.Temperature)
		result = append(result, &WeatherResult{
			Name:           w.Name,
			Latitude:       w.Lat,
			Longitude:      w.Lon,
			Temperature:    w.Temperature,
			Recommendation: r,
			WindSpeed:      w.WindSpeed,
			WeatherCode:    w.WeatherCode,
			Time:           w.Time,
			Description:    mapWeatherCode(w.WeatherCode),
		})
	}

	return result, nil
}

func (s *WeatherService) GetWeatherTop(ctx context.Context, countryName string) ([]*WeatherResult, error) {
	resp, err := s.provider.GetWeatherByCountry(ctx, countryName)
	if err != nil {
		return nil, fmt.Errorf("get provider weather top from provider: %w", err)
	}

	sort.Slice(resp, func(i, j int) bool {
		return resp[i].Temperature > resp[j].Temperature
	})

	if len(resp) > 3 {
		resp = resp[:3]
	}

	var result []*WeatherResult
	for _, w := range resp {
		r := utils.GetRecommendations(w.Temperature)
		result = append(result, &WeatherResult{
			Name:           w.Name,
			Latitude:       w.Lat,
			Longitude:      w.Lon,
			Temperature:    w.Temperature,
			Recommendation: r,
			WindSpeed:      w.WindSpeed,
			WeatherCode:    w.WeatherCode,
			Time:           w.Time,
			Description:    mapWeatherCode(w.WeatherCode),
		})
	}

	return result, nil
}

func mapWeatherCode(code int) string {
	switch code {
	case 0:
		return "Ясно"
	case 1, 2, 3:
		return "Переменная облачность"
	case 45, 48:
		return "Туман"
	case 51, 53, 55:
		return "Морось"
	case 61, 63, 65:
		return "Дождь"
	case 71, 73, 75:
		return "Снег"
	case 95:
		return "Гроза"
	default:
		return "Неизвестно"
	}
}
