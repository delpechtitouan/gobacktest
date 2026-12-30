package storage

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/model"
)

// Structures correspondant au JSON renvoyé par l'API Chart v8 de Yahoo Finance.
// On utilise des pointeurs (*float64, *int64) car Yahoo renvoie parfois "null" sur une séance incomplète.
type yahooChartResponse struct {
	Chart struct {
		Result []struct {
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open   []*float64 `json:"open"`
					High   []*float64 `json:"high"`
					Low    []*float64 `json:"low"`
					Close  []*float64 `json:"close"`
					Volume []*int64   `json:"volume"`
				} `json:"quote"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

// FetchYahoo télécharge l'historique journalier OHLCV depuis Yahoo Finance.
// Exemples de symboles : "SPY", "AAPL", "CW8.PA", "BTC-USD".
// Exemples de rangeStr : "1y", "5y", "10y", "max".
func FetchYahoo(symbol, rangeStr string) ([]model.Candle, error) {
	cleanSymbol := strings.ToUpper(strings.TrimSpace(symbol))
	if cleanSymbol == "" {
		return nil, fmt.Errorf("le symbole ne peut pas être vide")
	}
	if rangeStr == "" {
		rangeStr = "10y"
	}

	endpoint := fmt.Sprintf(
		"https://query1.finance.yahoo.com/v8/finance/chart/%s?range=%s&interval=1d",
		url.PathEscape(cleanSymbol),
		url.QueryEscape(rangeStr),
	)

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("création requête HTTP : %w", err)
	}
	// Yahoo Finance attend un User-Agent standard de navigateur.
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("téléchargement depuis Yahoo Finance : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("réponse HTTP inattendue de Yahoo Finance : %s", resp.Status)
	}

	var parsed yahooChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("décodage JSON Yahoo Finance : %w", err)
	}

	if parsed.Chart.Error != nil {
		return nil, fmt.Errorf("erreur Yahoo Finance (%s) : %s", parsed.Chart.Error.Code, parsed.Chart.Error.Description)
	}
	if len(parsed.Chart.Result) == 0 || len(parsed.Chart.Result[0].Indicators.Quote) == 0 {
		return nil, fmt.Errorf("aucune donnée trouvée sur Yahoo Finance pour %q", cleanSymbol)
	}

	res := parsed.Chart.Result[0]
	quote := res.Indicators.Quote[0]
	n := len(res.Timestamp)

	candles := make([]model.Candle, 0, n)
	for i := 0; i < n; i++ {
		if i >= len(quote.Open) || i >= len(quote.High) || i >= len(quote.Low) || i >= len(quote.Close) {
			break
		}
		// Ignorer les jours où Yahoo renvoie null pour un prix
		if quote.Open[i] == nil || quote.High[i] == nil || quote.Low[i] == nil || quote.Close[i] == nil {
			continue
		}

		var vol int64
		if i < len(quote.Volume) && quote.Volume[i] != nil {
			vol = *quote.Volume[i]
		}

		ts := time.Unix(res.Timestamp[i], 0).UTC()
		day := time.Date(ts.Year(), ts.Month(), ts.Day(), 0, 0, 0, 0, time.UTC)

		candles = append(candles, model.Candle{
			Date:   day,
			Open:   *quote.Open[i],
			High:   *quote.High[i],
			Low:    *quote.Low[i],
			Close:  *quote.Close[i],
			Volume: vol,
		})
	}

	if len(candles) == 0 {
		return nil, fmt.Errorf("aucune bougie valide renvoyée pour %q", cleanSymbol)
	}

	slices.SortFunc(candles, compareByDate)
	return candles, nil
}