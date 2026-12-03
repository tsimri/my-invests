package portfolio

import (
	"errors"
	"path/filepath"
	"testing"

	"my-invests/internal/storage"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewService(db)
}

func TestCreateAndList(t *testing.T) {
	s := newTestService(t)

	for _, name := range []string{"Long term", "  emergency fund  "} {
		if _, err := s.Create(name); err != nil {
			t.Fatalf("create %q: %v", name, err)
		}
	}

	got, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"emergency fund", "Long term"}
	if len(got) != len(want) {
		t.Fatalf("got %d portfolios, want %d", len(got), len(want))
	}
	for i, p := range got {
		if p.Name != want[i] {
			t.Errorf("portfolio %d: got %q, want %q", i, p.Name, want[i])
		}
	}
}

func TestCreateRejectsInvalidNames(t *testing.T) {
	s := newTestService(t)
	if _, err := s.Create("Long term"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"empty", "", ErrNameRequired},
		{"whitespace only", "   ", ErrNameRequired},
		{"duplicate", "Long term", ErrNameTaken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Create(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}
}
