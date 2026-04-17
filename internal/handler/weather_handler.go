package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/Bayan2019/rbk-it-school-hw-2/internal/service"
	"github.com/go-chi/chi/v5"
)

type Service interface {
	GetWeather(ctx context.Context, lat, lon float64) (*service.WeatherResult, error)
	GetWeatherOfCity(ctx context.Context, city string) (*service.WeatherResult, error)
	GetWeatherOfCitiesOfCountry(ctx context.Context, country string) (map[string]service.WeatherResult, error)
	GetTopCitiesWeatherOfCountry(ctx context.Context, country string) (map[string]service.WeatherResult, error)
}

type WeatherHandler struct {
	service Service
}

func NewWeatherHandler(service Service) *WeatherHandler {
	return &WeatherHandler{
		service: service,
	}
}

// type ErrorResponse struct {
// 	Error string `json:"error"`
// }

func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lonStr := r.URL.Query().Get("lon")

	if latStr == "" || lonStr == "" {
		RespondWithError(w, http.StatusBadRequest, "query params lat and lon are required", nil)
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "invalid lat", err)
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "invalid lon", err)
		return
	}

	result, err := h.service.GetWeather(r.Context(), lat, lon)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}

func (h *WeatherHandler) GetWeatherCity(w http.ResponseWriter, r *http.Request) {
	city := chi.URLParam(r, "city")

	if city == "" {
		RespondWithError(w, http.StatusBadRequest, "path params city is required", nil)
		return
	}

	result, err := h.service.GetWeatherOfCity(r.Context(), city)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)

}

func (h *WeatherHandler) GetWeathersCountry(w http.ResponseWriter, r *http.Request) {
	country := chi.URLParam(r, "country")

	if country == "" {
		RespondWithError(w, http.StatusBadRequest, "path params country is required", nil)
		return
	}

	result, err := h.service.GetWeatherOfCitiesOfCountry(r.Context(), country)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}

func (h *WeatherHandler) GetTopWeathersCountry(w http.ResponseWriter, r *http.Request) {
	country := chi.URLParam(r, "country")

	if country == "" {
		RespondWithError(w, http.StatusBadRequest, "path params city is required", nil)
		return
	}

	result, err := h.service.GetTopCitiesWeatherOfCountry(r.Context(), country)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}
