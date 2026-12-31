package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	appservices "github.com/chmouel/lazyworktree/internal/app/services"
	"github.com/chmouel/lazyworktree/internal/config"
	"github.com/chmouel/lazyworktree/internal/models"
)

type cleanupGitService interface {
	gitService
	GetWorktreeRefs(context.Context) []*models.WorktreeInfo
	GetMainBranch(ctx context.Context) string
	GetMergedBranches(ctx context.Context, baseBranch string) []string
	RunGitWithCombinedOutput(ctx context.Context, args []string, cwd string, env map[string]string) ([]byte, error)
}

type cleanupCandidateKind int

const (
	cleanupWorktree cleanupCandidateKind = iota
	cleanupBranch
	cleanupOrphan
)

type cleanupCandidate struct {
	kind       cleanupCandidateKind
	worktree   *models.WorktreeInfo
	branch     string
	source     string
	orphanPath string
	confirmed  bool
}

type cleanupResult struct {
	worktrees int
	branches  int
	orphans   int
	skipped   int
	failures  int
	items     []CleanupItem
}

// Cleanup item kinds as emitted in the structured summary.
const (
	CleanupKindWorktree = "worktree"
	CleanupKindBranch   = "branch"
	CleanupKindOrphan   = "orphan"
)

// CleanupItem describes a single candidate acted upon during cleanup.
type CleanupItem struct {
	Kind          string
	Path          string
	Branch        string
	Source        string
	BranchDeleted bool
	Skipped       bool
	SkipReason    string
	Failed        bool
	Error         string
}

// CleanupSummary reports the aggregate counts and per-item detail of a cleanup
// run so callers can render human-readable or machine-readable output.
type CleanupSummary struct {
	DryRun    bool
	Worktrees int
	Branches  int
	Orphans   int
	Skipped   int
	Failures  int
	Items     []CleanupItem
}

// CleanupOptions controls selection and reporting for cleanup.
type CleanupOptions struct {
	All, JSON, DryRun bool
}

// Cleanup previews or removes selected worktrees, stale branches and orphans.
func Cleanup(
	ctx context.Context,
	gitSvc cleanupGitService,
	cfg *config.AppConfig,
	opts CleanupOptions,
	stdin io.Reader,
	stderr io.Writer,
) (CleanupSummary, error) {
	all, jsonOutput := opts.All || opts.DryRun, opts.JSON
	if jsonOutput && !all {
		return CleanupSummary{}, fmt.Errorf("--json requires --all or --dry-run")
	}

	candidates, repoDir, err := findCleanupCandidates(ctx, gitSvc, cfg, stderr)
	if err != nil {
		return CleanupSummary{}, err
	}
	if len(candidates) == 0 {
		if !jsonOutput {
			fmt.Fprintln(stderr, "Nothing to clean up.")
		}
		return CleanupSummary{DryRun: opts.DryRun}, nil
	}

	selected := candidates
	if !all {
		selected, err = promptCleanupSelection(candidates, stdin, stderr)
		if err != nil {
			return CleanupSummary{}, err
		}
		if len(selected) == 0 {
			fmt.Fprintln(stderr, "Cleanup cancelled.")
			return CleanupSummary{}, nil
		}
	}

	result := executeCleanup(ctx, gitSvc, cfg, repoDir, selected, opts, stderr)
	summary := CleanupSummary{
		DryRun:    opts.DryRun,
		Worktrees: result.worktrees,
		Branches:  result.branches,
		Orphans:   result.orphans,
		Skipped:   result.skipped,
		Failures:  result.failures,
		Items:     result.items,
	}
	if opts.DryRun && !jsonOutput {
		for _, item := range result.items {
			action := "Would remove"
			if item.Skipped {
				action = "Would skip (" + item.SkipReason + ")"
			}
			if item.Failed {
				action = "Cannot remove (" + item.Error + ")"
			}
			fmt.Fprintln(stderr, strings.TrimSpace(fmt.Sprintf("%s %s %s %s", action, item.Kind, item.Path, item.Branch)))
		}
	} else if !jsonOutput {
		fmt.Fprintln(stderr, formatCleanupResult(result))
	}
	if result.failures > 0 {
		return summary, fmt.Errorf("cleanup completed with %d failure(s)", result.failures)
	}
	return summary, nil
}

