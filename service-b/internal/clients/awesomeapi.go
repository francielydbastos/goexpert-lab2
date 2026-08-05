package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"service-b/internal/app"
)

type AwesomeAPIClient struct {
	client  *http.Client
	baseURL string
}

func NewAwesomeAPIClient(client *http.Client, baseURL string) *AwesomeAPIClient {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	baseURL = strings.TrimRight(baseURL, "/")
	if baseURL == "" {
		baseURL = "https://cep.awesomeapi.com.br"
	}
	return &AwesomeAPIClient{client: client, baseURL: baseURL}
}

type awesomeAPIResponse struct {
	CEP     string `json:"cep"`
	City    string `json:"city"`
	Lat     string `json:"lat"`
	Lng     string `json:"lng"`
	Message string `json:"message"`
}

func (c *AwesomeAPIClient) Lookup(ctx context.Context, cep string) (app.Location, error) {
	endpoint := fmt.Sprintf("%s/json/%s", c.baseURL, url.PathEscape(cep))
	log.Printf("[AwesomeAPI] querying %s", endpoint)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return app.Location{}, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return app.Location{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return app.Location{}, app.ErrZipcodeNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return app.Location{}, app.ErrZipcodeNotFound
	}

	var data awesomeAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return app.Location{}, err
	}

	if data.Message != "" || strings.TrimSpace(data.City) == "" {
		return app.Location{}, app.ErrZipcodeNotFound
	}

	lat, err := strconv.ParseFloat(data.Lat, 64)
	if err != nil {
		return app.Location{}, app.ErrZipcodeNotFound
	}
	lng, err := strconv.ParseFloat(data.Lng, 64)
	if err != nil {
		return app.Location{}, app.ErrZipcodeNotFound
	}

	log.Printf("[AwesomeAPI] success: city=%s lat=%f lng=%f", data.City, lat, lng)
	return app.Location{
		City:      data.City,
		Latitude:  lat,
		Longitude: lng,
	}, nil
}
