package service

import (
	"context"
	"fmt"
	"sort"
	"strconv"
)

type WeatherProvider interface {
	GetCurrentWeather(ctx context.Context, lat, lon float64) (*ProviderWeatherResponse, error)
}

type ProviderWeatherResponse struct {
	Temperature float64
	WindSpeed   float64
	WeatherCode int
	Time        string
}

type WeatherResult struct {
	Latitude       float64 `json:"latitude"`
	Longitude      float64 `json:"longitude"`
	Temperature    float64 `json:"temperature"`
	WindSpeed      float64 `json:"wind_speed"`
	WeatherCode    int     `json:"weather_code"`
	Time           string  `json:"time"`
	Description    string  `json:"description"`
	Recommendation string  `json:"recommendation"`
}

type WeatherService struct {
	weatherProvider WeatherProvider
	osmProvider     OsmProvider
	cscProvider     CountryStateCityProvider
}

func NewWeatherService(weatherProvider WeatherProvider,
	osmProvider OsmProvider,
	cscProvider CountryStateCityProvider) *WeatherService {

	return &WeatherService{
		weatherProvider: weatherProvider,
		osmProvider:     osmProvider,
		cscProvider:     cscProvider,
	}
}

func (s *WeatherService) GetWeather(ctx context.Context, lat, lon float64) (*WeatherResult, error) {
	resp, err := s.weatherProvider.GetCurrentWeather(ctx, lat, lon)
	if err != nil {
		return nil, fmt.Errorf("get weather from provider: %w", err)
	}

	return &WeatherResult{
		Latitude:    lat,
		Longitude:   lon,
		Temperature: resp.Temperature,
		WindSpeed:   resp.WindSpeed,
		WeatherCode: resp.WeatherCode,
		Time:        resp.Time,
		Description: mapWeatherCode(resp.WeatherCode),
	}, nil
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

func (s *WeatherService) GetWeatherOfCity(ctx context.Context, city string) (*WeatherResult, error) {

	cityPlace, err := s.osmProvider.GetInfoOfCity(ctx, city)
	if err != nil {
		return nil, err
	}

	lat, err := strconv.ParseFloat(cityPlace.Lat, 64)
	if err != nil {
		return nil, err
	}
	lon, err := strconv.ParseFloat(cityPlace.Lon, 64)
	if err != nil {
		return nil, err
	}

	resp, err := s.weatherProvider.GetCurrentWeather(ctx, lat, lon)
	if err != nil {
		return nil, fmt.Errorf("get weather from provider: %w", err)
	}

	return &WeatherResult{
		Latitude:       lat,
		Longitude:      lon,
		Temperature:    resp.Temperature,
		WindSpeed:      resp.WindSpeed,
		WeatherCode:    resp.WeatherCode,
		Time:           resp.Time,
		Description:    mapWeatherCode(resp.WeatherCode),
		Recommendation: mapWeatherTemperature(resp.Temperature),
	}, nil
}

func mapWeatherTemperature(temp float64) string {
	if temp < 8.0 {
		return "холодно — тёплая одежда"
	} else if temp < 18.0 {
		return "прохладно — куртка"
	} else {
		return "тепло — лёгкая одежда"
	}
}

func (s *WeatherService) GetWeatherOfCitiesOfCountry(ctx context.Context, country string) (map[string]WeatherResult, error) {

	details, err := s.osmProvider.GetDetailsOfCountry(ctx, country)
	if err != nil {
		return nil, fmt.Errorf("Error getting Details of Country: %v", err)
	}

	states, err := s.cscProvider.GetStatesOfCountry(ctx, details.CountryCode)
	if err != nil {
		return nil, fmt.Errorf("Error getting States of Country %s: %v", details.CountryCode, err)
	}

	cities := []string{}

	for _, state := range states {
		citiesState, err := s.cscProvider.GetCitiesOfStateOfCountry(ctx, details.CountryCode, state.Iso2)
		if err != nil {
			// return nil, fmt.Errorf("Error getting Cities of State %s of Country %s: %v", state.Name, country, err)
			continue
		}
		for _, c := range citiesState {
			cities = append(cities, fmt.Sprintf("%s, %s", c.Name, state.Name))
		}
	}

	results := make(map[string]WeatherResult)

	for _, city := range cities {
		cityPlace, err := s.osmProvider.GetInfoOfCityOfCountry(ctx, city, details.Name)
		if err != nil {
			continue
		}
		lat, err := strconv.ParseFloat(cityPlace.Lat, 64)
		if err != nil {
			return nil, err
		}
		lon, err := strconv.ParseFloat(cityPlace.Lon, 64)
		if err != nil {
			return nil, err
		}
		result, err := s.GetWeather(ctx, lat, lon)

		results[city] = *result
	}

	return results, nil
}

func (s *WeatherService) GetTopCitiesWeatherOfCountry(ctx context.Context, country string) (map[string]WeatherResult, error) {
	citiesWeather, err := s.GetWeatherOfCitiesOfCountry(ctx, country)
	if err != nil {
		return nil, err
	}

	// 1. Get all cities
	cities := make([]string, 0, len(citiesWeather))
	for city := range citiesWeather {
		cities = append(cities, city)
	}

	// 2. Sort cities based on the values in the temperature
	sort.Slice(cities, func(i, j int) bool {
		return citiesWeather[cities[i]].Temperature > citiesWeather[cities[j]].Temperature // Change < to > for descending
	})

	result := make(map[string]WeatherResult)

	for _, city := range cities[:3] {
		result[city] = citiesWeather[city]
	}

	return result, nil
}
