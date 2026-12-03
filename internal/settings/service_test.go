package settings

import (
	"errors"
	"path/filepath"
	"testing"

	"my-invests/internal/storage"
)

func TestLanguage(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewService(db)

	if lang, err := s.Language(); err != nil || lang != "" {
		t.Fatalf("initial language: got %q, %v; want empty", lang, err)
	}

	for _, lang := range []string{"pl", "en"} {
		if err := s.SetLanguage(lang); err != nil {
			t.Fatalf("set %q: %v", lang, err)
		}
		if got, _ := s.Language(); got != lang {
			t.Errorf("got %q, want %q", got, lang)
		}
	}

	if err := s.SetLanguage("de"); !errors.Is(err, ErrUnsupportedLanguage) {
		t.Errorf("set unsupported language: got %v, want %v", err, ErrUnsupportedLanguage)
	}
}
