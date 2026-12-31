package screen

import (
	"fmt"
	"sort"
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/chmouel/lazyworktree/internal/config"
	"github.com/chmouel/lazyworktree/internal/theme"
)

// HelpScreen renders searchable documentation for the app controls.
type HelpScreen struct {
	Viewport    viewport.Model
	Width       int
	Height      int
	FullText    []string
	SearchInput textinput.Model
	Searching   bool
	SearchQuery string
	Thm         *theme.Theme
	ShowIcons   bool
}

const (
	helpDefaultWidth  = 80
	helpDefaultHeight = 30
	helpMinWidth      = 60
	helpMinHeight     = 20
	helpMarginX       = 4
	helpMarginY       = 6
)

func helpDimensions(maxWidth, maxHeight int) (int, int) {
	width := helpDefaultWidth
	height := helpDefaultHeight

	if maxWidth > 0 {
		width = max(helpMinWidth, maxWidth-helpMarginX)
	}
	if maxHeight > 0 {
		height = max(helpMinHeight, maxHeight-helpMarginY)
	}

	return width, height
}

// NewHelpScreen initializes help content with the available screen size.
func NewHelpScreen(maxWidth, maxHeight int, customCommands config.CustomCommandsConfig, keybindings config.KeybindingsConfig, thm *theme.Theme, showIcons bool) *HelpScreen {
	helpTextTemplate := `{{HELP_TITLE}}LazyWorktree Help Guide

**{{HELP_NAV}}Navigation**
- j / {{ARROW_DOWN}}: Move cursor down in lists and menus
- k / {{ARROW_UP}}: Move cursor up in lists and menus
- 1 / 2 / 3 / 4 / 5 / 6: Switch to pane (or toggle zoom if already focused)
- h / l: Shrink / Grow worktree pane
- [ / ]: Previous / Next pane
- Tab: Cycle to next pane
- L: Toggle layout (default / top / compact)
- Esc: Clear active filter, or return to the worktrees pane in compact mode
- Enter: Jump to selected worktree (exit and cd)
- q: Quit application

**{{HELP_STATUS_PANE}}Info Pane (when focused)**
- j / k: Scroll info content
- n / p: Navigate CI checks (when visible)
- Enter: Open selected CI check URL in browser
- PR number in the info panel is clickable in terminals that support OSC-8 hyperlinks
- PR/MR author and reviewer avatars can appear in the info panel on terminals with a native graphics protocol (Kitty, Ghostty, iTerm2, WezTerm, Sixel) when avatar_badges is enabled
- Reviewers who have submitted a review on the PR/MR are listed with their decision, unless pr_reviewers is set to never
- Ctrl+v: View selected CI check logs in pager (when CI check is selected)

**Notes Pane (pane 5, visible when worktree has a note)**
- j / k: Scroll notes content
- Ctrl+D / Ctrl+U: Half page down / up
- g / G: Jump to top / bottom
- i: Edit current note
- 5: Focus notes pane (or toggle zoom if already focused)
- Tab reaches pane 5 before the final agent sessions pane when both are visible

**Agent Sessions Pane (pane 6, visible when sessions exist)**
- j / k: Move between matching Claude / Codex / Copilot / pi sessions
- Ctrl+D / Ctrl+U: Half page down / up
- g / G: Jump to top / bottom
- A: Toggle between active sessions only and all matching sessions
- 6: Focus agent sessions pane (or toggle zoom if already focused)
- When no active session is open, pressing 6 reveals recent and historical matching sessions
- Tab includes pane 6 at the end of the cycle when visible
- Run lazyworktree setup-hooks to install Claude Code, Codex CLI, and Copilot CLI lifecycle hooks for precise, low-cost status tracking, including questions awaiting your input

**{{HELP_CI_CHECKS}}Git Status Pane (when focused)**
- j / k: Navigate files and directories
- Enter: Toggle directory collapse or show file diff (opens an image preview for .png, .jpg, .jpeg, .gif files; Tab cycles Before/After, d opens the text diff, q/Esc closes)
- e: Open selected file in editor
- d: Show full diff (all files) in pager
- s: Stage/unstage selected file or directory
- D: Delete selected file or directory (with confirmation)
- c: Commit changes (subject + body screen; Ctrl+X opens external editor when configured)
- C: Commit changes using git editor
- Ctrl+{{ARROW_LEFT}} / {{ARROW_RIGHT}}: Jump to previous / next folder
- f: Filter files
- /: Search file or directory names
- Ctrl+D / Space: Half page down
- Ctrl+U: Half page up
- PageUp / PageDown: Half page up/down

**{{HELP_LOG}}Commit Pane**
- j / k: Move between commits
- Ctrl+J: Next commit and open file tree
- Enter: Open commit file tree (browse changed files)
- d: Show full commit diff in pager
- C: Cherry-pick commit to another worktree
- /: Search commit titles

Commit Status Indicators:
- {{UNPUSHED}} (red): Unpushed commits have not reached the remote
- {{UNMERGED}} (yellow): Pushed but not merged into the main branch

**{{HELP_COMMIT_TREE}}Commit File Tree (viewing files in a commit)**
- j / k: Navigate files and directories
- Enter: Toggle directory or show file diff
- d: Show full commit diff in pager
- f: Filter files by name
- /: Search files (incremental)
- n / N: Next / previous search match
- Ctrl+D / Space: Half page down
- Ctrl+U: Half page up
- g / G: Jump to top / bottom
- q / Esc: Return to commit log

**{{HELP_WORKTREE_ACTIONS}}Worktree Actions**
- c: Create new worktree (branch, commit, PR/MR, issue, or custom)
- Create from current: supply an explicit name or leave empty for auto-generation
- Create from PR/MR: worktree name is generated from the PR template/script; branch name uses the PR branch when you are the author, otherwise uses the generated name
- Create from PR/MR or issue can auto-add a note when worktree_note_script is configured
- Existing local branch: choose to checkout the branch or create a new one based on it
- Tab / Shift+Tab: Move focus to the "Include current file changes" checkbox
- Space: Toggle "Include current file changes"
- e: Edit worktree metadata (description, colour, notes, icon, tags)
- Command palette: Set worktree colour (picker plus Custom for hex, supported named colours, or 256 indices; stored in notes/frontmatter)
- Command palette: Worktree notes and Set worktree icon remain available without default direct shortcuts
- Note viewer: j/k scroll, Ctrl+D/Ctrl+U half-page, g/G top/bottom, e edit, E edit in external editor, q/Esc close
- Note editor: Ctrl+S saves, Ctrl+X opens in external editor, Enter adds a new line, Esc cancels
- Command palette: Set worktree description, a short label that replaces the directory name in the worktree list
- Command palette: Set worktree tags (type comma-separated labels such as "bug,frontend,urgent" and toggle existing tags in the same editor)
- Tags appear as coloured badges after the worktree name. The Info pane shows them when present, and they remain searchable and filterable.
- Command palette: Browse by worktree tags (shows existing tags with counts and filters by an exact tag:<name>)
- T: Open Taskboard (grouped by worktree from markdown checkbox notes)
- Taskboard: a adds a new task, Enter/Space toggles selected checkbox task, f filters tasks, q/Esc closes
- Worktrees with non-empty notes show a note marker beside the name
- worktree_notes_path can store notes in one shared JSON file with repo-relative keys for easier synchronisation
- worktree_note_type: splitted stores each note as an individual markdown file with YAML frontmatter at a template path
- In the Info pane, notes render Markdown for headings, bold text, inline code, lists, quotes, links, and fenced code blocks
- Standalone local Markdown image lines (.png, .jpg, .jpeg, .gif) render inline in the note viewer on image-capable terminals
- Uppercase note tags such as TODO, FIXME, or WARNING: are highlighted with icons outside fenced code blocks; lowercase tags are left unchanged
- Worktree filter: use tag:<name> for exact tag matches
- m: Rename selected worktree
- D: Delete selected worktree
- A: Absorb worktree into main (merge or rebase based on configuration, then delete)
- Preview removals with lazyworktree cleanup --dry-run. Cleanup protects active agents and asks before deleting non-empty unregistered directories.
- Preview moves into worktree_dir with lazyworktree adopt --dry-run
- Print agent instructions with lazyworktree skill or install with lazyworktree skill install --agent codex (or claude)
- CLI: lazyworktree absorb <worktree> integrates a clean worktree into main. Use --no-branch to keep its branch.
- X: Prune merged worktrees and stale branches (auto-refreshes PR data; enable prune_stale_branches to include merged branches without worktrees)
- !: Run arbitrary shell command in selected worktree

**{{HELP_BRANCH_NAMING}}Branch Naming**
Special characters in branch names are automatically converted to hyphens for compatibility with Git and terminal multiplexers. Examples:
- "feature.new" becomes "feature-new"
- "bug fix here" becomes "bug-fix-here"
- "path/to/branch" becomes "path-to-branch"
Supported: Letters (a-z, A-Z), numbers (0-9), and hyphens (-). See help for full details.

**{{HELP_VIEWING_TOOLS}}Viewing & Tools**
- d: Show diff in pager (worktree or commit)
- o: Open in browser (PR/MR if available, branch page otherwise, or repository for the main branch)
- g: Open LazyGit (or go to top in diff pane)
- =: Toggle zoom for focused pane
- y: Copy to clipboard (context-aware: path in worktrees pane, file path in status pane, SHA in log pane; uses OSC52, works over SSH)
- Y: Copy selected worktree branch name to clipboard
- : / F1 / Ctrl+P: Command Palette
- Command palette: Open commit screen (for staged changes, or prompt to stage all)
- Commit screen: Ctrl+G opens it from anywhere, and c opens it from the status pane; subject stays on the first line, body below; Tab switches field, Enter moves from subject to body, Ctrl+S saves, Ctrl+O auto-generates, Ctrl+X opens the external editor when configured
- Custom commands prefixed with _: appear in the command palette only
- CLI automation: use lazyworktree cleanup (which skips registered worktrees with uncommitted changes), lazyworktree doctor --json, lazyworktree worktrees resolve, and lazyworktree describe from the shell
- ?: Show this help

**{{HELP_REPO_OPS}}Repository Operations**
- r: Refresh worktree list (also refreshes PR/MR/CI for current worktree on GitHub/GitLab)
- R: Fetch all remotes
- S: Synchronise with upstream (git pull, then git push, current branch only, requires a clean worktree, honours merge_method)
- P: Push to upstream branch (current branch only, requires a clean worktree, prompts to set upstream when missing)
- v: View CI checks (opens selection screen)
- Enter: Open selected CI job in browser (within CI check selection screen)
- Ctrl+v: View selected CI check logs in pager (within CI check selection screen, or in status pane when CI check is selected)
- Ctrl+r: Restart selected CI job (GitHub Actions only, within CI check selection screen)
- s: Cycle sort (Path / Last Active / Last Switched)

**{{HELP_BACKGROUND_REFRESH}}Background Refresh**
- Configured via auto_refresh and refresh_interval in the configuration file

**Pane Sizes**
- layout_sizes: adjust pane proportions (worktrees, info, git_status, commit, agent_sessions, notes)
- Values are relative weights (1–100), normalised at computation time
- Focus-based dynamic resizing applies on top of the configured baseline

**{{HELP_TIPS}}Tips & Shortcuts**
{{HELP_TIP_LINES}}

**{{HELP_CONFIGURATION}}Herdr**
- Commands with a 'herdr' section open a workspace or session per worktree
- Inside Herdr, workspace mode focuses the workspace in place
- Workspaces nest under their repository in the Herdr sidebar (set 'worktree_group: false' to disable)
- Deleting a worktree closes its Herdr workspaces in every running session
- 'worktree_copy_on_write: true' shares matching files on supported macOS and Linux filesystems when Git creates a worktree
- 'use_herdr_for_workspace_create: true' lets Herdr create new worktrees; 'herdr_workspace_create_layout' names a key whose layout is applied after init
- On the trust prompt for a new worktree, Cancel Setup keeps the worktree but skips its commands and layout
- A workspace in another Herdr session shows attach instructions, because Herdr cannot switch sessions from inside a running client

**{{HELP_CONFIGURATION}}Container Execution**
- Custom commands support OCI container execution via docker or podman
- Add a 'container' section with 'image' to your custom command config
- The worktree is automatically mounted to /workspace inside the container
- Runtime is auto-detected (podman preferred over docker)
- Works with direct execution, tmux/zellij/herdr, pager, and terminal tabs
- Additional mounts, environment variables, extra arguments, args, and interactive mode are supported
- The command field becomes the container entrypoint; use 'args' to pass arguments after the image
- Set 'interactive: true' in the container section to allocate a TTY

**{{HELP_FILTERING_SEARCH}}Filtering & Search**
- f: Filter focused pane
- Selection menus: press f to show the filter, Esc returns to the list
- /: Search focused pane (incremental)
- Alt+N / Alt+P: Move selection and fill filter input
- {{ARROW_UP}} / {{ARROW_DOWN}}: Move selection (filter active, no fill)
- Ctrl+J / Ctrl+K: Same as above
- Home / End: Jump to first / last item

Search Mode:
- Type: Jump to first matching item
- n / N: Next / previous match
- Enter: Close search
- Esc: Clear search

**{{HELP_STATUS_INDICATORS}}Status Indicators**
- -: Clean and synchronised with remote
- {{STATUS_DIRTY}}: Uncommitted changes (dirty)
- {{STATUS_AHEAD}}N: Ahead of remote by N commits
- {{STATUS_BEHIND}}N: Behind remote by N commits
- {{STATUS_DIRTY}} {{STATUS_AHEAD}}N: Dirty and ahead by N commits

Commit Log Indicators:
- {{UNPUSHED}} (red): Unpushed commit (not on remote)
- {{UNMERGED}} (yellow): Unmerged commit (pushed but not in main)

**{{HELP_HELP_NAVIGATION}}Help Navigation**
- /: Search help (Enter to apply, Esc to clear)
- q / Esc: Close help
- j / k: Scroll up / down
- Ctrl+D / Ctrl+U: Scroll half page down / up

- Ctrl+D / Ctrl+U: Scroll half page down / up `

	helpTipLines := strings.Join(HelpTips(), "\n")

	replacer := strings.NewReplacer(
		"{{HELP_TITLE}}", iconPrefix(UIIconHelpTitle, showIcons),
		"{{HELP_NAV}}", iconPrefix(UIIconNavigation, showIcons),
		"{{HELP_STATUS_PANE}}", iconPrefix(UIIconStatusPane, showIcons),
		"{{HELP_CI_CHECKS}}", iconPrefix(UIIconCICheck, showIcons),
		"{{HELP_LOG}}", iconPrefix(UIIconLogPane, showIcons),
		"{{HELP_COMMIT_TREE}}", iconPrefix(UIIconCommitTree, showIcons),
		"{{HELP_WORKTREE_ACTIONS}}", iconPrefix(UIIconWorktreeActions, showIcons),
		"{{HELP_BRANCH_NAMING}}", iconPrefix(UIIconBranchNaming, showIcons),
		"{{HELP_VIEWING_TOOLS}}", iconPrefix(UIIconViewingTools, showIcons),
		"{{HELP_REPO_OPS}}", iconPrefix(UIIconRepoOps, showIcons),
		"{{HELP_BACKGROUND_REFRESH}}", iconPrefix(UIIconBackgroundRefresh, showIcons),
		"{{HELP_TIPS}}", iconPrefix(UIIconTip, showIcons),
		"{{HELP_TIP_LINES}}", helpTipLines,
		"{{HELP_FILTERING_SEARCH}}", iconPrefix(UIIconFilterSearch, showIcons),
		"{{HELP_STATUS_INDICATORS}}", iconPrefix(UIIconStatusIndicators, showIcons),
		"{{HELP_HELP_NAVIGATION}}", iconPrefix(UIIconHelpNavigation, showIcons),
		"{{HELP_SHELL_COMPLETION}}", iconPrefix(UIIconShellCompletion, showIcons),
		"{{HELP_CONFIGURATION}}", iconPrefix(UIIconConfiguration, showIcons),
		"{{HELP_ICON_CONFIGURATION}}", iconPrefix(UIIconIconConfiguration, showIcons),
		"{{STATUS_CLEAN}}", statusIndicator(true, showIcons),
		"{{STATUS_DIRTY}}", statusIndicator(false, showIcons),
		"{{STATUS_AHEAD}}", aheadIndicator(showIcons),
		"{{STATUS_BEHIND}}", behindIndicator(showIcons),
		"{{UNPUSHED}}", aheadIndicator(showIcons),
		"{{UNMERGED}}", unmergedIndicator(showIcons),
		"{{ARROW_UP}}", arrowUp(showIcons),
		"{{ARROW_DOWN}}", arrowDown(showIcons),
		"{{ARROW_LEFT}}", arrowLeft(showIcons),
		"{{ARROW_RIGHT}}", arrowRight(showIcons),
	)

	helpText := replacer.Replace(helpTextTemplate)

	// Append custom commands section, universal first, then per-pane
	if len(customCommands) > 0 {
		universal := customCommands.AllUniversal()
		var universalKeys []string
		for key, cmd := range universal {
			if cmd == nil || !cmd.ShowHelp {
				continue
			}
			universalKeys = append(universalKeys, helpCustomCommandEntry(key, cmd))
		}
		if len(universalKeys) > 0 {
			sort.Strings(universalKeys)
			customTitle := labelWithIcon(UIIconConfiguration, "Custom Commands", showIcons)
			helpText += "\n\n**" + customTitle + "**\n" + strings.Join(universalKeys, "\n")
		}

		paneOrder := []string{config.PaneWorktrees, config.PaneInfo, config.PaneStatus, config.PaneLog, config.PaneNotes, config.PaneAgentSessions}
		for _, pane := range paneOrder {
			paneCmds := customCommands[pane]
			if len(paneCmds) == 0 {
				continue
			}
			var paneKeys []string
			for key, cmd := range paneCmds {
				if cmd == nil || !cmd.ShowHelp {
					continue
				}
				paneKeys = append(paneKeys, helpCustomCommandEntry(key, cmd))
			}
			if len(paneKeys) > 0 {
				sort.Strings(paneKeys)
				paneTitle := labelWithIcon(UIIconConfiguration, fmt.Sprintf("Custom Commands (%s pane)", pane), showIcons)
				helpText += "\n\n**" + paneTitle + "**\n" + strings.Join(paneKeys, "\n")
			}
		}
	}

	// Append universal keybindings section if any exist
	if universal := keybindings[config.PaneUniversal]; len(universal) > 0 {
		var kbLines []string
		for key, actionID := range universal {
			kbLines = append(kbLines, fmt.Sprintf("- %s: %s", key, actionID))
		}
		sort.Strings(kbLines)
		kbTitle := labelWithIcon(UIIconConfiguration, "Custom Keybindings", showIcons)
		helpText += "\n\n**" + kbTitle + "**\n" + strings.Join(kbLines, "\n")
	}

	// Append pane-specific keybindings sections
	paneKBOrder := []string{config.PaneWorktrees, config.PaneInfo, config.PaneStatus, config.PaneLog, config.PaneNotes, config.PaneAgentSessions}
	for _, pane := range paneKBOrder {
		paneBindings := keybindings[pane]
		if len(paneBindings) == 0 {
			continue
		}
		var kbLines []string
		for key, actionID := range paneBindings {
			kbLines = append(kbLines, fmt.Sprintf("- %s: %s", key, actionID))
		}
		sort.Strings(kbLines)
		kbTitle := labelWithIcon(UIIconConfiguration, fmt.Sprintf("Custom Keybindings (%s pane)", pane), showIcons)
		helpText += "\n\n**" + kbTitle + "**\n" + strings.Join(kbLines, "\n")
	}

	width, height := helpDimensions(maxWidth, maxHeight)

	vp := viewport.New(viewport.WithWidth(width), viewport.WithHeight(max(5, height-6)))
	fullLines := strings.Split(helpText, "\n")

	ti := textinput.New()
	ti.Placeholder = "Search help (/ to start, Enter to apply, Esc to clear)"
	ti.CharLimit = 64
	ti.Prompt = "/ "
	ti.SetValue("")
	ti.Blur()
	ti.SetWidth(max(20, width-6))

	hs := &HelpScreen{
		Viewport:    vp,
		Width:       width,
		Height:      height,
		FullText:    fullLines,
		SearchInput: ti,
		Thm:         thm,
		ShowIcons:   showIcons,
	}

	hs.refreshContent()
	return hs
}