func findCleanupCandidates(
	ctx context.Context,
	gitSvc cleanupGitService,
	cfg *config.AppConfig,
	stderr io.Writer,
) ([]cleanupCandidate, string, error) {
	worktrees, err := gitSvc.GetWorktrees(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get worktrees: %w", err)
	}

	if !cfg.DisablePR {
		for _, wt := range worktrees {
			if wt == nil || wt.IsMain {
				continue
			}
			pr, fetchErr := gitSvc.FetchPRForWorktreeWithError(ctx, wt.Path)
			if fetchErr != nil {
				fmt.Fprintf(stderr, "Warning: failed to inspect PR/MR for %s: %v\n", wt.Branch, fetchErr)
				continue
			}
			wt.PR = pr
		}
	}

	mainBranch := gitSvc.GetMainBranch(ctx)
	mergedBranches := gitSvc.GetMergedBranches(ctx, mainBranch)
	pruneCandidates := appservices.FindPruneCandidates(worktrees, mergedBranches, cfg.PruneStaleBranches)

	candidates := make([]cleanupCandidate, 0, len(pruneCandidates))
	for _, candidate := range pruneCandidates {
		kind := cleanupWorktree
		if candidate.Worktree == nil {
			kind = cleanupBranch
		}
		candidates = append(candidates, cleanupCandidate{
			kind:     kind,
			worktree: candidate.Worktree,
			branch:   candidate.Branch,
			source:   candidate.Source,
		})
	}

	repoDir := cleanupRepoWorktreeDir(ctx, gitSvc, cfg)
	for _, orphanPath := range findCleanupOrphans(repoDir, worktrees) {
		candidates = append(candidates, cleanupCandidate{
			kind:       cleanupOrphan,
			orphanPath: orphanPath,
		})
	}

	slices.SortFunc(candidates, func(a, b cleanupCandidate) int {
		return strings.Compare(a.sortKey(), b.sortKey())
	})
	return candidates, repoDir, nil
}

func cleanupRepoWorktreeDir(ctx context.Context, gitSvc cleanupGitService, cfg *config.AppConfig) string {
	if IsRepoLocal(cfg.WorktreeDir, gitSvc.GetMainWorktreePath(ctx)) {
		return cfg.WorktreeDir
	}
	return filepath.Join(cfg.WorktreeDir, gitSvc.ResolveRepoName(ctx))
}

func findCleanupOrphans(repoDir string, worktrees []*models.WorktreeInfo) []string {
	validPaths := make(map[string]struct{}, len(worktrees))
	for _, wt := range worktrees {
		if wt != nil {
			validPaths[normaliseCleanupPath(wt.Path)] = struct{}{}
		}
	}
	if len(validPaths) == 0 {
		return nil
	}

	entries, err := os.ReadDir(repoDir)
	if err != nil {
		return nil
	}

	orphans := make([]string, 0)
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := filepath.Join(repoDir, entry.Name())
		if _, ok := validPaths[normaliseCleanupPath(path)]; !ok {
			orphans = append(orphans, path)
		}
	}
	slices.Sort(orphans)
	return orphans
}

func normaliseCleanupPath(path string) string {
	// Registrations can outlive the directory. Resolve the existing ancestors
	// so a symlinked root still matches a missing nested worktree.
	path = filepath.Clean(path)
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	suffix := ""
	for {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Join(resolved, suffix)
		}
		parent := filepath.Dir(path)
		if parent == path {
			return filepath.Join(path, suffix)
		}
		suffix = filepath.Join(filepath.Base(path), suffix)
		path = parent
	}
}

func promptCleanupSelection(candidates []cleanupCandidate, stdin io.Reader, stderr io.Writer) ([]cleanupCandidate, error) {
	fmt.Fprintln(stderr, "Cleanup candidates:")
	fmt.Fprintln(stderr)
	for i, candidate := range candidates {
		fmt.Fprintf(stderr, "  [%d] %s\n", i+1, candidate.description())
	}
	fmt.Fprintln(stderr)
	fmt.Fprintf(stderr, "Select items (for example 1,3-5 or all; Enter cancels): ")

	scanner := bufio.NewScanner(stdin)
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("failed to read cleanup selection: %w", err)
		}
		return nil, nil
	}

	selection := strings.TrimSpace(scanner.Text())
	if selection == "" {
		return nil, nil
	}
	indices, err := parseCleanupSelection(selection, len(candidates))
	if err != nil {
		return nil, err
	}

	selected := make([]cleanupCandidate, 0, len(indices))
	for _, index := range indices {
		candidate := candidates[index-1]
		if candidate.kind == cleanupOrphan && !emptyDirectory(candidate.orphanPath) {
			fmt.Fprintf(stderr, "Delete %q and all its contents? Type yes to confirm: ", candidate.orphanPath)
			candidate.confirmed = scanner.Scan() && strings.TrimSpace(scanner.Text()) == "yes"
		}
		selected = append(selected, candidate)
	}
	return selected, nil
}

