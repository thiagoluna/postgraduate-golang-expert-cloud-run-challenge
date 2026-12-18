package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/configs"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/infra/viacep"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/infra/weatherapi"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/infra/web"
)

func main() {
	cfg, err := configs.LoadConfig(".")
	if err != nil {
		panic(err)
	}
	if cfg.WeatherAPIKey == "" {
		log.Fatal("WEATHER_API_KEY não configurada")
	}

	weatherHandler := web.NewWeatherHandler(
		viacep.NewClient(viacep.DefaultBaseURL),
		weatherapi.NewClient(weatherapi.DefaultBaseURL, cfg.WeatherAPIKey),
	)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Get("/weather/{cep}", weatherHandler.GetWeather)

	log.Printf("servidor iniciado na porta %s", cfg.WebServerPort)
	if err := http.ListenAndServe(":"+cfg.WebServerPort, r); err != nil {
		log.Fatal(err)
	}
}