func helpCustomCommandEntry(key string, cmd *config.CustomCommand) string {
	label := strings.TrimSpace(cmd.Description)
	if label == "" && config.IsPaletteOnlyCommandKey(key) {
		label = config.PaletteOnlyCommandName(key)
	}
	if label == "" {
		label = "Custom command"
	}

	if config.IsPaletteOnlyCommandKey(key) {
		name := config.PaletteOnlyCommandName(key)
		if name == "" {
			name = label
		}
		if name == label {
			return fmt.Sprintf("- %s (command palette only)", label)
		}
		return fmt.Sprintf("- %s: %s (command palette only)", name, label)
	}

	return fmt.Sprintf("- %s: %s", key, label)
}

// Type returns TypeHelp to identify this screen.
func (s *HelpScreen) Type() Type {
	return TypeHelp
}

// Update handles scrolling and search input for the help screen.
func (s *HelpScreen) Update(raw tea.Msg) (Screen, tea.Cmd) {
	var cmd tea.Cmd

	msg, ok := raw.(tea.KeyPressMsg)
	if !ok {
		if s.Searching {
			s.SearchInput, cmd = s.SearchInput.Update(raw)
			newQuery := strings.TrimSpace(s.SearchInput.Value())
			if newQuery != s.SearchQuery {
				s.SearchQuery = newQuery
				s.refreshContent()
			}
			return s, cmd
		}
		return s, nil
	}
	key := msg.String()

	switch key {
	case "/":
		if !s.Searching {
			s.Searching = true
			s.SearchInput.Focus()
			return s, textinput.Blink
		}
	case "enter":
		if s.Searching {
			s.SearchQuery = strings.TrimSpace(s.SearchInput.Value())
			s.Searching = false
			s.SearchInput.Blur()
			s.refreshContent()
			return s, nil
		}
	case "esc", "ctrl+c":
		// If searching, clear search; otherwise close help
		if s.Searching || s.SearchQuery != "" {
			s.Searching = false
			s.SearchInput.SetValue("")
			s.SearchQuery = ""
			s.SearchInput.Blur()
			s.refreshContent()
			return s, nil
		}
		// Close help screen
		return nil, nil
	case "q":
		// Always close on 'q'
		return nil, nil
	}

	if s.Searching {
		s.SearchInput, cmd = s.SearchInput.Update(msg)
		newQuery := strings.TrimSpace(s.SearchInput.Value())
		if newQuery != s.SearchQuery {
			s.SearchQuery = newQuery
			s.refreshContent()
		}
		return s, cmd
	}

	// Handle viewport scrolling
	switch key {
	case "ctrl+d", "space":
		s.Viewport.HalfPageDown()
		return s, nil
	case "ctrl+u":
		s.Viewport.HalfPageUp()
		return s, nil
	case "j", "down":
		s.Viewport.ScrollDown(1)
		return s, nil
	case "k", "up":
		s.Viewport.ScrollUp(1)
		return s, nil
	}

	s.Viewport, cmd = s.Viewport.Update(msg)
	return s, cmd
}

