package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/infra/viacep"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/infra/weatherapi"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/temperature"
)

var cepRegex = regexp.MustCompile(`^\d{5}-?\d{3}$`)

type WeatherHandler struct {
	viaCEP     *viacep.Client
	weatherAPI *weatherapi.Client
}

func NewWeatherHandler(viaCEP *viacep.Client, weatherAPI *weatherapi.Client) *WeatherHandler {
	return &WeatherHandler{
		viaCEP:     viaCEP,
		weatherAPI: weatherAPI,
	}
}

func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	cep := chi.URLParam(r, "cep")
	if !cepRegex.MatchString(cep) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}
	cep = strings.ReplaceAll(cep, "-", "")

	city, err := h.viaCEP.FindCity(r.Context(), cep)
	if errors.Is(err, viacep.ErrZipcodeNotFound) {
		http.Error(w, "can not find zipcode", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("erro ao consultar o ViaCEP: %v", err)
		http.Error(w, "error fetching zipcode", http.StatusInternalServerError)
		return
	}

	tempC, err := h.weatherAPI.FindTempC(r.Context(), city)
	if err != nil {
		log.Printf("erro ao consultar a WeatherAPI: %v", err)
		http.Error(w, "error fetching weather", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(temperature.FromCelsius(tempC))
}
