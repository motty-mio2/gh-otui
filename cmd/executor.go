package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/ktr0731/go-fuzzyfinder"
	"github.com/n3xem/gh-otui/models"
)

func GetGhqRoot(ctx context.Context) (string, error) {
	cmd := execCommandContext(ctx, "ghq", "root")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get ghq root: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func FetchGHQRepositories(ctx context.Context) ([]models.Repository, error) {
	ghqRepos, err := ListGhqRepositories(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list ghq repositories: %w", err)
	}
	repos := make([]models.Repository, 0, len(ghqRepos))
	for _, ghqRepo := range ghqRepos {
		repo, err := ghqRepo.ToRepository()
		if err != nil {
			return nil, fmt.Errorf("failed to convert ghq repository: %w", err)
		}
		repos = append(repos, repo)
	}
	return repos, nil
}

func CheckRequiredCommands() error {
	requiredCommands := []string{"gh", "ghq"}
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

func CloneRepository(ctx context.Context, gitURL string) error {
	cmd := execCommandContext(ctx, "ghq", "get", gitURL)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to clone repository: %s: %w", string(output), err)
	}
	return nil
}

// ClonedGhqRepository represents a git repository managed by ghq
type ClonedGhqRepository struct {
	FullPath string
}

// ListGhqRepositories returns a list of all repositories managed by ghq
func ListGhqRepositories(ctx context.Context) ([]ClonedGhqRepository, error) {
	cmd := execCommandContext(ctx, "ghq", "list", "--full-path")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list repositories: %w", err)
	}

	paths := strings.Split(strings.TrimSpace(string(out)), "\n")
	var repositories []ClonedGhqRepository
	for _, path := range paths {
		if path != "" {
			repositories = append(repositories, ClonedGhqRepository{FullPath: path})
		}
	}
	return repositories, nil
}

func (c ClonedGhqRepository) ToRepository() (models.Repository, error) {
	parts := strings.Split(c.FullPath, "/")
	if len(parts) < 4 {
		return models.Repository{}, fmt.Errorf("invalid repository path: %s", c.FullPath)
	}

	repoName := parts[len(parts)-1]
	orgName := parts[len(parts)-2]
	host := parts[len(parts)-3]

	return models.Repository{
		Name:    repoName,
		OrgName: orgName,
		Host:    host,
		HtmlUrl: fmt.Sprintf("https://%s/%s/%s", host, orgName, repoName),
		Cloned:  true,
	}, nil
}

func execCommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Cancel = func() error {
		return cmd.Process.Signal(os.Interrupt)
	}
	return cmd
}
