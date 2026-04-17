package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	"golang.org/x/time/rate"

	"github.com/Bayan2019/rbk-it-school-hw-2/internal/client"
	"github.com/Bayan2019/rbk-it-school-hw-2/internal/configuration"
	"github.com/Bayan2019/rbk-it-school-hw-2/internal/handler"
	"github.com/Bayan2019/rbk-it-school-hw-2/internal/service"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		fmt.Printf("warning: assuming default configuration: .env unreadable: %v\n", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	userAgent := os.Getenv("USER_AGENT")
	if userAgent == "" {
		userAgent = "weather-api/1.0 (example@gmail.com)"
	}

	configuration.ApiCfg = &configuration.ApiConfiguration{
		ApiCountryStateState: os.Getenv("COUNTRYSTATECITY_APIKEY"),
		UserAgent:            userAgent,
		Limiter:              rate.NewLimiter(rate.Every(time.Second), 5),
	}

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		// AllowOriginFunc: ,
		// AllowedOrigins: []string{"https://*", "http://*"},
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	weatherClient := client.NewWeatherClient(httpClient)
	osmClient := client.NewOsmClient(*configuration.ApiCfg)
	cscClient := client.NewCscClient(*configuration.ApiCfg)

	weatherService := service.NewWeatherService(weatherClient, osmClient, cscClient)
	weatherHandler := handler.NewWeatherHandler(weatherService)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	router.Route("/api", func(r chi.Router) {
		r.Get("/weather", weatherHandler.GetWeather)
	})

	router.Get("/weather/{city}", weatherHandler.GetWeatherCity)
	router.Get("/weather/country/{country}", weatherHandler.GetWeathersCountry)
	router.Get("/weather/country/{country}/top", weatherHandler.GetTopWeathersCountry)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("server started on %s", addr)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: time.Second * 300,
	}

	log.Printf("Serving on: http://localhost:%s\n", port)
	log.Fatal(srv.ListenAndServe())
}
