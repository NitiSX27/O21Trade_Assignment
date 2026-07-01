package models

type StockHolding struct {
	Symbol   string `json:"symbol"`
	Quantity string `json:"quantity"`
	INRValue string `json:"inrValue"`
}

type StatsResponse struct {
	TotalSharesToday map[string]string `json:"totalSharesToday"`
	PortfolioValue   string            `json:"portfolioValue"`
}

type HistoricalINRResponse struct {
	Date          string `json:"date"`
	TotalINRValue string `json:"totalInrValue"`
}
