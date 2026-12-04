package backup

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ExportResult struct {
	Path   string `json:"path"`
	Counts Counts `json:"counts"`
}

type RestoreResult struct {
	Counts Counts `json:"counts"`
	// SafetyCopyPath holds the data as it was before the restore.
	SafetyCopyPath string `json:"safetyCopyPath"`
}

type Service struct {
	db *sql.DB
	// dataDir receives the automatic copy taken before a restore.
	dataDir string
}

func NewService(db *sql.DB, dataDir string) *Service {
	return &Service{db: db, dataDir: dataDir}
}

// ExportBackup returns an empty path when the user cancels the dialog.
func (s *Service) ExportBackup() (ExportResult, error) {
	path, err := application.Get().Dialog.SaveFile().
		SetFilename("my-invests-backup-"+time.Now().Format("2006-01-02")+".json").
		AddFilter("JSON", "*.json").
		PromptForSingleSelection()
	if err != nil || path == "" {
		return ExportResult{}, err
	}
	counts, err := s.writeBackupFile(path)
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{Path: path, Counts: counts}, nil
}

// RestoreBackup returns empty counts when the user cancels the dialog.
func (s *Service) RestoreBackup() (RestoreResult, error) {
	path, err := application.Get().Dialog.OpenFile().AddFilter("JSON", "*.json").PromptForSingleSelection()
	if err != nil || path == "" {
		return RestoreResult{}, err
	}
	f, err := os.Open(path)
	if err != nil {
		return RestoreResult{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	safetyCopy := filepath.Join(s.dataDir, "before-restore-"+time.Now().Format("2006-01-02-150405")+".json")
	if _, err := s.writeBackupFile(safetyCopy); err != nil {
		return RestoreResult{}, fmt.Errorf("save copy before restore: %w", err)
	}
	counts, err := Restore(s.db, f)
	if err != nil {
		return RestoreResult{}, err
	}
	return RestoreResult{Counts: counts, SafetyCopyPath: safetyCopy}, nil
}

// ExportOperationsCSV returns an empty path when the user cancels the dialog.
func (s *Service) ExportOperationsCSV(portfolioID int64, suggestedName string) (ExportResult, error) {
	path, err := application.Get().Dialog.SaveFile().
		SetFilename(suggestedName+"-"+time.Now().Format("2006-01-02")+".csv").
		AddFilter("CSV", "*.csv").
		PromptForSingleSelection()
	if err != nil || path == "" {
		return ExportResult{}, err
	}
	f, err := os.Create(path)
	if err != nil {
		return ExportResult{}, fmt.Errorf("create %s: %w", path, err)
	}
	count, err := WriteOperationsCSV(s.db, portfolioID, f)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{Path: path, Counts: Counts{"operations": count}}, nil
}

func (s *Service) writeBackupFile(path string) (Counts, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", path, err)
	}
	counts, err := Write(s.db, f)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return counts, err
}
