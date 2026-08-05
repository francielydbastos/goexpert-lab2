package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"service-a/internal/handler"
	"service-a/internal/telemetry"
)

func main() {
	port := envOrDefault("PORT", "8080")
	serviceBURL := envOrDefault("SERVICE_B_URL", "http://service-b:8081")
	collectorAddr := envOrDefault("OTEL_COLLECTOR_ADDR", "otel-collector:4317")
	serviceName := envOrDefault("OTEL_SERVICE_NAME", "service-a")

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

	h := handler.New(serviceBURL)

	mux := http.NewServeMux()
	mux.Handle("/", otelhttp.NewHandler(h, "service-a.handle"))

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("service-a listening on :%s", port)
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
