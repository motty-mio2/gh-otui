package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	gh "github.com/cli/go-gh/v2"
	"github.com/ktr0731/go-fuzzyfinder"
	"github.com/n3xem/gh-otui/models"
)

func GetCloneRoot() (string, error) {
	if root := os.Getenv("GH_OTUI_ROOT"); root != "" {
		return root, nil
	}
	root, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current working directory: %w", err)
	}
	return root, nil
}

func CheckRequiredCommands() error {
	requiredCommands := []string{"gh"}
	for _, cmd := range requiredCommands {
		if _, err := exec.LookPath(cmd); err != nil {
			return fmt.Errorf("%s command not found", cmd)
		}
	}
	return nil
}

type finderFunc func(repos []models.Repository) (int, error)

func Select(ctx context.Context, repos []models.Repository) (*models.Repository, error) {
	return selectWithFinder(ctx, repos, func(items []models.Repository) (int, error) {
		return fuzzyfinder.Find(
			items,
			func(i int) string {
				return items[i].FormattedLine()
			},
		)
	})
}

func selectWithFinder(ctx context.Context, repos []models.Repository, find finderFunc) (*models.Repository, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	idx, err := find(repos)
	if err != nil {
		if errors.Is(err, fuzzyfinder.ErrAbort) {
			return nil, ErrRepositoryNotSelected
		}
		return nil, fmt.Errorf("failed to run selector: %w", err)
	}
	if idx < 0 || idx >= len(repos) {
		return nil, fmt.Errorf("selected repository index out of range: %d", idx)
	}

	return &repos[idx], nil
}

var ErrRepositoryNotSelected = fmt.Errorf("repository not selected")

func CloneRepository(ctx context.Context, repoSpecifier, clonePath string) error {
	_, stderr, err := gh.ExecContext(ctx, "repo", "clone", repoSpecifier, clonePath)
	if err != nil {
		return fmt.Errorf("failed to clone repository: %s: %w", strings.TrimSpace(stderr.String()), err)
	}
	return nil
}
