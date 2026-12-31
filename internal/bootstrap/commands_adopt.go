package bootstrap

import (
	"context"
	"fmt"
	"os"

	"github.com/chmouel/lazyworktree/internal/cli"
	"github.com/chmouel/lazyworktree/internal/log"
	appiCli "github.com/urfave/cli/v3"
)

func adoptCommand() *appiCli.Command {
	return &appiCli.Command{
		Name:          "adopt",
		Usage:         "Move linked worktrees into the configured worktree directory",
		ShellComplete: subcommandShellComplete,
		Flags: []appiCli.Flag{
			&appiCli.BoolFlag{Name: "dry-run", Usage: "Preview moves without changing any files"},
			&appiCli.BoolFlag{Name: "yes", Usage: "Apply the proposed moves without prompting"},
		},
		Action: handleAdoptAction,
	}
}

func handleAdoptAction(ctx context.Context, cmd *appiCli.Command) error {
	if handleSubcommandCompletion(ctx, cmd) {
		return nil
	}
	if cmd.NArg() != 0 {
		return fmt.Errorf("adopt does not accept positional arguments")
	}
	cfg, err := loadCLIConfigFunc(cmd.String("config-file"), cmd.String("worktree-dir"), cmd.String("debug-log"), cmd.StringSlice("config"))
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()
	return cli.AdoptWorktrees(ctx, newCLIGitServiceFunc(cfg), cfg, cmd.Bool("dry-run"), cmd.Bool("yes"), os.Stdin, os.Stderr)
}
