package configs

import (
	"github.com/spf13/viper"
)

type conf struct {
	WebServerPort string `mapstructure:"PORT"`
	WeatherAPIKey string `mapstructure:"WEATHER_API_KEY"`
}

func LoadConfig(path string) (*conf, error) {
	var cfg *conf

	// Defaults garantem que o viper conheça todas as chaves, permitindo que
	// AutomaticEnv funcione mesmo sem o arquivo .env (ex: Cloud Run, que injeta PORT).
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("WEATHER_API_KEY", "")

	viper.SetConfigType("env")
	viper.AddConfigPath(path)
	viper.SetConfigFile(path + "/.env")
	viper.AutomaticEnv()
	// O .env é opcional: se não existir, valem os defaults e as variáveis de ambiente.
	_ = viper.ReadInConfig()

	err := viper.Unmarshal(&cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}
