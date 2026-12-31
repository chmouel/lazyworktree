package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chmouel/lazyworktree/internal/app/services"
	"github.com/chmouel/lazyworktree/internal/models"
	"github.com/stretchr/testify/require"
)

func TestAdopt(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	repo, _, feature, svc := initMachineTestRepo(t)
	root := filepath.Join(repo, ".worktrees")
	dest := filepath.Join(root, "feature")
	require.NoError(t, os.WriteFile(filepath.Join(feature, "untracked"), []byte("keep"), 0o600))
	runGit(t, feature, "branch", "-m", "topic/one")
	repoKey := resolveRepoKeyForTest(t, repo, svc)
	args := []string{"lazyworktree", "--worktree-dir", root, "adopt"}
	_, preview, err := runMachineCommand(t, repo, append(args, "--dry-run"))
	require.NoError(t, err)
	require.Contains(t, preview, feature+" -> "+dest)
	require.NoDirExists(t, root)
	note := models.WorktreeNote{Note: "work", Tags: []string{"bug"}, Color: "red", Description: "sample", UpdatedAt: 123}
	require.NoError(t, services.SaveWorktreeNotes(repoKey, root, "", "", map[string]models.WorktreeNote{feature: note}, nil))
	_, msg, err := runMachineCommand(t, repo, append(args, "--yes"))
	require.NoError(t, err, msg)
	require.NoDirExists(t, feature)
	require.FileExists(t, filepath.Join(dest, "untracked"))
	runGit(t, dest, "show-ref", "--verify", "refs/heads/topic/one")
	notes, err := services.LoadWorktreeNotes(repoKey, root, "", "", nil)
	require.NoError(t, err)
	require.Equal(t, note, notes[dest])
	require.NotContains(t, notes, feature)
	_, msg, err = runMachineCommand(t, repo, append(args, "--yes"))
	require.NoError(t, err)
	require.Contains(t, msg, "No linked worktrees")
}

func TestAdoptRejectsCollision(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	repo, _, feature, _ := initMachineTestRepo(t)
	root := filepath.Join(repo, ".worktrees")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "feature"), 0o750))
	_, _, err := runMachineCommand(t, repo, []string{"lazyworktree", "--worktree-dir", root, "adopt", "--yes"})
	require.ErrorContains(t, err, "destination already exists")
	require.DirExists(t, feature)
}
