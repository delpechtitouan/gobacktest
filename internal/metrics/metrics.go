package metrics

import (
	"math"

	"github.com/delpechtitouan/gobacktest/internal/engine"
	"github.com/delpechtitouan/gobacktest/internal/model"
)

const (
	tradingDaysPerYear = 252.0  // Nombre moyen de jours d'ouverture de la bourse par an
	calendarDaysPerYear = 365.25 // Moyenne incluant les années bissextiles
)

// Report regroupe tous les indicateurs de performance d'une simulation.
type Report struct {
	StrategyName    string  `json:"strategyName"`
	InitialCapital  float64 `json:"initialCapital"`
	FinalEquity     float64 `json:"finalEquity"`
	TotalReturnPct  float64 `json:"totalReturnPct"`
	CAGRPct         float64 `json:"cagrPct"`
	MaxDrawdownPct  float64 `json:"maxDrawdownPct"`
	MaxDrawdownDays int     `json:"maxDrawdownDays"`
	VolatilityPct   float64 `json:"volatilityPct"`
	SharpeRatio     float64 `json:"sharpeRatio"`
	TotalTrades     int     `json:"totalTrades"`
	ClosedTrades    int     `json:"closedTrades"`
	WinRatePct      float64 `json:"winRatePct"`
	TotalFees       float64 `json:"totalFees"`
}

// Calculate analyse un engine.Result et renvoie le rapport statistique complet.
// riskFreeRate est le taux sans risque annuel sous forme décimale (ex: 0.02 pour 2 %).
func Calculate(res engine.Result, riskFreeRate float64) Report {
	report := Report{
		StrategyName:   res.StrategyName,
		InitialCapital: res.InitialCapital,
		FinalEquity:    res.FinalEquity,
		TotalTrades:    len(res.Trades),
	}

	if res.InitialCapital > 0 {
		report.TotalReturnPct = ((res.FinalEquity - res.InitialCapital) / res.InitialCapital) * 100
	}

	report.CAGRPct = calculateCAGR(res.EquityCurve, res.InitialCapital, res.FinalEquity)
	report.MaxDrawdownPct, report.MaxDrawdownDays = calculateMaxDrawdown(res.EquityCurve)
	report.VolatilityPct, report.SharpeRatio = calculateRiskMetrics(res.EquityCurve, riskFreeRate)
	report.ClosedTrades, report.WinRatePct, report.TotalFees = calculateTradeStats(res.Trades)

	return report
}

// calculateCAGR calcule le rendement annualisé composé en pourcentage.
func calculateCAGR(curve []model.EquityPoint, initialCapital, finalEquity float64) float64 {
	if len(curve) < 2 || initialCapital <= 0 {
		return 0
	}
	if finalEquity <= 0 {
		return -100
	}

	firstDate := curve[0].Date
	lastDate := curve[len(curve)-1].Date
	days := lastDate.Sub(firstDate).Hours() / 24.0
	if days <= 0 {
		return 0
	}

	years := days / calendarDaysPerYear
	cagr := math.Pow(finalEquity/initialCapital, 1.0/years) - 1.0
	return sanitizeFloat(cagr * 100)
}

// calculateMaxDrawdown renvoie la pire chute depuis un sommet (en %, nombre négatif ou 0)
// ainsi que le nombre maximal de jours de bourse passés sous un ancien sommet.
func calculateMaxDrawdown(curve []model.EquityPoint) (float64, int) {
	if len(curve) == 0 {
		return 0, 0
	}

	peak := curve[0].Equity
	maxDrawdown := 0.0
	currentUnderwaterDays := 0
	maxUnderwaterDays := 0

	for _, point := range curve {
		if point.Equity >= peak {
			peak = point.Equity
			currentUnderwaterDays = 0
			continue
		}

		currentUnderwaterDays++
		if currentUnderwaterDays > maxUnderwaterDays {
			maxUnderwaterDays = currentUnderwaterDays
		}

		if peak > 0 {
			drawdown := ((point.Equity - peak) / peak) * 100
			if drawdown < maxDrawdown {
				maxDrawdown = drawdown
			}
		}
	}

	return maxDrawdown, maxUnderwaterDays
}

// calculateRiskMetrics renvoie la volatilité annualisée (en %) et le Ratio de Sharpe annualisé.
func calculateRiskMetrics(curve []model.EquityPoint, riskFreeRate float64) (float64, float64) {
	if len(curve) < 3 {
		return 0, 0
	}

	// 1. Calculer les rendements quotidiens : (Equity[i] - Equity[i-1]) / Equity[i-1]
	dailyReturns := make([]float64, 0, len(curve)-1)
	for i := 1; i < len(curve); i++ {
		prev := curve[i-1].Equity
		if prev <= 0 {
			continue
		}
		r := (curve[i].Equity - prev) / prev
		dailyReturns = append(dailyReturns, r)
	}

	if len(dailyReturns) < 2 {
		return 0, 0
	}

	// 2. Moyenne des rendements journaliers
	var sum float64
	for _, r := range dailyReturns {
		sum += r
	}
	mean := sum / float64(len(dailyReturns))

	// 3. Écart-type échantillonnal (division par N - 1)
	var varianceSum float64
	for _, r := range dailyReturns {
		diff := r - mean
		varianceSum += diff * diff
	}
	dailyStdDev := math.Sqrt(varianceSum / float64(len(dailyReturns)-1))
	if dailyStdDev == 0 {
		return 0, 0
	}

	annualizedVolPct := dailyStdDev * math.Sqrt(tradingDaysPerYear) * 100

	// 4. Ratio de Sharpe : rendement excédentaire moyen / volatilité, annualisé par sqrt(252)
	dailyRiskFree := riskFreeRate / tradingDaysPerYear
	sharpe := ((mean - dailyRiskFree) / dailyStdDev) * math.Sqrt(tradingDaysPerYear)

	return sanitizeFloat(annualizedVolPct), sanitizeFloat(sharpe)
}

// calculateTradeStats calcule le nombre d'allers-retours clôturés, le Win Rate (%) et le total des frais.
func calculateTradeStats(trades []model.Trade) (int, float64, float64) {
	var (
		totalFees     float64
		openQty       float64
		totalBuyCost  float64
		closedTrades  int
		winningTrades int
	)

	for _, t := range trades {
		totalFees += t.Fee

		switch t.Side {
		case model.SideBuy:
			openQty += t.Quantity
			totalBuyCost += t.Quantity*t.Price + t.Fee
		case model.SideSell:
			if openQty <= 0 {
				continue
			}
			// Coût d'achat proportionnel aux actions vendues (gère aussi bien le all-in que le DCA)
			avgCostPerShare := totalBuyCost / openQty
			costBasis := avgCostPerShare * t.Quantity
			netProceeds := t.Quantity*t.Price - t.Fee

			closedTrades++
			if netProceeds > costBasis {
				winningTrades++
			}

			openQty -= t.Quantity
			totalBuyCost -= costBasis
			if openQty <= 1e-9 {
				openQty = 0
				totalBuyCost = 0
			}
		}
	}

	if closedTrades == 0 {
		return 0, 0, totalFees
	}

	winRatePct := (float64(winningTrades) / float64(closedTrades)) * 100
	return closedTrades, winRatePct, totalFees
}

// sanitizeFloat remplace NaN ou +Inf/-Inf par 0 afin de ne jamais casser l'affichage ni le JSON.
func sanitizeFloat(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}