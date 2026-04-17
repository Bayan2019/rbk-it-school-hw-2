package service

import "context"

type CountryStateCityProvider interface {
	GetStatesOfCountry(ctx context.Context, ciso string) ([]State, error)
	GetCitiesOfStateOfCountry(ctx context.Context, ciso string, siso string) ([]City, error)
}

type State struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	CountryID   string `json:"country_id"`
	CountryCode string `json:"country_code"`
	Iso2        string `json:"iso2"`
	Latitude    string `json:"latitude"`
	Longitude   string `json:"longitude"`
	Timezone    string `json:"timezone"`
}

type City struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
