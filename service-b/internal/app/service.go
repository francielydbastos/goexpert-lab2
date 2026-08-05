package app

import (
	"context"
	"math"
	"regexp"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

var cepPattern = regexp.MustCompile(`^\d{8}$`)

var tracer = otel.Tracer("service-b")

type Location struct {
	City      string
	Latitude  float64
	Longitude float64
}

type WeatherResult struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type ZipcodeLookup interface {
	Lookup(ctx context.Context, cep string) (Location, error)
}

type WeatherLookup interface {
	TemperatureC(ctx context.Context, location Location) (float64, error)
}

type Service struct {
	zipLookup     ZipcodeLookup
	weatherLookup WeatherLookup
}

func NewService(zipLookup ZipcodeLookup, weatherLookup WeatherLookup) *Service {
	return &Service{zipLookup: zipLookup, weatherLookup: weatherLookup}
}

func (s *Service) GetWeatherByCEP(ctx context.Context, cep string) (WeatherResult, error) {
	if !cepPattern.MatchString(cep) {
		return WeatherResult{}, ErrInvalidZipcode
	}

	ctx, locSpan := tracer.Start(ctx, "lookup-zipcode")
	locSpan.SetAttributes(attribute.String("cep", cep))
	location, err := s.zipLookup.Lookup(ctx, cep)
	if err != nil {
		locSpan.RecordError(err)
		locSpan.SetStatus(codes.Error, err.Error())
		locSpan.End()
		return WeatherResult{}, err
	}
	locSpan.SetAttributes(attribute.String("city", location.City))
	locSpan.SetStatus(codes.Ok, "")
	locSpan.End()

	ctx, tempSpan := tracer.Start(ctx, "lookup-temperature")
	tempSpan.SetAttributes(attribute.String("city", location.City))
	tempC, err := s.weatherLookup.TemperatureC(ctx, location)
	if err != nil {
		tempSpan.RecordError(err)
		tempSpan.SetStatus(codes.Error, err.Error())
		tempSpan.End()
		return WeatherResult{}, err
	}
	tempSpan.SetAttributes(attribute.Float64("temp_c", tempC))
	tempSpan.SetStatus(codes.Ok, "")
	tempSpan.End()

	tempC = round2(tempC)
	return WeatherResult{
		City:  location.City,
		TempC: tempC,
		TempF: round2(tempC*1.8 + 32),
		TempK: round2(tempC + 273),
	}, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
