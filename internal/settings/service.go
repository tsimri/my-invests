package settings

import (
	"database/sql"
	"errors"
	"fmt"
)

var ErrUnsupportedLanguage = errors.New("unsupported_language")

var supportedLanguages = map[string]bool{"pl": true, "en": true}

const languageKey = "language"

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// Language returns an empty string when the user has not chosen one yet,
// so the frontend can fall back to the system language.
func (s *Service) Language() (string, error) {
	var lang string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, languageKey).Scan(&lang)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read language: %w", err)
	}
	return lang, nil
}

func (s *Service) SetLanguage(lang string) error {
	if !supportedLanguages[lang] {
		return ErrUnsupportedLanguage
	}
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value`,
		languageKey, lang,
	)
	if err != nil {
		return fmt.Errorf("save language: %w", err)
	}
	return nil
}
