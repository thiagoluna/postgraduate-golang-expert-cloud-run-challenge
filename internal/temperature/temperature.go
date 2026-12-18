package temperature

import "math"

type Temperature struct {
	Celsius    float64 `json:"temp_C"`
	Fahrenheit float64 `json:"temp_F"`
	Kelvin     float64 `json:"temp_K"`
}

func FromCelsius(celsius float64) Temperature {
	return Temperature{
		Celsius:    round(celsius),
		Fahrenheit: round(celsius*1.8 + 32),
		Kelvin:     round(celsius + 273),
	}
}

// Evita ruído de ponto flutuante na resposta (ex: 83.30000000000001).
func round(value float64) float64 {
	return math.Round(value*100) / 100
}