func parseCleanupSelection(selection string, itemCount int) ([]int, error) {
	selection = strings.TrimSpace(strings.ToLower(selection))
	if selection == "all" || selection == "*" {
		indices := make([]int, itemCount)
		for i := range itemCount {
			indices[i] = i + 1
		}
		return indices, nil
	}

	seen := make(map[int]struct{})
	for _, part := range strings.Split(selection, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("invalid cleanup selection %q", selection)
		}

		start, end, isRange, err := parseCleanupRange(part)
		if err != nil {
			return nil, err
		}
		if !isRange {
			end = start
		}
		if start < 1 || end > itemCount {
			return nil, fmt.Errorf("selection %q is out of range (must be 1-%d)", part, itemCount)
		}
		for index := start; index <= end; index++ {
			seen[index] = struct{}{}
		}
	}

	indices := make([]int, 0, len(seen))
	for index := range seen {
		indices = append(indices, index)
	}
	slices.Sort(indices)
	return indices, nil
}

func parseCleanupRange(part string) (start, end int, isRange bool, err error) {
	if !strings.Contains(part, "-") {
		value, convErr := strconv.Atoi(part)
		if convErr != nil {
			return 0, 0, false, fmt.Errorf("invalid cleanup selection %q", part)
		}
		return value, value, false, nil
	}

	bounds := strings.Split(part, "-")
	if len(bounds) != 2 {
		return 0, 0, false, fmt.Errorf("invalid cleanup range %q", part)
	}
	start, err = strconv.Atoi(strings.TrimSpace(bounds[0]))
	if err != nil {
		return 0, 0, false, fmt.Errorf("invalid cleanup range %q", part)
	}
	end, err = strconv.Atoi(strings.TrimSpace(bounds[1]))
	if err != nil || start > end {
		return 0, 0, false, fmt.Errorf("invalid cleanup range %q", part)
	}
	return start, end, true, nil
}

func executeCleanup(
	ctx context.Context,
	gitSvc cleanupGitService,
	cfg *config.AppConfig,
	repoDir string,
	candidates []cleanupCandidate,
	opts CleanupOptions,
	stderr io.Writer,
) cleanupResult {
	silent := opts.JSON
	if !opts.DryRun {
		gitSvc.RunGit(ctx, []string{"git", "worktree", "prune"}, "", []int{0}, true, true)
	}
	active := appservices.ActiveAgentDirs(cfg.AgentProcessScan)
	result := cleanupResult{}
	for _, candidate := range candidates {
		switch candidate.kind {
		case cleanupWorktree:
			if appservices.ContainsWorktreePath(candidate.worktree.Path, active) {
				appendSkippedCleanupItem(&result, candidate, "active agent session")
				continue
			}
			if candidate.worktree.Locked {
				appendSkippedCleanupItem(&result, candidate, "locked worktree")
				continue
			}
			hasChanges, err := cleanupWorktreeHasUncommittedChanges(ctx, gitSvc, candidate.worktree.Path)
			if err != nil {
				appendSkippedCleanupItem(&result, candidate, "could not verify worktree status")
				if !silent {
					fmt.Fprintf(stderr, "Warning: skipped worktree %s because its status could not be verified: %v\n", candidate.worktree.Path, err)
				}
				continue
			}
			if hasChanges {
				appendSkippedCleanupItem(&result, candidate, "uncommitted changes")
				continue
			}

			if opts.DryRun {
				result.worktrees++
				result.items = append(result.items, CleanupItem{Kind: CleanupKindWorktree, Path: candidate.worktree.Path, Branch: candidate.branch, Source: candidate.source})
				continue
			}
			runCleanupTerminateCommands(ctx, gitSvc, cfg, candidate.worktree, silent, stderr)
			removed := gitSvc.RunCommandChecked(
				ctx,
				[]string{"git", "worktree", "remove", candidate.worktree.Path},
				"",
				fmt.Sprintf("Failed to remove worktree %s", candidate.worktree.Path),
			)
			branchDeleted := removed && gitSvc.RunCommandChecked(
				ctx,
				[]string{"git", "branch", "-D", candidate.branch},
				"",
				fmt.Sprintf("Failed to delete branch %s", candidate.branch),
			)
			if removed {
				closeHerdrWorkspaces(ctx, candidate.worktree.Path, silent, stderr)
			}
			item := CleanupItem{
				Kind:          CleanupKindWorktree,
				Path:          candidate.worktree.Path,
				Branch:        candidate.branch,
				Source:        candidate.source,
				BranchDeleted: branchDeleted,
			}
			if removed && branchDeleted {
				result.worktrees++
			} else {
				result.failures++
				item.Failed = true
				item.Error = worktreeCleanupError(removed)
			}
			result.items = append(result.items, item)
		case cleanupBranch:
			deleted := opts.DryRun || gitSvc.RunCommandChecked(
				ctx,
				[]string{"git", "branch", "-D", candidate.branch},
				"",
				fmt.Sprintf("Failed to delete branch %s", candidate.branch),
			)
			item := CleanupItem{
				Kind:          CleanupKindBranch,
				Branch:        candidate.branch,
				Source:        candidate.source,
				BranchDeleted: deleted && !opts.DryRun,
			}
			if deleted {
				result.branches++
			} else {
				result.failures++
				item.Failed = true
				item.Error = fmt.Sprintf("failed to delete branch %s", candidate.branch)
			}
			result.items = append(result.items, item)
		case cleanupOrphan:
			item := CleanupItem{
				Kind: CleanupKindOrphan,
				Path: candidate.orphanPath,
			}
			if !SafeCleanupOrphan(candidate.orphanPath, repoDir, gitSvc.GetWorktreeRefs(ctx)) {
				fmt.Fprintf(stderr, "Warning: skipped orphaned directory %s because it could not be revalidated safely\n", candidate.orphanPath)
				result.failures++
				item.Failed = true
				item.Error = "could not be revalidated safely"
				result.items = append(result.items, item)
				continue
			}
			if appservices.ContainsWorktreePath(candidate.orphanPath, active) {
				item.SkipReason = "active agent session"
			} else if !candidate.confirmed && !emptyDirectory(candidate.orphanPath) {
				item.SkipReason = "non-empty directory requires confirmation"
			}
			if item.SkipReason != "" {
				item.Skipped = true
				result.skipped++
				result.items = append(result.items, item)
				continue
			}
			if opts.DryRun {
				result.orphans++
				result.items = append(result.items, item)
				continue
			}
			remove := os.Remove
			if candidate.confirmed {
				remove = os.RemoveAll
			}
			if err := remove(candidate.orphanPath); err != nil {
				fmt.Fprintf(stderr, "Warning: failed to remove orphaned directory %s: %v\n", candidate.orphanPath, err)
				result.failures++
				item.Failed = true
				item.Error = err.Error()
			} else {
				result.orphans++
				closeHerdrWorkspaces(ctx, candidate.orphanPath, silent, stderr)
			}
			result.items = append(result.items, item)
		}
	}
	return result
}

