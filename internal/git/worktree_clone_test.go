package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWorktreeCopyOnWrite(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	repo := t.TempDir()
	setupGitRepo(t, repo)
	write := func(name, value string) {
		require.NoError(t, os.WriteFile(filepath.Join(repo, name), []byte(value), 0o600))
	}
	write("dirty", "committed")
	write("line break", "clean")
	write(".gitattributes", "converted text eol=crlf\n")
	write("converted", "hello\n")
	runGit(t, repo, "add", ".")
	runGit(t, repo, "commit", "-m", "fixture")
	write("dirty", "private")
	write("untracked", "private")
	s := NewService(func(message, _ string) { t.Error(message) }, nil)
	s.SetWorktreeCopyOnWrite(true)
	native := false
	s.SetCommandRunner(func(ctx context.Context, name string, args ...string) *exec.Cmd {
		if strings.HasPrefix(strings.Join(args, " "), "worktree add --no-checkout ") {
			native = true
		}
		return exec.CommandContext(ctx, name, args...) // #nosec G204 -- records test git commands
	})
	path := filepath.Join(t.TempDir(), "feature")
	require.True(t, s.RunCommandChecked(t.Context(), []string{"git", "worktree", "add", "-b", "feature", path, "HEAD"}, repo, "create"))
	require.Empty(t, runGit(t, path, "status", "--porcelain"))
	require.Equal(t, "feature", runGit(t, path, "branch", "--show-current"))
	require.NoFileExists(t, filepath.Join(path, "untracked"))
	for name, want := range map[string]string{"dirty": "committed", "line break": "clean", "converted": "hello\r\n"} {
		got, err := os.ReadFile(filepath.Join(path, name)) // #nosec G304 -- fixture paths
		require.NoError(t, err)
		require.Equal(t, want, string(got))
	}
	require.NoError(t, os.WriteFile(filepath.Join(path, "README.md"), []byte("edited"), 0o600))
	original, err := os.ReadFile(filepath.Join(repo, "README.md")) // #nosec G304 -- fixture path
	require.NoError(t, err)
	require.Equal(t, "# Test Repo", string(original))
	t.Logf("used native clones: %v", native)
	if os.Getenv("LWT_REQUIRE_CLONES") != "" {
		require.True(t, native)
	}
	native = false
	runGit(t, repo, "config", "core.hooksPath", filepath.Join(repo, "hooks"))
	require.True(t, s.RunCommandChecked(t.Context(), []string{"git", "worktree", "add", "-b", "second", path + "2", "HEAD"}, repo, "create"))
	require.False(t, native)
	require.Empty(t, runGit(t, path+"2", "status", "--porcelain"))
}
