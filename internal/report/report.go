package report

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/engine"
	"github.com/delpechtitouan/gobacktest/internal/metrics"
	"github.com/delpechtitouan/gobacktest/internal/model"
)

//go:embed template.html
var reportTemplateHTML string

// Input regroupe toutes les données nécessaires à la création du rapport HTML.
type Input struct {
	Symbol          string
	StrategyResult  engine.Result
	StrategyReport  metrics.Report
	BenchmarkResult engine.Result
	BenchmarkReport metrics.Report
	FeeRate         float64
	Slippage        float64
}

type tradeView struct {
	Date     string  `json:"date"`
	Side     string  `json:"side"`
	Quantity float64 `json:"quantity"`
	Price    float64 `json:"price"`
	Fee      float64 `json:"fee"`
}

type chartPayload struct {
	Dates            []string       `json:"dates"`
	StrategyEquity   []float64      `json:"strategyEquity"`
	BenchmarkEquity  []float64      `json:"benchmarkEquity"`
	StrategyDrawdown []float64      `json:"strategyDrawdown"`
	StrategyReport   metrics.Report `json:"strategyReport"`
	BenchmarkReport  metrics.Report `json:"benchmarkReport"`
	Trades           []tradeView    `json:"trades"`
}

type templateData struct {
	Symbol       string
	StrategyName string
	StartDate    string
	EndDate      string
	CandleCount  int
	TradeCount   int
	FeeRatePct   float64
	SlippagePct  float64
	GeneratedAt  string
	DataJSON     template.JS
}

// GenerateHTML crée un fichier HTML autonome contenant les courbes et métriques du backtest.
func GenerateHTML(outPath string, in Input) error {
	curve := in.StrategyResult.EquityCurve
	if len(curve) == 0 {
		return fmt.Errorf("impossible de générer un rapport : courbe d'équité vide")
	}

	dates := make([]string, len(curve))
	stratEquity := make([]float64, len(curve))
	for i, pt := range curve {
		dates[i] = pt.Date.Format("2006-01-02")
		stratEquity[i] = pt.Equity
	}

	benchEquity := make([]float64, len(in.BenchmarkResult.EquityCurve))
	for i, pt := range in.BenchmarkResult.EquityCurve {
		benchEquity[i] = pt.Equity
	}

	trades := make([]tradeView, len(in.StrategyResult.Trades))
	for i, t := range in.StrategyResult.Trades {
		trades[i] = tradeView{
			Date:     t.Date.Format("2006-01-02"),
			Side:     string(t.Side),
			Quantity: t.Quantity,
			Price:    t.Price,
			Fee:      t.Fee,
		}
	}

	payload := chartPayload{
		Dates:            dates,
		StrategyEquity:   stratEquity,
		BenchmarkEquity:  benchEquity,
		StrategyDrawdown: buildDrawdownSeries(curve),
		StrategyReport:   in.StrategyReport,
		BenchmarkReport:  in.BenchmarkReport,
		Trades:           trades,
	}

	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("sérialisation JSON du rapport : %w", err)
	}

	tmpl, err := template.New("report").Parse(reportTemplateHTML)
	if err != nil {
		return fmt.Errorf("analyse du template HTML : %w", err)
	}

	data := templateData{
		Symbol:       in.Symbol,
		StrategyName: in.StrategyReport.StrategyName,
		StartDate:    dates[0],
		EndDate:      dates[len(dates)-1],
		CandleCount:  len(curve),
		TradeCount:   len(trades),
		FeeRatePct:   in.FeeRate * 100,
		SlippagePct:  in.Slippage * 100,
		GeneratedAt:  time.Now().Format("2006-01-02 15:04"),
		DataJSON:     template.JS(rawJSON),
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Errorf("rendu du template HTML : %w", err)
	}

	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("écriture du fichier %q : %w", outPath, err)
	}

	return nil
}

// buildDrawdownSeries calcule le pourcentage de drawdown pour chaque journée afin de tracer le graphique rouge.
func buildDrawdownSeries(curve []model.EquityPoint) []float64 {
	series := make([]float64, len(curve))
	peak := curve[0].Equity

	for i, pt := range curve {
		if pt.Equity > peak {
			peak = pt.Equity
		}
		if peak > 0 {
			series[i] = ((pt.Equity - peak) / peak) * 100
		}
	}
	return series
}