# Configuration

Default worktree location: `~/.local/share/worktrees/<organization>-<repo_name>`.

To keep worktrees inside the repository, set `worktree_dir` to use `$LWT_REPO_PATH`. LazyWorktree exports this variable as the repository root before loading the configuration:

```bash
git config --local lw.worktree-dir '$LWT_REPO_PATH/.worktrees'
```

Worktrees are then created at `<repoRoot>/.worktrees/<worktreeName>` (the `<repoName>` segment is omitted when the directory is already inside the repository).

Add the directory to `.gitignore` so it does not appear in `git status`:

```bash
echo '.worktrees' >> .gitignore
```

<div class="lw-callout">
  <p><strong>Find settings quickly:</strong> use the map below, then jump to the relevant settings group.</p>
</div>

## Copy-on-write checkouts

Set `worktree_copy_on_write: true` to share unchanged files between new
worktrees on APFS or Linux filesystems with reflinks, such as Btrfs and
reflink-enabled XFS. The default is `false`. Edits remain private to each
checkout. Verification can make creation slower.

LazyWorktree checks each cloned file against the requested commit. Git writes
other files, including executables and files with checkout attributes.
Unsupported filesystems, older Git versions without `check-attr --source`,
sparse checkouts, submodules and post-checkout hooks use ordinary Git.
Herdr takes precedence when it creates a workspace. The debug log records
the number of files shared or the reason for using Git.

## Configuration Map

