package bootstrap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAbsorb(t *testing.T) {
	writeFakeHerdrCLI(t, `echo '{}'`)
	for _, method := range []string{"rebase", "merge"} {
		t.Run(method, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			repo, _, feature, svc := initMachineTestRepo(t)
			runGit(t, feature, "branch", "-m", "topic/one")
			runGit(t, repo, "tag", "topic/one")
			runGit(t, repo, "commit", "--allow-empty", "-m", "main changes")
			require.NoError(t, os.WriteFile(filepath.Join(feature, "new"), []byte("feature"), 0o600))
			runGit(t, feature, "add", "new")
			runGit(t, feature, "commit", "-m", "feature changes")

			args := []string{"lazyworktree", "absorb", "feature", "--json"}
			keep := method == "merge"
			if keep {
				args = []string{"lazyworktree", "--config", "lw.merge_method=merge", "absorb", "--no-branch", "--json", "topic/one"}
			}
			out, stderr, err := runMachineCommand(t, repo, args)
			require.NoError(t, err, stderr)
			assert.Empty(t, stderr)
			var result absorbJSON
			require.NoError(t, json.Unmarshal(out, &result))
			assert.Equal(t, absorbJSON{
				Name: "feature", Path: feature, Branch: "topic/one",
				MainBranch: "main", MergeMethod: method, BranchDeleted: !keep,
			}, result)
			assert.NoDirExists(t, feature)
			assert.FileExists(t, filepath.Join(repo, "new"))
			assert.Equal(t, keep, svc.RunCommandQuiet(t.Context(), []string{"git", "show-ref", "--verify", "refs/heads/topic/one"}, repo))
			assert.Equal(t, method == "merge", svc.RunCommandQuiet(t.Context(), []string{"git", "rev-parse", "--verify", "HEAD^2"}, repo))
		})
	}
}

func TestAbsorbDefaultBranchWithSlash(t *testing.T) {
	writeFakeHerdrCLI(t, `echo '{}'`)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	repo, _, feature, _ := initMachineTestRepo(t)
	runGit(t, repo, "branch", "-m", "stable/current")
	runGit(t, repo, "update-ref", "refs/remotes/origin/stable/current", "HEAD")
	runGit(t, repo, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/stable/current")
	out, stderr, err := runMachineCommand(t, repo, []string{"lazyworktree", "absorb", "--silent", feature})
	require.NoError(t, err, stderr)
	assert.Empty(t, out)
	assert.Empty(t, stderr)
	assert.NoDirExists(t, feature)
}

func TestAbsorbRejectsUnsafeTargets(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"missing argument", nil, "exactly one"},
		{"extra argument", []string{"feature", "main"}, "exactly one"},
		{"unknown", []string{"unknown"}, "not found"},
		{"main", []string{"main"}, "main worktree"},
		{"dirty source", []string{"feature"}, "uncommitted changes"},
		{"dirty main", []string{"feature"}, "uncommitted changes"},
		{"wrong branch", []string{"feature"}, "check out"},
		{"locked", []string{"feature"}, "locked"},
		{"detached", []string{"feature"}, "detached"},
		{"ambiguous", []string{"feature"}, "ambiguous"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			repo, _, feature, _ := initMachineTestRepo(t)
			switch tc.name {
			case "dirty source":
				require.NoError(t, os.WriteFile(filepath.Join(feature, "untracked"), nil, 0o600))
			case "dirty main":
				require.NoError(t, os.WriteFile(filepath.Join(repo, "README.md"), nil, 0o600))
			case "wrong branch":
				runGit(t, repo, "switch", "-c", "other")
			case "locked":
				runGit(t, repo, "worktree", "lock", feature)
			case "detached":
				runGit(t, feature, "switch", "--detach")
			case "ambiguous":
				runGit(t, repo, "worktree", "add", "-b", "other", filepath.Join(t.TempDir(), "feature"))
			}
			out, _, err := runMachineCommand(t, repo, append([]string{"lazyworktree", "absorb", "--json"}, tc.args...))
			require.ErrorContains(t, err, tc.want)
			assert.Empty(t, out)
			assert.DirExists(t, feature)
			runGit(t, repo, "show-ref", "--verify", "refs/heads/feature")
		})
	}
}

func TestAbsorbPreservesChangesFromTerminateCommands(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	repo, _, feature, _ := initMachineTestRepo(t)
	out, _, err := runMachineCommand(t, repo, []string{
		"lazyworktree", "--config", "lw.disable_pr=true",
		"--config", "lw.terminate_commands=echo saved > local-data",
		"absorb", "--json", "feature",
	})
	require.ErrorContains(t, err, "could not remove")
	assert.Empty(t, out)
	assert.FileExists(t, filepath.Join(feature, "local-data"))
	runGit(t, repo, "show-ref", "--verify", "refs/heads/feature")
}

func TestAbsorbConflictKeepsWorktreeAndBranch(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	repo, _, feature, _ := initMachineTestRepo(t)
	for _, dir := range []string{repo, feature} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "README.md"), []byte(dir), 0o600))
		runGit(t, dir, "commit", "-am", "edit")
	}
	out, _, err := runMachineCommand(t, repo, []string{"lazyworktree", "absorb", "--json", feature})
	require.ErrorContains(t, err, "rebase failed")
	assert.Empty(t, out)
	assert.DirExists(t, feature)
	runGit(t, repo, "show-ref", "--verify", "refs/heads/feature")
}

func TestAbsorbCompletion(t *testing.T) {
	repo, root, feature, _ := initMachineTestRepo(t)
	t.Chdir(repo)
	runGit(t, repo, "worktree", "add", "-b", "fix/api", filepath.Join(root, "api fix"))
	runGit(t, repo, "worktree", "add", "--detach", filepath.Join(root, "detached"))
	runGit(t, repo, "worktree", "add", "--lock", "-b", "locked", filepath.Join(root, "locked"))
	complete := func(args ...string) string {
		args = append([]string{"lazyworktree", "absorb"}, args...)
		return runSubcommandCompletion(t, absorbCommand(), append(args, "--generate-shell-completion"))
	}
	want := "api fix:branch fix/api\nfeature\nfix/api:worktree api fix\n"
	assert.Equal(t, want, complete())
	assert.Equal(t, want, complete("--no-branch", "--silent"))
	assert.Equal(t, "--json:Output result as JSON\n", complete("--j"))
	flags := complete("--json", "feature", "--")
	assert.Contains(t, flags, "--no-branch")
	assert.Contains(t, flags, "--silent")
	assert.NotContains(t, flags, "--json")
	assert.NotContains(t, flags, "feature")
	runGit(t, repo, "worktree", "add", "-b", "other", filepath.Join(t.TempDir(), "feature"))
	names := complete()
	assert.Contains(t, names, feature+":branch feature")
	assert.Contains(t, names, "other:worktree feature")
	assert.NotContains(t, names, "\nfeature\n")
	assert.DirExists(t, feature)
}
