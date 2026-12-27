package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/chmouel/lazyworktree/internal/cli"
	"github.com/chmouel/lazyworktree/internal/git"
	"github.com/chmouel/lazyworktree/internal/log"
	appiCli "github.com/urfave/cli/v3"
)

func absorbCommand() *appiCli.Command {
	return &appiCli.Command{
		Name:          "absorb",
		Usage:         "Integrate a branch into main and remove its worktree and local branch",
		ArgsUsage:     "<worktree>",
		Description:   "Specify a worktree name, branch or path. Both worktrees must be clean. The merge_method setting selects rebase (default) or merge.",
		Action:        handleAbsorbAction,
		ShellComplete: subcommandShellComplete,
		Flags: []appiCli.Flag{
			&appiCli.BoolFlag{
				Name:  "no-branch",
				Usage: "Keep the local branch after removing the worktree",
			},
			&appiCli.BoolFlag{
				Name:  "silent",
				Usage: "Suppress progress messages",
			},
			&appiCli.BoolFlag{
				Name:  "json",
				Usage: "Output result as JSON",
			},
		},
	}
}

func handleAbsorbAction(ctx context.Context, cmd *appiCli.Command) error {
	if handleSubcommandCompletion(ctx, cmd) {
		return nil
	}
	if cmd.NArg() != 1 || strings.TrimSpace(cmd.Args().First()) == "" {
		return fmt.Errorf("absorb requires exactly one worktree name, branch or path")
	}
	cfg, err := loadCLIConfigFunc(cmd.String("config-file"), cmd.String("worktree-dir"), cmd.String("debug-log"), cmd.StringSlice("config"))
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()

	gitSvc := newCLIGitServiceFunc(cfg)
	deleteBranch := !cmd.Bool("no-branch")
	silent := cmd.Bool("silent") || cmd.Bool("json")
	wt, err := cli.AbsorbWorktree(ctx, gitSvc, cfg, cmd.Args().First(), deleteBranch, silent)
	if err != nil {
		return err
	}
	main := gitSvc.GetMainBranch(ctx)
	if cmd.Bool("json") {
		return json.NewEncoder(os.Stdout).Encode(absorbJSON{
			Name:          filepath.Base(wt.Path),
			Path:          wt.Path,
			Branch:        wt.Branch,
			MainBranch:    main,
			MergeMethod:   cfg.MergeMethod,
			BranchDeleted: deleteBranch,
		})
	}
	if !silent {
		fmt.Fprintf(os.Stderr, "Absorbed %s into %s and removed %s.\n", wt.Branch, main, wt.Path)
	}
	return nil
}

func absorbCompletions(ctx context.Context) []string {
	gitSvc := git.NewService(nil, nil)
	worktrees := gitSvc.GetWorktreeRefs(ctx)
	if len(worktrees) == 0 || worktrees[0].Branch != gitSvc.GetMainBranch(ctx) {
		return nil
	}
	targets := cli.AbsorbTargets(worktrees)
	for _, wt := range worktrees {
		if targets[wt.Branch] == nil && targets[filepath.Base(wt.Path)] == nil {
			targets[wt.Path] = wt
		}
	}
	var names []string
	for name, wt := range targets {
		if wt == nil || wt.IsMain || wt.Branch == "" || wt.Branch == worktrees[0].Branch || wt.Locked || wt.Prunable {
			continue
		}
		if strings.HasPrefix(name, "-") || strings.ContainsAny(wt.Path, "\n\r\t") {
			continue
		}
		token := strings.ReplaceAll(name, ":", "\\:")
		base := filepath.Base(wt.Path)
		switch {
		case name != wt.Branch:
			token += ":branch " + wt.Branch
		case name != base:
			token += ":worktree " + base
		}
		names = append(names, token)
	}
	slices.Sort(names)
	return names
}
