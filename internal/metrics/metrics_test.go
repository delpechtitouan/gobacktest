package metrics

import (
	"math"
	"testing"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/engine"
	"github.com/delpechtitouan/gobacktest/internal/model"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-6
}

func makeCurve(values ...float64) []model.EquityPoint {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	curve := make([]model.EquityPoint, len(values))
	for i, v := range values {
		curve[i] = model.EquityPoint{
			Date:   start.AddDate(0, 0, i),
			Equity: v,
		}
	}
	return curve
}

func TestCalculateMaxDrawdown(t *testing.T) {
	tests := []struct {
		name     string
		values   []float64
		wantDD   float64
		wantDays int
	}{
		{
			name:     "courbe plate sans chute",
			values:   []float64{1000, 1000, 1000},
			wantDD:   0,
			wantDays: 0,
		},
		{
			name:     "hausse continue sans chute",
			values:   []float64{1000, 1100, 1200, 1500},
			wantDD:   0,
			wantDays: 0,
		},
		{
			name:     "krach exact de -50 pourcent",
			values:   []float64{1000, 1200, 900, 600, 800, 1300},
			wantDD:   -50.0, // Chute de 1200 à 600 = -50 %
			wantDays: 3,     // 3 jours sous 1200 (900, 600, 800) avant de remonter à 1300
		},
		{
			name:     "deux chutes successives, la seconde est pire",
			values:   []float64{100, 80, 100, 100, 70, 60},
			wantDD:   -40.0, // Chute de 100 à 60 = -40 %
			wantDays: 2,     // 2 jours sous 100 (70, 60)
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotDD, gotDays := calculateMaxDrawdown(makeCurve(tc.values...))
			if !almostEqual(gotDD, tc.wantDD) {
				t.Errorf("MaxDrawdown attendu %.2f%%, obtenu %.6f%%", tc.wantDD, gotDD)
			}
			if gotDays != tc.wantDays {
				t.Errorf("MaxDrawdownDays attendu %d, obtenu %d", tc.wantDays, gotDays)
			}
		})
	}
}

func TestCalculate_CAGR(t *testing.T) {
	// Du 2021-01-01 au 2025-01-01 = 1461 jours = exactement 4.00 années (4 * 365.25).
	// Si 1000 devient 16000 en 4 ans (x2 chaque année), le CAGR vaut exactement 100 %.
	res := engine.Result{
		StrategyName:   "Test CAGR",
		InitialCapital: 1000,
		FinalEquity:    16000,
		EquityCurve: []model.EquityPoint{
			{Date: time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC), Equity: 1000},
			{Date: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), Equity: 16000},
		},
	}

	report := Calculate(res, 0.02)

	if !almostEqual(report.TotalReturnPct, 1500.0) {
		t.Errorf("TotalReturnPct attendu 1500.00%%, obtenu %.6f%%", report.TotalReturnPct)
	}
	if !almostEqual(report.CAGRPct, 100.0) {
		t.Errorf("CAGRPct attendu 100.00%%, obtenu %.6f%%", report.CAGRPct)
	}
}

func TestCalculate_FlatCurveNoNaN(t *testing.T) {
	res := engine.Result{
		StrategyName:   "Plate",
		InitialCapital: 10000,
		FinalEquity:    10000,
		EquityCurve:    makeCurve(10000, 10000, 10000, 10000),
	}

	report := Calculate(res, 0.02)

	if math.IsNaN(report.SharpeRatio) || math.IsInf(report.SharpeRatio, 0) {
		t.Fatalf("SharpeRatio ne doit jamais être NaN ou Inf, obtenu %v", report.SharpeRatio)
	}
	if report.VolatilityPct != 0 {
		t.Errorf("VolatilityPct attendue 0, obtenue %.6f", report.VolatilityPct)
	}
	if report.SharpeRatio != 0 {
		t.Errorf("SharpeRatio attendu 0, obtenu %.6f", report.SharpeRatio)
	}
}

func TestCalculate_TradeStats(t *testing.T) {
	// Trade 1 (gagnant) : achat 10 actions à 100 (frais 1 -> coût 1001), vente à 120 (frais 1 -> net 1199)
	// Trade 2 (perdant) : achat 10 actions à 100 (frais 1 -> coût 1001), vente à 90  (frais 1 -> net 899)
	// Résultat attendu : 2 trades clôturés, 50 % de Win Rate, 4.00 € de frais totaux
	res := engine.Result{
		StrategyName:   "Trades",
		InitialCapital: 10000,
		FinalEquity:    10096,
		EquityCurve:    makeCurve(10000, 10198, 10096),
		Trades: []model.Trade{
			{Side: model.SideBuy, Quantity: 10, Price: 100, Fee: 1},
			{Side: model.SideSell, Quantity: 10, Price: 120, Fee: 1},
			{Side: model.SideBuy, Quantity: 10, Price: 100, Fee: 1},
			{Side: model.SideSell, Quantity: 10, Price: 90, Fee: 1},
		},
	}

	report := Calculate(res, 0)

	if report.TotalTrades != 4 {
		t.Errorf("TotalTrades attendu 4, obtenu %d", report.TotalTrades)
	}
	if report.ClosedTrades != 2 {
		t.Errorf("ClosedTrades attendu 2, obtenu %d", report.ClosedTrades)
	}
	if !almostEqual(report.WinRatePct, 50.0) {
		t.Errorf("WinRatePct attendu 50.00%%, obtenu %.2f%%", report.WinRatePct)
	}
	if !almostEqual(report.TotalFees, 4.0) {
		t.Errorf("TotalFees attendu 4.00, obtenu %.2f", report.TotalFees)
	}
}