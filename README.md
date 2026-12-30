# Clima por CEP

Sistema em Go que recebe um CEP, identifica a cidade no ViaCEP e devolve a temperatura atual em Celsius, Fahrenheit e Kelvin.

## Cloud Run

A API está publicada em:

https://goexpert-cloud-run-378890443550.us-central1.run.app

```bash
curl -sS https://goexpert-cloud-run-378890443550.us-central1.run.app/01001000
curl -sS https://goexpert-cloud-run-378890443550.us-central1.run.app/123
curl -sS https://goexpert-cloud-run-378890443550.us-central1.run.app/00000000
```

## Executar localmente com Docker

É necessário Docker, Docker Compose e uma chave da [WeatherAPI](https://www.weatherapi.com/).

```bash
cp .env.example .env
```

Preencha `WEATHER_API_KEY` no `.env` e suba o ambiente:

```bash
docker compose up --build
```

A API fica em `http://localhost:8080`.

## Consultar o clima

Envie um `GET` com o CEP de 8 dígitos:

```bash
curl -sS http://localhost:8080/01001000
```

Resposta de sucesso (`200`):

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

CEP inválido (`422`):

```bash
curl -sS http://localhost:8080/123
```

```
invalid zipcode
```

CEP com formato correto, mas inexistente (`404`):

```bash
curl -sS http://localhost:8080/00000000
```

```
can not find zipcode
```

## Testes

```bash
go test ./...
```

## Deploy no Cloud Run

Com o [Google Cloud CLI](https://cloud.google.com/sdk/docs/install) autenticado e o projeto GCP selecionado:

```bash
gcloud run deploy goexpert-cloud-run \
  --source . \
  --region us-central1 \
  --allow-unauthenticated \
  --min-instances 0 \
  --max-instances 1 \
  --memory 256Mi \
  --cpu 1 \
  --cpu-throttling \
  --set-env-vars WEATHER_API_KEY=sua_chave
```

O Cloud Run injeta a variável `PORT`. Essas flags mantêm o serviço no free tier: escala a zero, no máximo uma instância e CPU só durante a requisição.
