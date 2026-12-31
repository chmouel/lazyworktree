package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/chmouel/lazyworktree/internal/app/services"
	"github.com/chmouel/lazyworktree/internal/config"
	"github.com/chmouel/lazyworktree/internal/git"
	"github.com/chmouel/lazyworktree/internal/models"
	"github.com/chmouel/lazyworktree/internal/utils"
)

type adoption struct {
	source, destination string
	oldKey, newKey      string
}

// AdoptWorktrees keeps directory names and moves only linked checkouts.
// A failed move stops the batch. Completed moves are omitted on the next run.
func AdoptWorktrees(ctx context.Context, svc *git.Service, cfg *config.AppConfig, dryRun, yes bool, in io.Reader, out io.Writer) error {
	trees := svc.GetWorktreeRefs(ctx)
	if len(trees) == 0 {
		return fmt.Errorf("cannot list registered worktrees")
	}
	repo := svc.ResolveRepoName(ctx)
	if !filepath.IsLocal(repo) || repo == "unknown" {
		return fmt.Errorf("cannot determine repository directory")
	}
	root, err := filepath.Abs(resolveWorktreeBaseDir(cfg.WorktreeDir, trees[0].Path, repo))
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	active := services.ActiveAgentDirs(cfg.AgentProcessScan)
	var moves []adoption
	destinations := map[string]bool{}
	for _, wt := range trees[1:] {
		if normaliseCleanupPath(filepath.Dir(wt.Path)) == normaliseCleanupPath(root) {
			continue
		}
		dest := filepath.Join(root, filepath.Base(wt.Path))
		fmt.Fprintf(out, "%s -> %s\n", wt.Path, dest)
		if wt.Locked || wt.Prunable {
			return fmt.Errorf("locked or missing worktree: %s", wt.Path)
		}
		if services.ContainsWorktreePath(wt.Path, []string{cwd, root}) {
			return fmt.Errorf("cannot move %q whilst it contains the current or destination directory", wt.Path)
		}
		for _, other := range trees {
			if other != wt && services.ContainsWorktreePath(wt.Path, []string{other.Path}) {
				return fmt.Errorf("nested worktree inside %s", wt.Path)
			}
		}
		if services.ContainsWorktreePath(wt.Path, active) {
			return fmt.Errorf("active agent session in %s", wt.Path)
		}
		if destinations[dest] {
			return fmt.Errorf("several worktrees would move to %s", dest)
		}
		destinations[dest] = true
		if err := checkAdoptionDestination(dest); err != nil {
			return err
		}
		moves = append(moves, adoption{source: wt.Path, destination: dest})
	}
	if len(moves) == 0 {
		fmt.Fprintln(out, "No linked worktrees to move.")
		return nil
	}
	fmt.Fprintln(out, "Close editors, builds and multiplexer sessions using these paths before moving them.")
	if !dryRun && !yes {
		fmt.Fprintf(out, "Move these worktrees? [y/N] ")
		scanner := bufio.NewScanner(in)
		if !scanner.Scan() {
			return scanner.Err()
		}
		answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if answer != "y" && answer != "yes" {
			return nil
		}
	}
	env := services.BuildCommandEnv(trees[0].Branch, trees[0].Path, repo, trees[0].Path)
	// Split notes use the directory basename, which adoption preserves.
	var notes map[string]models.WorktreeNote
	if cfg.WorktreeNoteType != config.NoteTypeSplitted {
		notes, err = services.LoadWorktreeNotes(repo, cfg.WorktreeDir, cfg.WorktreeNotesPath, cfg.WorktreeNoteType, env)
		if err != nil {
			return fmt.Errorf("cannot load worktree notes: %w", err)
		}
		for i := range moves {
			move := &moves[i]
			move.oldKey = services.WorktreeNoteKey(repo, cfg.WorktreeDir, cfg.WorktreeNotesPath, move.source)
			move.newKey = services.WorktreeNoteKey(repo, cfg.WorktreeDir, cfg.WorktreeNotesPath, move.destination)
			if _, exists := notes[move.oldKey]; !exists {
				move.oldKey = move.source
			}
			if _, exists := notes[move.newKey]; exists && move.oldKey != move.newKey {
				return fmt.Errorf("destination already has notes: %s", move.destination)
			}
		}
	}
	if dryRun {
		return nil
	}
	if err := os.MkdirAll(root, utils.DefaultDirPerms); err != nil {
		return err
	}
	active = services.ActiveAgentDirs(cfg.AgentProcessScan)
	for _, move := range moves {
		if services.ContainsWorktreePath(move.source, append(active, root)) {
			return fmt.Errorf("worktree in use: %s", move.source)
		}
		if err := checkAdoptionDestination(move.destination); err != nil {
			return err
		}
		if err := moveCheckout(ctx, svc, move.source, move.destination); err != nil {
			return err
		}
		if note, exists := notes[move.oldKey]; exists && move.oldKey != move.newKey {
			delete(notes, move.oldKey)
			notes[move.newKey] = note
			if err := services.SaveWorktreeNotes(repo, cfg.WorktreeDir, cfg.WorktreeNotesPath, cfg.WorktreeNoteType, notes, env); err != nil {
				if rollback := moveCheckout(ctx, svc, move.destination, move.source); rollback != nil {
					return fmt.Errorf("notes could not be saved (%w), check git worktree list and the original notes for %s: %v", err, move.source, rollback)
				}
				return fmt.Errorf("restored %s because notes could not be saved: %w", move.source, err)
			}
		}
		fmt.Fprintf(out, "Moved %s\n", move.destination)
	}
	return nil
}

func checkAdoptionDestination(path string) error {
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("destination already exists: %s", path)
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}

func moveCheckout(ctx context.Context, svc *git.Service, from, to string) error {
	output, err := svc.RunGitWithCombinedOutput(ctx, []string{"git", "worktree", "move", "--", from, to}, "", nil)
	if err != nil {
		return fmt.Errorf("cannot move %q to %q: %w (%s). Check git worktree list before retrying", from, to, err, strings.TrimSpace(string(output)))
	}
	return nil
}
