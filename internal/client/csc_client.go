package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Bayan2019/rbk-it-school-hw-2/internal/configuration"
	"github.com/Bayan2019/rbk-it-school-hw-2/internal/service"
	"golang.org/x/time/rate"
)

type CscClient struct {
	client  *http.Client
	baseURL string
	limiter *rate.Limiter
	apiKey  string
}

func NewCscClient(cfg configuration.ApiConfiguration) *CscClient {
	return &CscClient{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: "https://api.countrystatecity.in/v1/countries",
		limiter: cfg.Limiter,
		apiKey:  cfg.ApiCountryStateState,
	}
}

func (client *CscClient) GetStatesOfCountry(ctx context.Context, ciso string) ([]service.State, error) {
	var states []service.State

	url := fmt.Sprintf("%s/%s/states", client.baseURL, ciso)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return states, fmt.Errorf("Error creating request: %v", err)
	}

	req.Header.Set("X-CSCAPI-KEY", client.apiKey)

	res, err := client.client.Do(req)
	if err != nil {
		return states, err
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&states)
	if err != nil {
		return states, err
	}

	return states, nil
}

func (client *CscClient) GetCitiesOfStateOfCountry(ctx context.Context, ciso string, siso string) ([]service.City, error) {
	var cities []service.City

	url := fmt.Sprintf("%s/%s/states/%s/cities", client.baseURL, ciso, siso)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return cities, fmt.Errorf("Error creating request: %v", err)
	}

	req.Header.Set("X-CSCAPI-KEY", client.apiKey)

	res, err := client.client.Do(req)
	if err != nil {
		return cities, err
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&cities)
	if err != nil {
		return cities, err
	}

	return cities, nil
}
