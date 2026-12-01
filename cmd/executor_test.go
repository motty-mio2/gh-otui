package cmd

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/ktr0731/go-fuzzyfinder"
	"github.com/n3xem/gh-otui/models"
)

func TestSelectWithFinder(t *testing.T) {
	repos := []models.Repository{
		{Name: "repo1", OrgName: "org1", Host: "github.com"},
		{Name: "repo2", OrgName: "org2", Host: "github.com", Cloned: true},
	}

	t.Run("returns selected repository", func(t *testing.T) {
		got, err := selectWithFinder(context.Background(), repos, func(items []models.Repository) (int, error) {
			return 1, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Name != "repo2" || got.OrgName != "org2" {
			t.Fatalf("got %+v, want repo2", got)
		}
	})

	t.Run("returns ErrRepositoryNotSelected on abort", func(t *testing.T) {
		_, err := selectWithFinder(context.Background(), repos, func(items []models.Repository) (int, error) {
			return 0, fuzzyfinder.ErrAbort
		})
		if !errors.Is(err, ErrRepositoryNotSelected) {
			t.Fatalf("got %v, want ErrRepositoryNotSelected", err)
		}
	})

	t.Run("returns wrapped error on finder failure", func(t *testing.T) {
		sentinel := errors.New("boom")
		_, err := selectWithFinder(context.Background(), repos, func(items []models.Repository) (int, error) {
			return 0, sentinel
		})
		if !errors.Is(err, sentinel) {
			t.Fatalf("got %v, want wrapped %v", err, sentinel)
		}
	})

	t.Run("returns error when context is canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		called := false
		_, err := selectWithFinder(ctx, repos, func(items []models.Repository) (int, error) {
			called = true
			return 0, nil
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
		if called {
			t.Fatal("finder should not be called when context is canceled")
		}
	})

	t.Run("returns error when index is out of range", func(t *testing.T) {
		_, err := selectWithFinder(context.Background(), repos, func(items []models.Repository) (int, error) {
			return 5, nil
		})
		if err == nil {
			t.Fatal("expected error for out of range index")
		}
	})
}

func TestGetCloneRoot(t *testing.T) {
	t.Run("uses GH_OTUI_ROOT when set", func(t *testing.T) {
		t.Setenv("GH_OTUI_ROOT", "/custom/root")

		got, err := GetCloneRoot()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "/custom/root" {
			t.Errorf("GetCloneRoot() = %q, want %q", got, "/custom/root")
		}
	})

	t.Run("falls back to current working directory", func(t *testing.T) {
		t.Setenv("GH_OTUI_ROOT", "")

		cwd, err := os.Getwd()
		if err != nil {
			t.Fatalf("failed to get cwd: %v", err)
		}

		got, err := GetCloneRoot()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != cwd {
			t.Errorf("GetCloneRoot() = %q, want %q", got, cwd)
		}
	})
}
