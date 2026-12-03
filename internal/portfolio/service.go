package portfolio

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Error messages are stable codes; the frontend translates them.
var (
	ErrNameRequired = errors.New("portfolio_name_required")
	ErrNameTaken    = errors.New("portfolio_name_taken")
)

type Portfolio struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List() ([]Portfolio, error) {
	rows, err := s.db.Query(`SELECT id, name FROM portfolios ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("list portfolios: %w", err)
	}
	defer rows.Close()

	portfolios := []Portfolio{}
	for rows.Next() {
		var p Portfolio
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, fmt.Errorf("scan portfolio: %w", err)
		}
		portfolios = append(portfolios, p)
	}
	return portfolios, rows.Err()
}

func (s *Service) Create(name string) (Portfolio, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Portfolio{}, ErrNameRequired
	}

	result, err := s.db.Exec(`INSERT INTO portfolios (name) VALUES (?)`, name)
	if isUniqueViolation(err) {
		return Portfolio{}, ErrNameTaken
	}
	if err != nil {
		return Portfolio{}, fmt.Errorf("create portfolio: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return Portfolio{}, fmt.Errorf("read new portfolio id: %w", err)
	}
	return Portfolio{ID: id, Name: name}, nil
}

func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
