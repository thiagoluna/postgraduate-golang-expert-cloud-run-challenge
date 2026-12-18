package temperature

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFromCelsius(t *testing.T) {
	temp := FromCelsius(28.5)
	assert.Equal(t, 28.5, temp.Celsius)
	assert.Equal(t, 83.3, temp.Fahrenheit)
	assert.Equal(t, 301.5, temp.Kelvin)

	temp = FromCelsius(0)
	assert.Equal(t, 0.0, temp.Celsius)
	assert.Equal(t, 32.0, temp.Fahrenheit)
	assert.Equal(t, 273.0, temp.Kelvin)

	temp = FromCelsius(-10)
	assert.Equal(t, -10.0, temp.Celsius)
	assert.Equal(t, 14.0, temp.Fahrenheit)
	assert.Equal(t, 263.0, temp.Kelvin)
}
