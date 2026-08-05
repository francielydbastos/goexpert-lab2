package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"service-b/internal/app"
)

type OpenMeteoClient struct {
	client  *http.Client
	baseURL string
}

func NewOpenMeteoClient(client *http.Client, baseURL string) *OpenMeteoClient {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	baseURL = strings.TrimRight(baseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.open-meteo.com"
	}
	return &OpenMeteoClient{client: client, baseURL: baseURL}
}

type openMeteoResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
	} `json:"current"`
	Error *string `json:"error"`
}

func (c *OpenMeteoClient) TemperatureC(ctx context.Context, location app.Location) (float64, error) {
	endpoint := fmt.Sprintf(
		"%s/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m&timezone=auto&forecast_days=1",
		c.baseURL, location.Latitude, location.Longitude,
	)
	log.Printf("[OpenMeteo] querying lat=%f lng=%f", location.Latitude, location.Longitude)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, app.ErrWeatherNotFound
	}

	var data openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return 0, err
	}
	if data.Error != nil {
		return 0, app.ErrWeatherNotFound
	}

	log.Printf("[OpenMeteo] success: temp=%.2f°C", data.Current.Temperature)
	return data.Current.Temperature, nil
}
