package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"service-b/internal/app"
	"service-b/internal/clients"
	"service-b/internal/telemetry"
)

func main() {
	port := envOrDefault("PORT", "8081")
	collectorAddr := envOrDefault("OTEL_COLLECTOR_ADDR", "otel-collector:4317")
	serviceName := envOrDefault("OTEL_SERVICE_NAME", "service-b")
	awesomeAPIBaseURL := envOrDefault("AWESOMEAPI_BASE_URL", "https://cep.awesomeapi.com.br")
	openMeteoBaseURL := envOrDefault("OPENMETEO_BASE_URL", "https://api.open-meteo.com")

	ctx := context.Background()
	shutdown, err := telemetry.Init(ctx, serviceName, collectorAddr)
	if err != nil {
		log.Printf("warning: could not initialize telemetry: %v", err)
	} else {
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := shutdown(shutdownCtx); err != nil {
				log.Printf("error shutting down tracer: %v", err)
			}
		}()
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}

	svc := app.NewService(
		clients.NewAwesomeAPIClient(httpClient, awesomeAPIBaseURL),
		clients.NewOpenMeteoClient(httpClient, openMeteoBaseURL),
	)

	h := app.NewHandler(svc)

	mux := http.NewServeMux()
	mux.Handle("/", otelhttp.NewHandler(h, "service-b.handle"))

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("service-b listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
