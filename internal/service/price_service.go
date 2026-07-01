package service

import (
	"fmt"
	"math/rand"
	"strconv"
)

type PriceService struct{}

func NewPriceService() *PriceService {
	return &PriceService{}
}

func (s *PriceService) GetCurrentPrice(symbol string) (float64, error) {
	basePrice := 100.0

	switch symbol {
	case "RELIANCE":
		basePrice = 2800.0
	case "TCS":
		basePrice = 4100.0
	case "INFY":
		basePrice = 1600.0
	}

	change := (rand.Float64() * 10) - 5.0
	price := basePrice + change

	formattedPrice, _ := strconv.ParseFloat(fmt.Sprintf("%.4f", price), 64)

	return formattedPrice, nil
}