// refreshContent updates the viewport with styled and filtered content.
func (s *HelpScreen) refreshContent() {
	content := s.renderContent()
	s.Viewport.SetContent(content)
	s.Viewport.GotoTop()
}

// SetSize updates the help screen dimensions (useful on terminal resize).
func (s *HelpScreen) SetSize(maxWidth, maxHeight int) {
	width, height := helpDimensions(maxWidth, maxHeight)
	s.Width = width
	s.Height = height

	// Update viewport size
	// height - 6 for borders/header/footer chrome
	s.Viewport.SetWidth(s.Width - 2)
	s.Viewport.SetHeight(max(5, s.Height-6))
}

// renderContent applies styling and search filtering to help text.
func (s *HelpScreen) renderContent() string {
	lines := s.FullText

	// Apply styling to help content
	styledLines := []string{}
	titleStyle := lipgloss.NewStyle().Foreground(s.Thm.Accent).Bold(true)
	keyStyle := lipgloss.NewStyle().Foreground(s.Thm.SuccessFg).Bold(true)

	for _, line := range lines {
		// Style section headers (lines that start with ** and end with **)
		if strings.HasPrefix(line, "**") && strings.HasSuffix(line, "**") {
			header := strings.TrimPrefix(strings.TrimSuffix(line, "**"), "**")
			prefix := disclosureIndicator(false, s.ShowIcons)
			styledLines = append(styledLines, titleStyle.Render(prefix+" "+header))
			continue
		}

		// Style key bindings (lines starting with "- " and containing ": ")
		if strings.HasPrefix(line, "- ") {
			// Split on ": " (colon + space) to handle keys that contain ":"
			parts := strings.SplitN(line, ": ", 2)
			if len(parts) == 2 {
				keys := strings.TrimPrefix(parts[0], "- ")
				description := parts[1]
				styledLine := "  " + keyStyle.Render(keys) + ": " + description
				styledLines = append(styledLines, styledLine)
				continue
			}
		}

		styledLines = append(styledLines, line)
	}

	// Handle search filtering
	if strings.TrimSpace(s.SearchQuery) != "" {
		query := strings.ToLower(strings.TrimSpace(s.SearchQuery))
		highlightStyle := lipgloss.NewStyle().Foreground(s.Thm.AccentFg).Background(s.Thm.Accent).Bold(true)
		filteredLines := []string{}
		for _, line := range styledLines {
			lower := strings.ToLower(line)
			if strings.Contains(lower, query) {
				filteredLines = append(filteredLines, highlightMatches(line, lower, query, highlightStyle))
			}
		}

		if len(filteredLines) == 0 {
			return fmt.Sprintf("No help entries match %q", s.SearchQuery)
		}
		return strings.Join(filteredLines, "\n")
	}

	return strings.Join(styledLines, "\n")
}

