package storage

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/model"
)

// FetchStooq télécharge l'historique journalier CSV d'un actif depuis Stooq (ex: "spy.us", "aapl.us").
func FetchStooq(stooqSymbol string) ([]model.Candle, error) {
	cleanSymbol := strings.ToLower(strings.TrimSpace(stooqSymbol))
	if cleanSymbol == "" {
		return nil, fmt.Errorf("le symbole Stooq ne peut pas être vide")
	}

	endpoint := fmt.Sprintf("https://stooq.com/q/d/l/?s=%s&i=d", url.QueryEscape(cleanSymbol))

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("création requête HTTP : %w", err)
	}
	req.Header.Set("User-Agent", "gobacktest/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("téléchargement depuis Stooq : %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("réponse HTTP inattendue de Stooq : %s", resp.Status)
	}

	candles, err := ParseCSV(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("analyse des données Stooq pour %q : %w", cleanSymbol, err)
	}
	if len(candles) == 0 {
		return nil, fmt.Errorf("aucune bougie renvoyée par Stooq pour %q (vérifie le ticker, ex: spy.us)", cleanSymbol)
	}

	return candles, nil
}