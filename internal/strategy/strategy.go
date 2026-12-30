package strategy

import "github.com/delpechtitouan/gobacktest/internal/model"

// Signal représente la décision prise par une stratégie à la clôture d'une journée.
type Signal int

const (
	Hold Signal = iota
	Buy
	Sell
)

// String permet d'afficher "HOLD", "BUY" ou "SELL" au lieu de 0, 1 ou 2 dans les logs.
func (s Signal) String() string {
	switch s {
	case Buy:
		return "BUY"
	case Sell:
		return "SELL"
	default:
		return "HOLD"
	}
}

// Strategy est le contrat que toute stratégie de trading doit respecter.
type Strategy interface {
	Name() string
	// OnCandle reçoit uniquement l'historique passé jusqu'au jour courant inclus,
	// ainsi que le nombre d'actions actuellement détenues en portefeuille.
	OnCandle(history []model.Candle, position float64) Signal
}