// highlightMatches highlights all occurrences of the query in the line.
func highlightMatches(line, lowerLine, lowerQuery string, style lipgloss.Style) string {
	if lowerQuery == "" {
		return line
	}

	var b strings.Builder
	searchFrom := 0
	qLen := len(lowerQuery)

	for {
		idx := strings.Index(lowerLine[searchFrom:], lowerQuery)
		if idx < 0 {
			b.WriteString(line[searchFrom:])
			break
		}
		start := searchFrom + idx
		end := start + qLen
		b.WriteString(line[searchFrom:start])
		b.WriteString(style.Render(line[start:end]))
		searchFrom = end
	}

	return b.String()
}

// View renders the help content and search input inside the viewport.
func (s *HelpScreen) View() string {
	content := s.renderContent()

	// Keep viewport sized to available area (minus chrome lines)
	vHeight := max(5, s.Height-6) // -6 for borders/header/footer chrome
	if s.Searching || s.SearchQuery != "" {
		vHeight = max(5, s.Height-8) // -8 when search bar + separator visible
	}
	s.Viewport.SetWidth(s.Width - 2) // -2 for borders
	s.Viewport.SetHeight(vHeight)
	s.Viewport.SetContent(content)

	// Enhanced help modal with rounded border
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Thm.Accent).
		Width(s.Width).
		Padding(0)

	titleStyle := lipgloss.NewStyle().
		Foreground(s.Thm.Accent).
		Bold(true).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(s.Thm.BorderDim).
		Width(s.Width-2).
		Padding(0, 1).
		Render("❓ Help")

	// Search bar styling
	searchView := ""
	if s.Searching || s.SearchQuery != "" {
		searchView = lipgloss.NewStyle().
			Width(s.Width-2).
			Padding(0, 1).
			Render(s.SearchInput.View())

		// Add separator after search
		searchView += "\n" + lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(s.Thm.BorderDim).
			Width(s.Width-2).
			Render("")
	}

	// Footer
	footerStyle := lipgloss.NewStyle().
		Foreground(s.Thm.MutedFg).
		Align(lipgloss.Left).
		Width(s.Width - 2).
		PaddingTop(1)
	footer := footerStyle.Render("j/k: scroll • Ctrl+d/u: page • /: search • esc: close")

	// Viewport styling
	vpStyle := lipgloss.NewStyle().
		Padding(0, 1).
		Width(s.Width - 2)

	body := vpStyle.Render(s.Viewport.View())

	parts := []string{titleStyle}
	if searchView != "" {
		parts = append(parts, searchView)
	}
	parts = append(parts, body, footer)
	contentBlock := lipgloss.JoinVertical(lipgloss.Left, parts...)

	return boxStyle.Render(contentBlock)
}
