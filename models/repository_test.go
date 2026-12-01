package models

import (
	"path/filepath"
	"testing"
)

func TestRepository_GetClonePath(t *testing.T) {
	repo := Repository{
		Name:    "gh-otui",
		OrgName: "motty-mio2",
		Host:    "github.com",
	}

	got, err := repo.GetClonePath("/tmp/work")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := filepath.Join("/tmp/work", "gh-otui")
	if got != want {
		t.Errorf("GetClonePath() = %q, want %q", got, want)
	}
}

func TestRepository_GetRepoSpecifier(t *testing.T) {
	repo := Repository{
		Name:    "gh-otui",
		OrgName: "motty-mio2",
		Host:    "github.com",
	}

	got := repo.GetRepoSpecifier()
	want := "github.com/motty-mio2/gh-otui"
	if got != want {
		t.Errorf("GetRepoSpecifier() = %q, want %q", got, want)
	}
}
