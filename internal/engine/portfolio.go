package engine

import (
	"time"

	"github.com/delpechtitouan/gobacktest/internal/model"
)

// Portfolio suit le cash, les actions détenues et l'historique des transactions.
type Portfolio struct {
	Cash     float64
	Shares   float64
	FeeRate  float64 // Ex: 0.001 pour 0,1 % de frais de courtage
	Slippage float64 // Ex: 0.0005 pour 0,05 % d'écart de prix à l'exécution
	Trades   []model.Trade
}

func NewPortfolio(initialCapital, feeRate, slippage float64) *Portfolio {
	return &Portfolio{
		Cash:     initialCapital,
		FeeRate:  feeRate,
		Slippage: slippage,
	}
}

// ExecuteBuy achète des actions avec le budget spécifié (ou tout le cash si orderAmount <= 0).
func (p *Portfolio) ExecuteBuy(date time.Time, openPrice, orderAmount float64) {
	if p.Cash <= 0 || openPrice <= 0 {
		return
	}

	budget := p.Cash
	if orderAmount > 0 && orderAmount < budget {
		budget = orderAmount
	}

	// Le slippage joue toujours en défaveur de l'acheteur (prix légèrement plus élevé).
	execPrice := openPrice * (1 + p.Slippage)

	// On veut : coûtDesActions + frais = budget, avec frais = coûtDesActions * FeeRate.
	// Donc coûtDesActions * (1 + FeeRate) = budget.
	costOfShares := budget / (1 + p.FeeRate)
	fee := budget - costOfShares
	quantity := costOfShares / execPrice

	if budget == p.Cash {
		// Évite les résidus d'arrondi flottant comme -0.000000000001
		p.Cash = 0
	} else {
		p.Cash -= budget
	}
	p.Shares += quantity

	p.Trades = append(p.Trades, model.Trade{
		Date:     date,
		Side:     model.SideBuy,
		Quantity: quantity,
		Price:    execPrice,
		Fee:      fee,
	})
}

// ExecuteSell vend l'intégralité des actions détenues.
func (p *Portfolio) ExecuteSell(date time.Time, openPrice float64) {
	if p.Shares <= 0 || openPrice <= 0 {
		return
	}

	// Le slippage joue toujours en défaveur du vendeur (prix légèrement plus bas).
	execPrice := openPrice * (1 - p.Slippage)

	grossProceeds := p.Shares * execPrice
	fee := grossProceeds * p.FeeRate
	netProceeds := grossProceeds - fee
	soldQuantity := p.Shares

	p.Cash += netProceeds
	p.Shares = 0

	p.Trades = append(p.Trades, model.Trade{
		Date:     date,
		Side:     model.SideSell,
		Quantity: soldQuantity,
		Price:    execPrice,
		Fee:      fee,
	})
}

// Equity renvoie la valeur totale du portefeuille à un prix donné (Cash + Actions).
func (p *Portfolio) Equity(closePrice float64) float64 {
	return p.Cash + p.Shares*closePrice
}