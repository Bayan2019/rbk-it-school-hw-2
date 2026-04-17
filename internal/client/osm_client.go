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

type OsmClient struct {
	client    *http.Client
	baseURL   string
	limiter   *rate.Limiter
	userAgent string
}

func NewOsmClient(cfg configuration.ApiConfiguration) *OsmClient {
	return &OsmClient{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL:   "https://nominatim.openstreetmap.org",
		limiter:   cfg.Limiter,
		userAgent: cfg.UserAgent,
	}
}

func (client *OsmClient) GetDetailsOfCountry(ctx context.Context, country string) (service.PlaceDetails, error) {
	var details service.PlaceDetails

	err := client.limiter.Wait(ctx)
	if err != nil {
		return details, err
	}

	url := fmt.Sprintf("%s/search?country=%s&format=json", client.baseURL, country)

	req1, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return details, fmt.Errorf("Error creating request 1: %v", err)
	}

	req1.Header.Set("User-Agent", client.userAgent)

	res1, err := client.client.Do(req1)
	if err != nil {
		return details, fmt.Errorf("Error doing request 1: %v", err)
	}
	defer res1.Body.Close()

	var places []service.Place

	decoder := json.NewDecoder(res1.Body)
	err = decoder.Decode(&places)
	if err != nil {
		return details, fmt.Errorf("Error decoding places of country %s of request 1: %v", country, err)
	}

	if len(places) < 1 {
		return details, fmt.Errorf("country %s not found", country)
	}

	place := places[0]

	url = fmt.Sprintf("%s/details?place_id=%d&format=json", client.baseURL, place.PlaceID)

	req2, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return details, fmt.Errorf("Error creating request 2: %v", err)
	}

	req2.Header.Set("User-Agent", client.userAgent)

	res2, err := client.client.Do(req2)
	if err != nil {
		return details, fmt.Errorf("Error doing request 2: %v", err)
	}
	defer res2.Body.Close()

	decoder2 := json.NewDecoder(res2.Body)
	err = decoder2.Decode(&details)
	if err != nil {
		return details, fmt.Errorf("Error decoding details of country %s of id=%d of request 1: %v",
			country, place.PlaceID, err)
	}

	details.Name = place.Name

	return details, nil
}

func (client *OsmClient) GetInfoOfCity(ctx context.Context, city string) (service.Place, error) {
	var place service.Place

	url := fmt.Sprintf("%s/search?city=%s&format=json", client.baseURL, city)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		// fmt.Println("Error creating request:", err)
		return place, fmt.Errorf("Error creating request: %v", err)
	}

	req.Header.Set("User-Agent", client.userAgent)

	res, err := client.client.Do(req)
	if err != nil {
		return place, err
	}
	defer res.Body.Close()

	var places []service.Place

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&places)
	if err != nil {
		return place, err
	}

	if len(places) < 1 {
		return place, fmt.Errorf("city %s not found", city)
	}

	place = places[0]

	return place, nil
}

func (client *OsmClient) GetInfoOfCityOfCountry(ctx context.Context, city string, country string) (service.Place, error) {
	var place service.Place

	err := client.limiter.Wait(ctx)
	if err != nil {
		return place, err
	}

	url := fmt.Sprintf("%s/search?city=%s&country=%s&format=json", client.baseURL, city, country)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return place, fmt.Errorf("Error creating request -- search?city=%s&country=%s -- to : %v",
			city, country, err)
	}

	req.Header.Set("User-Agent", client.userAgent)

	res, err := client.client.Do(req)
	if err != nil {
		return place, fmt.Errorf("Error doing request -- search?city=%s&country=%s -- to : %v",
			city, country, err)
	}
	defer res.Body.Close()

	var places []service.Place

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&places)
	if err != nil {
		return place, fmt.Errorf("Error decoding places of request -- search?city=%s&country=%s -- to : %v",
			city, country, err)
	}

	if len(places) < 1 {
		return place, fmt.Errorf("city %s of country %s not found", city, country)
	}

	place = places[0]

	return place, nil
}
