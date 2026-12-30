package weather

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kaykyfreitas/goexpert-cloud-run/internal/cep"
	"github.com/kaykyfreitas/goexpert-cloud-run/internal/temperature"
)

type Handler struct {
	locations LocationFinder
	weather   WeatherFinder
}

type weatherResponse struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func NewHandler(locations LocationFinder, weather WeatherFinder) *Handler {
	return &Handler{
		locations: locations,
		weather:   weather,
	}
}

func NewMux(handler *Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /{cep}", handler)
	return mux
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	zipcode := r.PathValue("cep")
	if !cep.Valid(zipcode) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	city, err := h.locations.FindCity(r.Context(), zipcode)
	if err != nil {
		if errors.Is(err, ErrZipcodeNotFound) {
			http.Error(w, "can not find zipcode", http.StatusNotFound)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	tempC, err := h.weather.CurrentTempC(r.Context(), city)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	converted := temperature.FromCelsius(tempC)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(weatherResponse{
		TempC: converted.Celsius,
		TempF: converted.Fahrenheit,
		TempK: converted.Kelvin,
	})
}
