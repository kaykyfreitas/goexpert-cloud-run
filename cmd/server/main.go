package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kaykyfreitas/goexpert-cloud-run/configs"
	"github.com/kaykyfreitas/goexpert-cloud-run/internal/weather"
)

func main() {
	cfg := configs.Load()
	if cfg.WeatherAPIKey == "" {
		log.Fatal("WEATHER_API_KEY is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpClient := &http.Client{Timeout: 10 * time.Second}
	handler := weather.NewHandler(
		weather.NewViaCEP(httpClient),
		weather.NewWeatherAPI(cfg.WeatherAPIKey, httpClient),
	)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           weather.NewMux(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on :%s", cfg.Port)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}
