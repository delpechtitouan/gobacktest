package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/delpechtitouan/gobacktest/internal/model"
	_ "modernc.org/sqlite"
)

const createCandlesTableSQL = `
CREATE TABLE IF NOT EXISTS candles (
	symbol TEXT NOT NULL,
	date   TEXT NOT NULL,
	open   REAL NOT NULL,
	high   REAL NOT NULL,
	low    REAL NOT NULL,
	close  REAL NOT NULL,
	volume INTEGER NOT NULL,
	PRIMARY KEY (symbol, date)
);`

// Store gère la persistance locale des bougies dans SQLite.
type Store struct {
	db *sql.DB
}

// NewSQLiteStore ouvre (ou crée) la base SQLite et initialise le schéma.
// Passez ":memory:" comme dsn pour créer une base temporaire en RAM (idéal pour les tests).
func NewSQLiteStore(dsn string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("ouverture de SQLite : %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connexion à SQLite impossible : %w", err)
	}

	if _, err := db.Exec(createCandlesTableSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("création de la table candles : %w", err)
	}

	return &Store{db: db}, nil
}

// Close ferme proprement la connexion à la base de données.
func (s *Store) Close() error {
	return s.db.Close()
}

// SaveCandles enregistre ou met à jour un lot de bougies en une seule transaction SQL.
func (s *Store) SaveCandles(symbol string, candles []model.Candle) error {
	symbol = normalizeSymbol(symbol)
	if symbol == "" {
		return fmt.Errorf("le symbole ne peut pas être vide")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("démarrage transaction : %w", err)
	}
	// Si une erreur survient avant tx.Commit(), Rollback annule tout proprement.
	// Après un Commit réussi, Rollback ne fait rien.
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO candles (symbol, date, open, high, low, close, volume)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("préparation de la requête : %w", err)
	}
	defer stmt.Close()

	for _, c := range candles {
		_, err := stmt.Exec(
			symbol,
			c.Date.Format(dateLayout),
			c.Open,
			c.High,
			c.Low,
			c.Close,
			c.Volume,
		)
		if err != nil {
			return fmt.Errorf("insertion bougie %s : %w", c.Date.Format(dateLayout), err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("validation transaction : %w", err)
	}

	return nil
}

// GetCandles récupère les bougies d'un symbole entre from et to (inclus), triées par date croissante.
func (s *Store) GetCandles(symbol string, from, to time.Time) ([]model.Candle, error) {
	symbol = normalizeSymbol(symbol)

	rows, err := s.db.Query(`
		SELECT date, open, high, low, close, volume
		FROM candles
		WHERE symbol = ? AND date >= ? AND date <= ?
		ORDER BY date ASC
	`, symbol, from.Format(dateLayout), to.Format(dateLayout))
	if err != nil {
		return nil, fmt.Errorf("requête SELECT candles : %w", err)
	}
	defer rows.Close()

	var candles []model.Candle
	for rows.Next() {
		var (
			dateStr string
			c       model.Candle
		)
		if err := rows.Scan(&dateStr, &c.Open, &c.High, &c.Low, &c.Close, &c.Volume); err != nil {
			return nil, fmt.Errorf("lecture d'une ligne SQL : %w", err)
		}

		parsedDate, err := time.Parse(dateLayout, dateStr)
		if err != nil {
			return nil, fmt.Errorf("date SQL invalide %q : %w", dateStr, err)
		}
		c.Date = parsedDate.UTC()

		candles = append(candles, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erreur d'itération SQL : %w", err)
	}

	return candles, nil
}

func normalizeSymbol(symbol string) string {
	return strings.ToUpper(strings.TrimSpace(symbol))
}