package engine

import (
	"fmt"

	"github.com/delpechtitouan/gobacktest/internal/model"
	"github.com/delpechtitouan/gobacktest/internal/strategy"
)

// Config regroupe tous les paramètres financiers d'une simulation.
type Config struct {
	InitialCapital float64
	FeeRate        float64
	Slippage       float64
	OrderAmount    float64 // 0 = investir tout le cash disponible (all-in)
}

// Result contient toutes les données produites par une simulation terminée.
type Result struct {
	StrategyName   string
	InitialCapital float64
	FinalEquity    float64
	Trades         []model.Trade
	EquityCurve    []model.EquityPoint
}

// Engine exécute une stratégie sur un historique de bougies sans biais d'anticipation.
type Engine struct {
	config Config
}

func New(cfg Config) (*Engine, error) {
	if cfg.InitialCapital <= 0 {
		return nil, fmt.Errorf("InitialCapital doit être > 0 (reçu : %.2f)", cfg.InitialCapital)
	}
	if cfg.FeeRate < 0 {
		return nil, fmt.Errorf("FeeRate ne peut pas être négatif (reçu : %.4f)", cfg.FeeRate)
	}
	if cfg.Slippage < 0 {
		return nil, fmt.Errorf("Slippage ne peut pas être négatif (reçu : %.4f)", cfg.Slippage)
	}
	if cfg.OrderAmount < 0 {
		return nil, fmt.Errorf("OrderAmount ne peut pas être négatif (reçu : %.2f)", cfg.OrderAmount)
	}
	return &Engine{config: cfg}, nil
}

// Run rejoue les bougies jour par jour et renvoie l'historique des trades et la courbe d'équité.
func (e *Engine) Run(candles []model.Candle, strat strategy.Strategy) (Result, error) {
	if len(candles) < 2 {
		return Result{}, fmt.Errorf("au moins 2 bougies sont nécessaires pour simuler (reçu : %d)", len(candles))
	}
	if strat == nil {
		return Result{}, fmt.Errorf("la stratégie ne peut pas être nil")
	}

	portfolio := NewPortfolio(e.config.InitialCapital, e.config.FeeRate, e.config.Slippage)

	// On pré-alloue la capacité du slice pour éviter des réallocations mémoire pendant la boucle.
	equityCurve := make([]model.EquityPoint, 0, len(candles))

	pendingSignal := strategy.Hold

	for i, candle := range candles {
		// 1. MATIN (Open du jour i) : exécuter l'ordre décidé la veille au soir
		switch pendingSignal {
		case strategy.Buy:
			portfolio.ExecuteBuy(candle.Date, candle.Open, e.config.OrderAmount)
		case strategy.Sell:
			portfolio.ExecuteSell(candle.Date, candle.Open)
		}
		pendingSignal = strategy.Hold

		// 2. SOIR (Close du jour i) : enregistrer la valeur totale du portefeuille
		equityCurve = append(equityCurve, model.EquityPoint{
			Date:   candle.Date,
			Equity: portfolio.Equity(candle.Close),
		})

		// 3. SOIR (Close du jour i) : demander le signal pour demain matin
		// candles[:i+1] garantit que la stratégie ne voit jamais candles[i+1] ni la suite.
		if i < len(candles)-1 {
			pendingSignal = strat.OnCandle(candles[:i+1], portfolio.Shares)
		}
	}

	return Result{
		StrategyName:   strat.Name(),
		InitialCapital: e.config.InitialCapital,
		FinalEquity:    equityCurve[len(equityCurve)-1].Equity,
		Trades:         portfolio.Trades,
		EquityCurve:    equityCurve,
	}, nil
}