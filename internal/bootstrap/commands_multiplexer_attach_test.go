package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/chmouel/lazyworktree/internal/config"
	"github.com/chmouel/lazyworktree/internal/models"
	"github.com/stretchr/testify/require"
)

func TestExecuteKeyActionTmuxHonoursAttach(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake tmux uses a POSIX shell script")
	}
	dir := t.TempDir()
	// #nosec G306 -- test fixture
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tmux"), []byte("#!/bin/sh\nexit 0\n"), 0o700))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	orig := runTmuxScriptFunc
	t.Cleanup(func() { runTmuxScriptFunc = orig })

	scriptErr := errors.New("tmux script failed")
	for _, tc := range []struct {
		name   string
		attach bool
		err    error
	}{
		{name: "attach", attach: true},
		{name: "detached"},
		{name: "failed", err: scriptErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var script string
			runTmuxScriptFunc = func(_ context.Context, s, _ string, env map[string]string) error {
				script = s
				require.NoError(t, os.WriteFile(env["LW_TMUX_SESSION_FILE"], []byte("wt-feat's session.2-2"), 0o600))
				return tc.err
			}

			wt := &models.WorktreeInfo{Path: t.TempDir(), Branch: "feat"}
			cfg := &config.AppConfig{
				WorktreeDir: t.TempDir(),
				CustomCommands: config.CustomCommandsConfig{config.PaneUniversal: {"k": {
					Tmux: &config.TmuxCommand{
						SessionName: "wt-feat",
						OnExists:    "switch",
						Attach:      tc.attach,
						Windows:     []config.TmuxWindow{{Name: "shell"}},
					},
				}}},
			}

			stderr := captureStderr(t, func() {
				err := executeKeyAction(context.Background(), "k", cfg, wt, map[string]string{})
				if tc.err != nil {
					require.ErrorIs(t, err, tc.err)
				} else {
					require.NoError(t, err)
				}
			})
			if tc.attach {
				require.Contains(t, script, `tmux attach -t "$session_id"`)
			} else {
				require.NotContains(t, script, `tmux attach -t "$session_id"`)
				require.NotContains(t, script, `tmux switch-client -t "$session_id"`)
			}
			if !tc.attach && tc.err == nil {
				require.Equal(t, "tmux session \"wt-feat's session.2-2\" is ready. Attach with: tmux attach-session -t '=wt-feat'\"'\"'s session.2-2:'\n", stderr)
			} else {
				require.Empty(t, stderr)
			}
		})
	}
}

func TestExecuteZellijActionHonoursAttach(t *testing.T) {
	origScript := runZellijScriptFunc
	origAttach := attachZellijSessionFunc
	t.Cleanup(func() {
		runZellijScriptFunc = origScript
		attachZellijSessionFunc = origAttach
	})

	scriptErr := errors.New("zellij script failed")
	for _, tc := range []struct {
		name   string
		attach bool
		fail   bool
	}{
		{name: "attach", attach: true},
		{name: "detached"},
		{name: "failed", fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var script string
			var attached []string
			runZellijScriptFunc = func(_ context.Context, s, _ string, env map[string]string) error {
				script = s
				const finalSession = "wt-feature's session-2"
				require.NoError(t, os.WriteFile(env["LW_ZELLIJ_SESSION_FILE"], []byte(finalSession), 0o600))
				if tc.fail {
					return scriptErr
				}
				return nil
			}
			attachZellijSessionFunc = func(_ context.Context, session string) error {
				attached = append(attached, session)
				return nil
			}

			wt := &models.WorktreeInfo{Path: t.TempDir(), Branch: "feat"}
			cfg := &config.AppConfig{WorktreeDir: t.TempDir(), SessionPrefix: "wt-"}
			zellijCfg := &config.TmuxCommand{
				SessionName: "wt-feature's session",
				OnExists:    "new",
				Attach:      tc.attach,
				Windows:     []config.TmuxWindow{{Name: "shell"}},
			}

			stderr := captureStderr(t, func() {
				err := executeZellijAction(context.Background(), zellijCfg, nil, cfg, wt, map[string]string{})
				if tc.fail {
					require.ErrorIs(t, err, scriptErr)
				} else {
					require.NoError(t, err)
				}
			})

			require.Contains(t, script, "attach --create-background")
			if tc.attach {
				require.Equal(t, []string{"wt-feature's session-2"}, attached)
			} else {
				require.Empty(t, attached, "did not expect an interactive attach when attach is false")
			}
			if !tc.attach && !tc.fail {
				require.Equal(t, "zellij session \"wt-feature's session-2\" is ready. Attach with: zellij attach 'wt-feature'\"'\"'s session-2'\n", stderr)
			} else {
				require.Empty(t, stderr)
			}
		})
	}
}
