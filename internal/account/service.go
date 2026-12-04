package account

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"my-invests/internal/storage"
)

var (
	ErrNameRequired = errors.New("account_name_required")
	ErrNameTaken    = errors.New("account_name_taken")
	ErrInvalidKind  = errors.New("account_kind_invalid")
)

// Kind is the tax wrapper of an account, which later decides how its results are taxed.
type Kind string

const (
	KindRegular Kind = "regular"
	KindIKE     Kind = "ike"
	KindIKZE    Kind = "ikze"
	KindOther   Kind = "other"
)

func (k Kind) Valid() bool {
	switch k {
	case KindRegular, KindIKE, KindIKZE, KindOther:
		return true
	}
	return false
}

type Account struct {
	ID          int64  `json:"id"`
	PortfolioID int64  `json:"portfolioId"`
	Name        string `json:"name"`
	Kind        Kind   `json:"kind"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(portfolioID int64) ([]Account, error) {
	rows, err := s.db.Query(
		`SELECT id, portfolio_id, name, kind FROM accounts WHERE portfolio_id = ? ORDER BY name COLLATE NOCASE`,
		portfolioID,
	)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()

	accounts := []Account{}
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.PortfolioID, &a.Name, &a.Kind); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (s *Service) Create(portfolioID int64, name string, kind Kind) (Account, error) {
	return Insert(s.db, portfolioID, name, kind)
}

// Execer is satisfied by both *sql.DB and *sql.Tx, so importers can create accounts inside their transaction.
type Execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func Insert(db Execer, portfolioID int64, name string, kind Kind) (Account, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Account{}, ErrNameRequired
	}
	if !kind.Valid() {
		return Account{}, ErrInvalidKind
	}

	result, err := db.Exec(`INSERT INTO accounts (portfolio_id, name, kind) VALUES (?, ?, ?)`, portfolioID, name, kind)
	if storage.IsUniqueViolation(err) {
		return Account{}, ErrNameTaken
	}
	if err != nil {
		return Account{}, fmt.Errorf("create account: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Account{}, fmt.Errorf("read new account id: %w", err)
	}
	return Account{ID: id, PortfolioID: portfolioID, Name: name, Kind: kind}, nil
}
