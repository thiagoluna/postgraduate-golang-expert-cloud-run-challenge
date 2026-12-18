package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/infra/viacep"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/infra/weatherapi"
	"github.com/thiagoluna/postgraduate-golang-expert-cloud-run-challenge/internal/temperature"
)

const testAPIKey = "test-key"

// Servidores falsos do ViaCEP e da WeatherAPI: os testes não dependem de rede nem de chave real.
func newTestRouter(t *testing.T) *chi.Mux {
	viaCEPServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ws/01153000/json/":
			w.Write([]byte(`{"cep":"01153-000","localidade":"São Paulo","uf":"SP"}`))
		default:
			w.Write([]byte(`{"erro":"true"}`))
		}
	}))
	t.Cleanup(viaCEPServer.Close)

	weatherAPIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != testAPIKey || r.URL.Query().Get("q") != "São Paulo" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Write([]byte(`{"current":{"temp_c":28.5}}`))
	}))
	t.Cleanup(weatherAPIServer.Close)

	handler := NewWeatherHandler(
		viacep.NewClient(viaCEPServer.URL),
		weatherapi.NewClient(weatherAPIServer.URL, testAPIKey),
	)
	r := chi.NewRouter()
	r.Get("/weather/{cep}", handler.GetWeather)
	return r
}

func doRequest(router *chi.Mux, cep string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/weather/"+cep, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestGetWeatherSuccess(t *testing.T) {
	router := newTestRouter(t)

	// O ViaCEP falso só responde ao CEP sem hífen, então o caso com hífen comprova a normalização.
	for _, cep := range []string{"01153000", "01153-000"} {
		rec := doRequest(router, cep)

		assert.Equal(t, http.StatusOK, rec.Code, cep)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"), cep)

		var temp temperature.Temperature
		assert.Nil(t, json.NewDecoder(rec.Body).Decode(&temp), cep)
		assert.Equal(t, 28.5, temp.Celsius, cep)
		assert.Equal(t, 83.3, temp.Fahrenheit, cep)
		assert.Equal(t, 301.5, temp.Kelvin, cep)
	}
}

func TestGetWeatherInvalidZipcode(t *testing.T) {
	router := newTestRouter(t)

	for _, cep := range []string{"123", "123456789", "0115300a", "01153-00", "0115-3000", "01153--000", "01153000-"} {
		rec := doRequest(router, cep)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, cep)
		assert.Equal(t, "invalid zipcode\n", rec.Body.String(), cep)
	}
}

func TestGetWeatherZipcodeNotFound(t *testing.T) {
	rec := doRequest(newTestRouter(t), "99999999")

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, "can not find zipcode\n", rec.Body.String())
}
