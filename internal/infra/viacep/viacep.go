package viacep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const DefaultBaseURL = "https://viacep.com.br"

var ErrZipcodeNotFound = errors.New("can not find zipcode")

type ViaCEP struct {
	Cep        string `json:"cep"`
	Localidade string `json:"localidade"`
	Uf         string `json:"uf"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) FindCity(ctx context.Context, cep string) (string, error) {
	url := fmt.Sprintf("%s/ws/%s/json/", c.baseURL, cep)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("viacep: status %d", resp.StatusCode)
	}

	var data ViaCEP
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}

	// Para CEP inexistente o ViaCEP responde 200 com {"erro": "true"}, sem localidade.
	if data.Localidade == "" {
		return "", ErrZipcodeNotFound
	}

	return data.Localidade, nil
}
