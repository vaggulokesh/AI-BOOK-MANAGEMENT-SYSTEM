package bookstore

import (
	"fmt"
	"time"
)

type ShippingSpeed string

const (
	SpeedStandard ShippingSpeed = "STANDARD" // 3-5 days
	SpeedExpress  ShippingSpeed = "EXPRESS"  // 1-2 days
	SpeedOvernight ShippingSpeed = "OVERNIGHT" // Next day
)

type ShippingQuote struct {
	Speed           ShippingSpeed `json:"speed"`
	EstimatedDays   int           `json:"estimated_days"`
	Cost            float64       `json:"cost"`
	Carrier         string        `json:"carrier"`
	EstimatedArrival string        `json:"estimated_arrival"`
}

type ShippingService struct{}

func NewShippingService() *ShippingService {
	return &ShippingService{}
}

func (s *ShippingService) CalculateShipping(zipCode string, itemCount int, speed ShippingSpeed) (*ShippingQuote, error) {
	if zipCode == "" {
		return nil, fmt.Errorf("destination zip code is required")
	}

	baseRate := 4.99 + (float64(itemCount) * 1.50)
	var multiplier float64
	var days int
	var carrier string

	switch speed {
	case SpeedStandard:
		multiplier = 1.0
		days = 4
		carrier = "USPS Ground"
	case SpeedExpress:
		multiplier = 1.8
		days = 2
		carrier = "FedEx 2Day"
	case SpeedOvernight:
		multiplier = 3.5
		days = 1
		carrier = "UPS Next Day Air"
	default:
		return nil, fmt.Errorf("unsupported shipping speed: %s", speed)
	}

	finalCost := baseRate * multiplier
	arrivalDate := time.Now().AddDate(0, 0, days).Format("2006-01-02")

	return &ShippingQuote{
		Speed:           speed,
		EstimatedDays:   days,
		Cost:            finalCost,
		Carrier:         carrier,
		EstimatedArrival: arrivalDate,
	}, nil
}