func appendSkippedCleanupItem(result *cleanupResult, candidate cleanupCandidate, reason string) {
	result.skipped++
	result.items = append(result.items, CleanupItem{
		Kind:       CleanupKindWorktree,
		Path:       candidate.worktree.Path,
		Branch:     candidate.branch,
		Source:     candidate.source,
		Skipped:    true,
		SkipReason: reason,
	})
}

func cleanupWorktreeHasUncommittedChanges(ctx context.Context, gitSvc cleanupGitService, path string) (bool, error) {
	output, err := gitSvc.RunGitWithCombinedOutput(
		ctx,
		[]string{"git", "status", "--porcelain", "--untracked-files=all", "--ignore-submodules=none"},
		path,
		nil,
	)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(output)) != "", nil
}

// worktreeCleanupError describes which step of a worktree cleanup failed.
func worktreeCleanupError(removed bool) string {
	if !removed {
		return "removal failed, branch retained. Check git worktree list before retrying"
	}
	return "worktree removed, check the remaining branch with git branch"
}

func runCleanupTerminateCommands(
	ctx context.Context,
	gitSvc cleanupGitService,
	cfg *config.AppConfig,
	wt *models.WorktreeInfo,
	silent bool,
	stderr io.Writer,
) {
	var lazyCtxProvider func() appservices.LazyWorktreeContext
	if !cfg.DisablePR {
		lazyCtxProvider = func() appservices.LazyWorktreeContext {
			return lazyWorktreeContextForWorktree(ctx, gitSvc, wt)
		}
	}
	if err := runTerminateCommands(ctx, gitSvc, cfg, wt.Branch, wt.Path, lazyCtxProvider, silent); err != nil {
		fmt.Fprintf(stderr, "Warning: terminate commands failed for %s: %v\n", wt.Branch, err)
	}
}

func emptyDirectory(path string) bool {
	dir, err := os.Open(path) // #nosec G304 -- inspect a candidate directory without reading its files
	if err != nil {
		return false
	}
	defer func() { _ = dir.Close() }()
	_, err = dir.Readdirnames(1)
	return err == io.EOF
}

