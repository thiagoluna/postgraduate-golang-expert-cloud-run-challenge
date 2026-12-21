# Clima por CEP em Go

API que recebe um CEP brasileiro, identifica a cidade pelo [ViaCEP](https://viacep.com.br/) e retorna a temperatura atual pela [WeatherAPI](https://www.weatherapi.com/), em Celsius, Fahrenheit e Kelvin.

## URL no Google Cloud Run

https://weather-by-cep-254319067899.us-central1.run.app

A API responde em `GET /weather/{cep}`. Abrir só a URL base no navegador retorna `404 page not found`.

Para testar no navegador, abra:

https://weather-by-cep-254319067899.us-central1.run.app/weather/01153000

A resposta esperada é um JSON com as temperaturas, por exemplo:

```json
{"temp_C":27.9,"temp_F":82.22,"temp_K":300.9}
```

Os valores mudam conforme o clima atual da cidade.

Via `curl`:

```bash
curl https://weather-by-cep-254319067899.us-central1.run.app/weather/01153000   # 200
curl https://weather-by-cep-254319067899.us-central1.run.app/weather/123        # 422 invalid zipcode
curl https://weather-by-cep-254319067899.us-central1.run.app/weather/99999999   # 404 can not find zipcode
```

## Endpoint

```
GET /weather/{cep}
```

| Cenário | Status | Resposta |
|---|---|---|
| Sucesso | `200` | `{"temp_C":28.5,"temp_F":83.3,"temp_K":301.5}` |
| CEP sem 8 dígitos ou com caracteres inválidos (hífen só é aceito no formato `00000-000`) | `422` | `invalid zipcode` |
| CEP com formato válido, mas inexistente | `404` | `can not find zipcode` |

O CEP deve ter 8 dígitos, com ou sem hífen (ex: `01153000` ou `01153-000`). O hífen é removido antes da consulta ao ViaCEP.

Conversões (valores arredondados em 2 casas decimais):

- Fahrenheit: `F = C * 1.8 + 32`
- Kelvin: `K = C + 273`

## Estrutura

```
cmd/server/main.go                        # sobe o servidor (chi) e injeta as dependências
configs/config.go                         # leitura de configuração (.env / variáveis de ambiente) com viper
internal/temperature/temperature.go       # conversão Celsius -> Fahrenheit / Kelvin
internal/infra/viacep/viacep.go           # cliente do ViaCEP (CEP -> cidade)
internal/infra/weatherapi/weatherapi.go   # cliente da WeatherAPI (cidade -> temperatura em Celsius)
internal/infra/web/handler.go             # handler HTTP: valida o CEP e orquestra as chamadas
```

## Configuração

Configurações via variáveis de ambiente ou pelo arquivo `.env` na raiz (variáveis de ambiente têm prioridade sobre o `.env`).

O `.env` não é versionado. Crie o seu a partir do exemplo:

```bash
cp .env.example .env
```

| Variável | Descrição | Padrão |
|---|---|---|
| `PORT` | Porta do servidor web (o Cloud Run define automaticamente) | `8080` |
| `WEATHER_API_KEY` | Chave da WeatherAPI (obrigatória). Crie gratuitamente em [weatherapi.com](https://www.weatherapi.com/signup.aspx) | - |

## Como executar localmente

Pré-requisito: Docker com Docker Compose.

```bash
cp .env.example .env   # e preencha WEATHER_API_KEY
docker compose up --build
```

Testando:

```bash
curl http://localhost:8080/weather/01153000   # 200 com as temperaturas
curl http://localhost:8080/weather/01153-000  # 200 (hífen também é aceito)
curl http://localhost:8080/weather/123        # 422 invalid zipcode
curl http://localhost:8080/weather/99999999   # 404 can not find zipcode
```

Para finalizar: `docker compose down`.

## Testes automatizados

```bash
docker compose --profile test run --rm --build test
```

Ou, com Go instalado: `go test ./... -v`.

Os testes não dependem de rede nem da chave da WeatherAPI: o ViaCEP e a WeatherAPI são simulados com `httptest`.

- `internal/temperature`: conversões de Celsius para Fahrenheit e Kelvin.
- `internal/infra/web`: requisições ao endpoint nos cenários de sucesso (200), CEP inválido (422) e CEP não encontrado (404).
