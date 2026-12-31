package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBundledSkill(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CODEX_HOME", filepath.Join(dir, "codex"))
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(dir, "claude"))
	skill, _, err := runMachineCommand(t, dir, []string{"lazyworktree", "skill"})
	require.NoError(t, err)
	require.Contains(t, string(skill), "name: worktree-manager")
	for _, agent := range []string{"claude", "codex"} {
		args := []string{"lazyworktree", "skill", "install", "--agent", agent}
		for range 2 {
			_, _, err = runMachineCommand(t, dir, args)
			require.NoError(t, err)
		}
		path := filepath.Join(dir, agent, "skills", "worktree-manager", "SKILL.md")
		data, err := os.ReadFile(path) // #nosec G304 -- compare the selected skill with the bundled copy
		require.NoError(t, err)
		require.Equal(t, skill, data)
		require.NoError(t, os.WriteFile(path, []byte("custom"), 0o600))
		_, _, err = runMachineCommand(t, dir, args)
		require.ErrorContains(t, err, "left unchanged")
		data, err = os.ReadFile(path) // #nosec G304 -- compare the selected skill with the bundled copy
		require.NoError(t, err)
		require.Equal(t, "custom", string(data))
	}
}