| If you need to... | Go to |
| --- | --- |
| Change theme, icons, or layout behaviour | [Settings -> Themes / Worktree list and refresh](#settings) |
| Tune filter/search and command palette behaviour | [Settings -> Search and palette](#settings) |
| Adjust diff, pager, and editor integration | [Settings -> Diff, pager, and editor](#settings) |
| Configure automation and notes persistence | [Settings -> Worktree lifecycle](#settings) |
| Configure naming scripts and templates | [Settings -> Branch naming](#settings) |
| Override settings per repository | [Git Configuration](#git-configuration) |

## Global Configuration (YAML)

Reads `~/.config/lazyworktree/config.yaml`. Example (also in [`config.example.yaml`](https://github.com/chmouel/lazyworktree/blob/main/config.example.yaml)):

```yaml
worktree_dir: ~/.local/share/worktrees
sort_mode: switched  # Options: "path", "active" (commit date), "switched" (last accessed)
layout: default      # Pane arrangement: "default", "top", or "compact"
auto_compact: true   # Automatically use compact single-pane layout below 80 columns
auto_refresh: true
refresh_interval: 10  # Seconds
disable_pr: false     # Disable all PR/MR fetching and display (default: false)
icon_set: nerd-font-v3
avatar_badges: auto   # PR/MR author and reviewer avatar badges: auto, never, or always
pr_reviewers: auto    # PR/MR reviewers in the Info pane: auto or never
search_auto_select: false
fuzzy_finder_input: false
palette_mru: true         # Enable MRU (Most Recently Used) sorting for command palette
palette_mru_limit: 5      # Number of recent commands to show (default: 5)
max_untracked_diffs: 10
max_diff_chars: 200000
max_name_length: 95       # Maximum length for worktree names in table display (0 disables truncation)
theme: ""       # Leave empty to auto-detect based on terminal background colour
                # (defaults to "rose-pine" for dark, "dracula-light" for light).
                # Options: see the Themes section below.
git_pager: delta
pager: "less --use-color --wordwrap -qcR -P 'Press q to exit..'"
editor: nvim
git_pager_args:
  - --syntax-theme
  - Dracula
trust_mode: "tofu" # Options: "tofu" (default), "never", "always"
merge_method: "rebase" # Options: "rebase" (default), "merge"
session_prefix: "wt-" # Palette prefix for untagged tmux/zellij/herdr sessions (default: "wt-")
# Branch name generation for issues and PRs
issue_branch_name_template: "issue-{number}-{title}" # Placeholders: {number}, {title}, {generated}
pr_branch_name_template: "pr-{number}-{title}" # Placeholders: {number}, {title}, {generated}, {pr_author}
# Automatic branch name generation (see "Automatically Generated Branch Names")
branch_name_script: "" # Script to generate names from diff/issue/PR content
# Automatic worktree note generation when creating from PR/MR or issue
worktree_note_script: "" # Script to generate notes from PR/issue title+body
# Optional shared note storage file (single JSON for all repositories)
worktree_notes_path: "" # e.g. ~/.local/share/lazyworktree/worktree-notes.json
# Note storage type: "onejson" (default) or "splitted" (individual markdown files)
# When "splitted", worktree_notes_path is a template with $REPO_OWNER, $REPO_REPONAME, $WORKTREE_NAME
# e.g. worktree_notes_path: ~/notes/$REPO_OWNER/$REPO_REPONAME/$WORKTREE_NAME/note.md
worktree_note_type: "" # "onejson" or "splitted"
init_commands:
  - link_topsymlinks
terminate_commands:
  - echo "Cleaning up $WORKTREE_NAME"
custom_commands:
  t:
    command: make test
    description: Run tests
    show_help: true
    wait: true
# Custom worktree creation menu items
custom_create_menus:
  - label: "From JIRA ticket"
    description: "Create from JIRA issue"
    command: "jayrah browse 'SRVKP' --choose"
    interactive: true  # TUI-based commands need this to suspend lazyworktree
    post_command: "git commit --allow-empty -m 'Initial commit for ${WORKTREE_BRANCH}'"
    post_interactive: false  # Run post-command in background
  - label: "From clipboard"
    description: "Use clipboard as branch name"
    command: "pbpaste"
```

## Configuration Precedence

Highest to lowest priority:

1. **CLI overrides** (`--config` flag)
2. **Git local configuration** (`git config --local`)
3. **Git global configuration** (`git config --global`)
4. **YAML configuration file** (`~/.config/lazyworktree/config.yaml`)
5. **Built-in defaults**

## Git Configuration

Use the `lw.` prefix:

```bash
# Set globally
git config --global lw.theme nord
git config --global lw.worktree-dir ~/.local/share/worktrees

# Set per-repository
git config --local lw.theme dracula
git config --local lw.worktree-dir '$LWT_REPO_PATH/.worktrees'  # Repo-local worktrees
git config --local lw.init-commands "link_topsymlinks"
git config --local lw.init-commands "npm install"  # Multi-values supported
```

To view configured values:

```bash
git config --global --get-regexp "^lw\."
git config --local --get-regexp "^lw\."
```

## Settings

### Themes

- `theme`: colour theme (auto-detected: `dracula` dark, `dracula-light` light). See [Themes](themes.md).
- `lazyworktree --show-syntax-themes`: show delta syntax-theme defaults.
- `lazyworktree --theme <name>`: select UI theme.

### Worktree list and refresh

- `sort_mode`: `"switched"` (last accessed, default), `"active"` (commit date), or `"path"` (alphabetical).
- `layout`: pane arrangement - `"default"` (worktrees left, agent sessions and notes stacked below when present, status/git status/commit stacked right) or `"top"` (worktrees full-width top, optional agent sessions and notes rows below, status/git status/commit side-by-side bottom). Toggle at runtime with `L`.
- `layout_sizes`: adjust pane size weights for `worktrees`, `info`, `git_status`, `commit`, `agent_sessions`, and `notes`.
- `auto_refresh`: background refresh of git metadata (default: true).
- `ci_auto_refresh`: periodically refresh CI status for GitHub repositories (default: false).
- `ci_remote`: git remote to target for CI and PR status queries on GitHub. When unset or set to `auto`, an `upstream` remote is preferred when present, otherwise `origin`; set a remote name to override (for example `ci_remote: origin`). This setting does not change repository identity, and GitLab MR/CI queries continue to use `glab`'s own repository resolution.
- `refresh_interval`: refresh frequency in seconds (default: 10).
- `icon_set`: choose icon set (`nerd-font-v3`, `text`).
- `avatar_badges`: show PR/MR author and reviewer avatar badges in the Info pane on terminals with a native graphics protocol (`auto`, `never`, `always`).
- `pr_reviewers`: show the reviewers of the selected PR/MR, and their review state, in the Info pane (`auto`, `never`).
- `max_untracked_diffs`, `max_diff_chars`: limits for diff display (0 disables).
- `max_name_length`: maximum display length for worktree names (default: 95, 0 disables truncation).

### Agent sessions

The Agent Sessions pane surfaces live Claude Code, Codex CLI, Copilot CLI, and pi sessions per worktree. Settings are grouped under `agent_sessions`:

- `disabled`: set to `true` to turn off transcript watching entirely and hide the pane (default: `false`).
- `refresh_debounce_ms`: debounce window in milliseconds for transcript-driven refreshes (default: `600`). Raise it to lower CPU while an agent is actively writing; set to `0` to disable throttling.
- `claude_root`, `pi_root`: override the base directories searched for transcripts (defaults: `~/.claude/projects` and `~/.pi/agent/sessions`).
- `process_scan` (deprecated): set to `true` to re-enable the ps/lsof process-table scan for session liveness (default: `false`). Prefer `lazyworktree setup-hooks`, which provides precise hook-based tracking instead.

```yaml
agent_sessions:
  disabled: false
  refresh_debounce_ms: 600
  claude_root: ~/.claude/projects
  pi_root: ~/.pi/agent/sessions
  process_scan: false
```

See [AI integration](guides/ai-integration.md) for transcript discovery details.

### Search and palette

- `search_auto_select`: start with filter focused (or use `--search-auto-select`).
- `fuzzy_finder_input`: show fuzzy suggestions in input dialogues.
- `palette_mru`: enable MRU sorting in command palette (default: true). Control count with `palette_mru_limit` (default: 5).

### Diff, pager, and editor

- `git_pager`: diff formatter (default: `delta`). Empty string disables formatting.
- `git_pager_args`: arguments for `git_pager`. When omitted with `delta`, lazyworktree auto-selects a syntax theme for the final UI theme, including CLI theme overrides.
- `git_pager_interactive`: set `true` for interactive viewers like `diffnav` or `tig`.
- `git_pager_command_mode`: set `true` for command-based diff viewers like `lumen` that run their own git commands (for example `lumen diff`).
- `pager`: pager for output display (default: `$PAGER`, fallback to `less`).
- `ci_script_pager`: pager for CI logs with direct terminal control. Falls back to `pager`.

Example to strip GitHub Actions timestamps:

```yaml
ci_script_pager: |
  sed -E '
  s/.*[0-9]{4}-[0-9]{2}-[0-9]{2}T([0-9]{2}:[0-9]{2}:[0-9]{2})\.[0-9]+Z[[:space:]]*/\1 /;
  t;
  s/.*UNKNOWN STEP[[:space:]]+//' | \
   tee /tmp/.ci.${LW_CI_JOB_NAME_CLEAN}-${LW_CI_STARTED_AT}.md |
  less --use-color -q --wordwrap -qcR -P 'Press q to exit..'
```

CI environment variables: `LW_CI_JOB_NAME`, `LW_CI_JOB_NAME_CLEAN`, `LW_CI_RUN_ID`, `LW_CI_STARTED_AT`.

- `editor`: editor for Status pane `e` key (default: `$EDITOR`, fallback to `nvim`).

### Worktree lifecycle

- `init_commands`, `terminate_commands`: run before repository `.wt` commands.
- `worktree_notes_path`: optional path to store all worktree notes in one shared JSON file. In this mode, note keys are repo/worktree-relative (not absolute paths), making cross-system sync easier.
- `worktree_note_type`: set to `splitted` to store each worktree note as an individual markdown file with YAML frontmatter. In this mode, `worktree_notes_path` is a template with `$REPO_OWNER`, `$REPO_REPONAME`, and `$WORKTREE_NAME` variables.

### Sync and multiplexers

- `merge_method`: `"rebase"` (default) or `"merge"`. Controls Absorb and Sync (`S`) behaviour.
- `session_prefix`: prefix for tmux/zellij/herdr sessions (default: `wt-`). The palette lists zellij sessions, Herdr sessions and untagged tmux sessions or Herdr workspaces only when they start with it; tagged tmux sessions and Herdr workspaces are always listed.
- `use_herdr_for_workspace_create`: let Herdr create new worktrees as workspaces grouped under the repository (default: `false`). See [Creating Worktrees with Herdr](guides/multiplexer-integration.md#creating-worktrees-with-herdr).
- `herdr_workspace_create_layout`: custom command key whose `herdr` block lays out those workspaces, resolved as in the worktrees pane (default: none, Herdr's plain workspace).

### Branch naming

- `branch_name_script`: script for automatic branch suggestions. See [Automatically Generated Branch Names](branch-naming.md).
- `issue_branch_name_template`: template with placeholders `{number}`, `{title}`, `{generated}`.
- `pr_branch_name_template`: template with placeholders `{number}`, `{title}`, `{generated}`, `{pr_author}`.
- `worktree_note_script`: script for automatic worktree notes when creating from PR/MR or issue.

### Custom create menu

- `custom_create_menus`: add custom items to the creation menu (`c` key). Supports `interactive` and `post_command`.
- Command environments include managed `WORKTREE_*`, `REPO_*`, and `LAZYWORKTREE_*` variables. Contextual `LAZYWORKTREE_*` values are empty when the PR/MR, issue, or diff source is unknown.
- A custom create menu pre-command runs before the new branch/path exists, so it receives `MAIN_WORKTREE_PATH`, `REPO_*`, and empty managed `WORKTREE_*`/`LAZYWORKTREE_*` values. Its `post_command` runs after creation with the full worktree environment.
