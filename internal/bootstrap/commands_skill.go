package bootstrap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chmouel/lazyworktree"
	appiCli "github.com/urfave/cli/v3"
)

func skillCommand() *appiCli.Command {
	return &appiCli.Command{
		Name:     "skill",
		Usage:    "Print the bundled worktree-manager skill",
		Commands: []*appiCli.Command{skillInstallCommand()},
		Action: func(_ context.Context, cmd *appiCli.Command) error {
			if cmd.NArg() != 0 {
				return fmt.Errorf("use skill or skill install --agent codex|claude")
			}
			_, err := fmt.Print(lazyworktree.WorktreeManagerSkill)
			return err
		},
	}
}

func skillInstallCommand() *appiCli.Command {
	return &appiCli.Command{
		Name:  "install",
		Usage: "Install the bundled skill without replacing an existing file",
		Flags: []appiCli.Flag{
			&appiCli.StringFlag{Name: "agent", Usage: "Choose codex or claude"},
		},
		ShellComplete: subcommandShellComplete,
		Action: func(ctx context.Context, cmd *appiCli.Command) error {
			if handleSubcommandCompletion(ctx, cmd) {
				return nil
			}
			agent := cmd.String("agent")
			if cmd.NArg() != 0 || (agent != "claude" && agent != "codex") {
				return fmt.Errorf("specify --agent codex or --agent claude")
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			root := filepath.Join(home, "."+agent)
			if agent == "codex" && os.Getenv("CODEX_HOME") != "" {
				root = os.Getenv("CODEX_HOME")
			}
			if agent == "claude" && os.Getenv("CLAUDE_CONFIG_DIR") != "" {
				root = os.Getenv("CLAUDE_CONFIG_DIR")
			}
			dir := filepath.Join(root, "skills", "worktree-manager")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return err
			}
			path := filepath.Join(dir, "SKILL.md")
			f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600) // #nosec G304 -- exclusive creation at the selected agent skill path
			if os.IsExist(err) {
				info, statErr := os.Lstat(path)
				if statErr != nil || !info.Mode().IsRegular() {
					return fmt.Errorf("existing skill left unchanged at %s", path)
				}
				data, readErr := os.ReadFile(path) // #nosec G304 -- compare the selected skill with the bundled copy
				if readErr == nil && string(data) == lazyworktree.WorktreeManagerSkill {
					fmt.Println("Already installed at", path)
					return nil
				}
				return fmt.Errorf("existing skill left unchanged at %s", path)
			}
			if err != nil {
				return err
			}
			_, err = f.WriteString(lazyworktree.WorktreeManagerSkill)
			if closeErr := f.Close(); err == nil {
				err = closeErr
			}
			if err != nil {
				_ = os.Remove(path)
				return err
			}
			fmt.Println("Installed", path)
			return nil
		},
	}
}
