// Package models defines the data objects shared across lazyworktree packages.
package models

import (
	"net/url"
	"strings"
	"time"
)

// CommitFile represents a file changed in a commit.
type CommitFile struct {
	Filename   string
	ChangeType string // A=Added, M=Modified, D=Deleted, R=Renamed, C=Copied
	OldPath    string // For renames: the original path
}

// PRInfo captures the relevant metadata for a pull request.
type PRInfo struct {
	Number          int
	State           string
	Title           string
	Body            string // For branch_name_script input
	URL             string
	Branch          string // Branch name (headRefName for GitHub, source_branch for GitLab)
	BaseBranch      string // Base branch name (baseRefName for GitHub, target_branch for GitLab)
	Author          string // PR/MR author username
	AuthorName      string // PR/MR author full name
	AuthorAvatarURL string // PR/MR author avatar URL
	AuthorIsBot     bool   // Whether the author is a bot
	IsDraft         bool   // Whether the PR is a draft
	CIStatus        string // Computed CI status: "success", "failure", "pending", "none"
}

// EnsureAuthorAvatarURL backfills AuthorAvatarURL from the author login for
// github.com pull requests when it is missing. This recovers PR data restored
// from an older on-disk cache written before avatar URLs were persisted.
func (p *PRInfo) EnsureAuthorAvatarURL() {
	if p == nil || strings.TrimSpace(p.AuthorAvatarURL) != "" {
		return
	}
	login := strings.TrimSpace(p.Author)
	if login == "" {
		return
	}
	if u, err := url.Parse(p.URL); err == nil && strings.EqualFold(u.Hostname(), "github.com") {
		p.AuthorAvatarURL = "https://github.com/" + login + ".png?size=64"
	}
}

// Review states reported for a PR/MR reviewer.
const (
	ReviewStateApproved         = "APPROVED"
	ReviewStateChangesRequested = "CHANGES_REQUESTED"
	ReviewStateCommented        = "COMMENTED"
	ReviewStateDismissed        = "DISMISSED"
)

// PRReviewer captures a reviewer who submitted a review on a PR/MR.
type PRReviewer struct {
	Login     string
	Name      string
	AvatarURL string
	IsBot     bool
	State     string
}

// PRReviewerSummary pairs the reviewer count reported by the forge with the
// reviewers whose identity could be resolved. The two differ when a review was
// submitted by a since-deleted account, or when the forge reports more reviews
// than the page we requested.
type PRReviewerSummary struct {
	Total     int
	Reviewers []*PRReviewer
}

// IssueInfo captures the relevant metadata for an issue.
type IssueInfo struct {
	Number      int
	State       string
	Title       string
	Body        string // For branch_name_script input
	URL         string
	Author      string // Issue author username
	AuthorName  string // Issue author full name
	AuthorIsBot bool   // Whether the author is a bot
}

// CICheck represents a single CI check/job status.
type CICheck struct {
	Name       string    // Name of the check/job
	Status     string    // Status: "completed", "in_progress", "queued", "pending"
	Conclusion string    // Conclusion: "success", "failure", "skipped", "cancelled", etc.
	Link       string    // URL to the check details page
	StartedAt  time.Time // When the check started (zero if not available)
}

// WorktreeInfo summarizes the information for a git worktree.
type WorktreeInfo struct {
	Path           string
	Branch         string
	IsMain         bool
	Locked         bool
	Prunable       bool
	Dirty          bool
	Ahead          int
	Behind         int
	Unpushed       int // Commits not on any remote (for branches without upstream)
	HasUpstream    bool
	UpstreamBranch string // The upstream branch name (e.g., "origin/main" or "chmouel/feature-branch")
	LastActive     string
	LastActiveTS   int64
	LastSwitchedTS int64 // Unix timestamp of last UI access/switch
	PR             *PRInfo
	PRFetchError   string // Stores error message if PR fetch failed
	PRFetchStatus  string // "not_fetched", "fetching", "loaded", "error", "no_pr"
	Untracked      int
	Modified       int
	Staged         int
	Divergence     string
}

// WorktreeNote stores user-authored metadata for a worktree.
type WorktreeNote struct {
	Note        string   `json:"note,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	Color       string   `json:"color,omitempty"`
	Bold        bool     `json:"bold,omitempty"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	UpdatedAt   int64    `json:"updated_at"`
}

// NormalizeTags trims tags and drops empty entries whilst preserving order.
func NormalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}

	normalized := make([]string, 0, len(tags))
	for _, tag := range tags {
		trimmed := strings.TrimSpace(tag)
		if trimmed == "" {
			continue
		}
		normalized = append(normalized, trimmed)
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

// IsEmpty returns true when every user-visible field is blank (after trimming whitespace).
func (w WorktreeNote) IsEmpty() bool {
	return strings.TrimSpace(w.Note) == "" && strings.TrimSpace(w.Icon) == "" && strings.TrimSpace(w.Color) == "" && strings.TrimSpace(w.Description) == "" && len(NormalizeTags(w.Tags)) == 0 && !w.Bold
}

const (
	// LastSelectedFilename stores the last worktree selection for a repo.
	LastSelectedFilename = ".last-selected"
	// CacheFilename stores cached worktree metadata for faster loads.
	CacheFilename = ".worktree-cache.json"
	// CommandHistoryFilename stores the command history for the ! command.
	CommandHistoryFilename = ".command-history.json"
	// AccessHistoryFilename stores worktree access timestamps for sorting.
	AccessHistoryFilename = ".worktree-access.json"
	// CommandPaletteHistoryFilename stores command palette usage history for MRU sorting.
	CommandPaletteHistoryFilename = ".command-palette-history.json"
	// WorktreeNotesFilename stores per-worktree annotations.
	WorktreeNotesFilename = ".worktree-notes.json"
)

// PR fetch status values for WorktreeInfo.PRFetchStatus field.
const (
	PRFetchStatusNotFetched = "not_fetched" // PR data has not been fetched yet
	PRFetchStatusFetching   = "fetching"    // PR data is currently being fetched
	PRFetchStatusLoaded     = "loaded"      // PR data was successfully loaded
	PRFetchStatusError      = "error"       // PR fetch encountered an error
	PRFetchStatusNoPR       = "no_pr"       // No PR exists for this branch
)

// WorktreeAdd is a `git worktree add` command that an integration may take
// over. Ref is the commit-ish to check out, or the start point of NewBranch;
// Dir is the directory git runs in.
type WorktreeAdd struct {
	Path      string
	Ref       string
	NewBranch string
	Track     bool
	Dir       string
}
