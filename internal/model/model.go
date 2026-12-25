package model

import "time"

// bougie boursière journalière au format OHLCV.
type Candle struct {
	Date   time.Time `json:"date"`
	Open   float64   `json:"open"`
	High   float64   `json:"high"`
	Low    float64   `json:"low"`
	Close  float64   `json:"close"`
	Volume int64     `json:"volume"`
}

// Side représente achat ou vente
type Side string

const (
	SideBuy  Side = "BUY"
	SideSell Side = "SELL"
)

// Trade représente un ordre réellement exécuté par le simulateur de portefeuille
type Trade struct {
	Date     time.Time `json:"date"`
	Side     Side      `json:"side"`
	Quantity float64   `json:"quantity"`
	Price    float64   `json:"price"`
	Fee      float64   `json:"fee"` // frais de transaction
}

// EquityPoint enregistre la valorisation totale du portefeuille à la clôture d'un jour donné.
type EquityPoint struct {
	Date   time.Time `json:"date"`
	Equity float64   `json:"equity"`
}