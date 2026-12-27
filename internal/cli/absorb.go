package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/chmouel/lazyworktree/internal/app/services"
	"github.com/chmouel/lazyworktree/internal/config"
	"github.com/chmouel/lazyworktree/internal/git"
	"github.com/chmouel/lazyworktree/internal/models"
)

// AbsorbTargets maps directory and branch names to worktrees. A nil entry
// marks an ambiguous name, which must never select a worktree for removal.
func AbsorbTargets(worktrees []*models.WorktreeInfo) map[string]*models.WorktreeInfo {
	targets := make(map[string]*models.WorktreeInfo)
	for _, wt := range worktrees {
		for _, name := range []string{filepath.Base(wt.Path), wt.Branch} {
			if name == "" {
				continue
			}
			if other, ok := targets[name]; ok && other != wt {
				targets[name] = nil
			} else {
				targets[name] = wt
			}
		}
	}
	return targets
}

func resolveAbsorbTarget(worktrees []*models.WorktreeInfo, input string) (*models.WorktreeInfo, error) {
	if wt, ok := AbsorbTargets(worktrees)[input]; ok {
		if wt == nil {
			return nil, fmt.Errorf("ambiguous worktree %q, specify its full path", input)
		}
		return wt, nil
	}
	path, err := filepath.Abs(input)
	if err == nil {
		for _, wt := range worktrees {
			if wt.Path == path {
				return wt, nil
			}
		}
	}
	return nil, fmt.Errorf("worktree not found: %s", input)
}

// AbsorbWorktree integrates a linked branch and removes its worktree only
// after Git confirms the main branch contains the result.
func AbsorbWorktree(ctx context.Context, gitSvc *git.Service, cfg *config.AppConfig, input string, deleteBranch, silent bool) (*models.WorktreeInfo, error) {
	worktrees := gitSvc.GetWorktreeRefs(ctx)
	if len(worktrees) == 0 {
		return nil, fmt.Errorf("cannot find main worktree")
	}
	main := worktrees[0]
	wt, err := resolveAbsorbTarget(worktrees, input)
	if err != nil {
		return nil, err
	}
	mainBranch := gitSvc.GetMainBranch(ctx)
	switch {
	case wt.IsMain || wt.Branch == mainBranch:
		return nil, fmt.Errorf("cannot absorb the main worktree or branch %q", mainBranch)
	case wt.Branch == "":
		return nil, fmt.Errorf("cannot absorb a detached worktree: %s", wt.Path)
	case wt.Locked || wt.Prunable:
		return nil, fmt.Errorf("cannot absorb a locked or missing worktree: %s", wt.Path)
	case main.Branch != mainBranch:
		return nil, fmt.Errorf("check out %q in the main worktree before absorbing: %s", mainBranch, main.Path)
	}

	for _, tree := range []*models.WorktreeInfo{main, wt} {
		dirty, err := cleanupWorktreeHasUncommittedChanges(ctx, gitSvc, tree.Path)
		if err != nil {
			return nil, fmt.Errorf("cannot verify worktree status in %s: %w", tree.Path, err)
		}
		if dirty {
			return nil, fmt.Errorf("cannot absorb with uncommitted changes in %s", tree.Path)
		}
	}

	if err := services.NewWorktreeService(gitSvc).Absorb(ctx, wt, main, cfg.MergeMethod); err != nil {
		return nil, err
	}

	runCleanupTerminateCommands(ctx, gitSvc, cfg, wt, silent, os.Stderr)
	if !gitSvc.RunCommandQuiet(ctx, []string{"git", "merge-base", "--is-ancestor", "refs/heads/" + wt.Branch, "refs/heads/" + mainBranch}, main.Path) {
		return nil, fmt.Errorf("cannot verify that %s is merged into %s, keeping worktree", wt.Branch, mainBranch)
	}
	if !gitSvc.RunCommandChecked(ctx, []string{"git", "worktree", "remove", wt.Path}, main.Path, "Failed to remove worktree") {
		return nil, fmt.Errorf("absorbed %s but could not remove %s", wt.Branch, wt.Path)
	}
	defer closeHerdrWorkspaces(ctx, wt.Path, silent, os.Stderr)
	if deleteBranch && !gitSvc.RunCommandChecked(ctx, []string{"git", "branch", "-D", "--", wt.Branch}, main.Path, "Failed to delete branch") {
		return nil, fmt.Errorf("removed %s but could not delete branch %s", wt.Path, wt.Branch)
	}
	return wt, nil
}