// SafeCleanupOrphan checks a direct child against fresh Git registrations,
// including nested worktrees which must never be removed with their parent.
func SafeCleanupOrphan(path, repoDir string, refs []*models.WorktreeInfo) bool {
	if len(refs) == 0 {
		return false
	}
	normalisedPath := normaliseCleanupPath(path)
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	for _, ref := range refs {
		if ref == nil || ref.Path == "" {
			return false
		}
		registered := normaliseCleanupPath(ref.Path)
		if registered == normalisedPath || strings.HasPrefix(registered, normalisedPath+string(filepath.Separator)) {
			return false
		}
	}

	rel, err := filepath.Rel(normaliseCleanupPath(repoDir), normalisedPath)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return filepath.Dir(rel) == "."
}

func (c cleanupCandidate) sortKey() string {
	switch c.kind {
	case cleanupWorktree:
		return "0:" + strings.ToLower(c.branch)
	case cleanupBranch:
		return "1:" + strings.ToLower(c.branch)
	default:
		return "2:" + strings.ToLower(c.orphanPath)
	}
}

func (c cleanupCandidate) description() string {
	switch c.kind {
	case cleanupWorktree:
		status := sourceDescription(c.source)
		if cleanupWorktreeInfoHasUncommittedChanges(c.worktree) {
			status += "; HAS UNCOMMITTED CHANGES (will be skipped)"
		}
		return fmt.Sprintf("worktree %s (branch %s; %s)", filepath.Base(c.worktree.Path), c.branch, status)
	case cleanupBranch:
		return fmt.Sprintf("branch %s (merged, no worktree)", c.branch)
	default:
		return fmt.Sprintf("orphaned directory %s", c.orphanPath)
	}
}

func cleanupWorktreeInfoHasUncommittedChanges(wt *models.WorktreeInfo) bool {
	return wt != nil && (wt.Dirty || wt.Untracked > 0 || wt.Modified > 0 || wt.Staged > 0)
}

func sourceDescription(source string) string {
	switch source {
	case "pr":
		return "PR/MR merged"
	case "git":
		return "branch merged"
	default:
		return "PR/MR and branch merged"
	}
}

func formatCleanupResult(result cleanupResult) string {
	parts := make([]string, 0, 4)
	var wtLines []string
	var skippedLines []string
	if result.worktrees > 0 {
		parts = append(parts, fmt.Sprintf("%d merged %s removed", result.worktrees, pluralise(result.worktrees, "worktree", "worktrees")))
		for _, item := range result.items {
			if item.Kind == CleanupKindWorktree && !item.Failed && !item.Skipped {
				name := filepath.Base(item.Path)
				if name != item.Branch {
					wtLines = append(wtLines, fmt.Sprintf("  • %s (%s)", name, item.Branch))
				} else {
					wtLines = append(wtLines, fmt.Sprintf("  • %s", name))
				}
			}
		}
	}
	if result.skipped > 0 {
		label := pluralise(result.skipped, "merged worktree", "merged worktrees")
		if slices.ContainsFunc(result.items, func(i CleanupItem) bool { return i.Kind == CleanupKindOrphan && i.Skipped }) {
			label = pluralise(result.skipped, "item", "items")
		}
		parts = append(parts, fmt.Sprintf("%d %s skipped", result.skipped, label))
		for _, item := range result.items {
			if item.Skipped {
				name := filepath.Base(item.Path)
				skippedLines = append(skippedLines, fmt.Sprintf("  • %s (%s)", name, item.SkipReason))
			}
		}
	}
	if result.branches > 0 {
		parts = append(parts, fmt.Sprintf("%d stale %s deleted", result.branches, pluralise(result.branches, "branch", "branches")))
	}
	if result.orphans > 0 {
		parts = append(parts, fmt.Sprintf("%d orphaned %s removed", result.orphans, pluralise(result.orphans, "directory", "directories")))
	}
	if result.failures > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", result.failures, pluralise(result.failures, "failure", "failures")))
	}
	if len(parts) == 0 {
		return "Nothing was cleaned up."
	}
	msg := "Cleanup complete: " + strings.Join(parts, ", ") + "."
	detailLines := slices.Concat(wtLines, skippedLines)
	for _, item := range result.items {
		if item.Failed {
			detailLines = append(detailLines, fmt.Sprintf("  • %s %s (%s)", item.Path, item.Branch, item.Error))
		}
	}
	if len(detailLines) > 0 {
		msg += "\n" + strings.Join(detailLines, "\n")
	}
	return msg
}

func pluralise(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}
