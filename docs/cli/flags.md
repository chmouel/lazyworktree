# CLI Flags Reference

This page is generated from `internal/bootstrap/flags.go` and `internal/bootstrap/*.go`.
Run `make docs-sync` after changing flag definitions.

## Global Flags

<!-- BEGIN GENERATED:global-flags -->
| Flag | Type | Usage |
| --- | --- | --- |
| `--config`, `-C` | `stringslice` | Override config values (repeatable): --config=lw.key=value |
| `--config-file` | `string` | Path to configuration file |
| `--debug-log` | `string` | Path to debug log file |
| `--output-selection` | `string` | Write selected worktree path to a file |
| `--search-auto-select` | `bool` | Start with filter focused |
| `--show-syntax-themes` | `bool` | List available delta syntax themes |
| `--theme`, `-t` | `string` | Override the UI theme |
| `--worktree-dir`, `-w` | `string` | Override the default worktree root directory |
<!-- END GENERATED:global-flags -->

## Command Flags

<!-- BEGIN GENERATED:command-flags -->
### `list`

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output as JSON |
| `--main`, `-m` | `bool` | Show only the main branch worktree |
| `--no-agent` | `bool` | Skip agent session data in JSON output (faster for scripting) |
| `--pristine`, `-p` | `bool` | Output paths only (one per line, suitable for scripting) |

### `setup-hooks`

| Flag | Type | Usage |
| --- | --- | --- |
| `--dry-run` | `bool` | Show the changes without writing any files |

### `create`

| Flag | Type | Usage |
| --- | --- | --- |
| `--description` | `string` | Set a description on the new worktree |
| `--exec`, `-x` | `string` | Run a shell command after creation (in the created worktree, or current directory with --no-workspace) |
| `--exec-mode` | `string` | Shell invocation mode for --exec: direct\|shell\|login-shell (default: login-shell) |
| `--from-branch`, `--branch` | `string` | Create worktree from branch (defaults to current branch). Without a name, the branch is checked out directly unless it is already checked out in a worktree |
| `--from-issue` | `int` | Create worktree from issue number |
| `--from-issue-interactive`, `-I` | `bool` | Interactively select an issue to create worktree from |
| `--from-pr` | `int` | Create worktree from PR number |
| `--from-pr-interactive`, `-P` | `bool` | Interactively select a PR to create worktree from |
| `--generate` | `bool` | Generate name automatically from the current branch |
| `--json` | `bool` | Output result as JSON |
| `--no-workspace`, `-N` | `bool` | Create local branch and switch to it without creating a worktree (requires --from-pr, --from-pr-interactive, --from-issue, or --from-issue-interactive) |
| `--note` | `string` | Set a note on the new worktree |
| `--note-file` | `string` | Read note from file (use '-' for stdin) |
| `--output-selection` | `string` | Write created worktree path to a file |
| `--query`, `-q` | `string` | Pre-filter interactive selection (pre-fills fzf search or filters numbered list); requires --from-pr-interactive or --from-issue-interactive |
| `--silent` | `bool` | Suppress progress messages |
| `--tags` | `string` | Comma-separated tags for the new worktree |
| `--update-on-existing`, `-U` | `bool` | If the target worktree already exists, fast-forward it to the latest source when safe. Dirty, ahead or diverged worktrees are left unchanged with a message, and the path is still returned |
| `--with-change` | `bool` | Carry over uncommitted changes to the new worktree |

### `delete`

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON |
| `--no-branch` | `bool` | Skip branch deletion |
| `--silent` | `bool` | Suppress progress messages |

### `absorb`

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON |
| `--no-branch` | `bool` | Keep the local branch after removing the worktree |
| `--silent` | `bool` | Suppress progress messages |

### `cleanup`

| Flag | Type | Usage |
| --- | --- | --- |
| `--all`, `--non-interactive` | `bool` | Clean up every candidate without prompting |
| `--dry-run` | `bool` | Preview cleanup without removing anything |
| `--json` | `bool` | Output result as JSON (requires --all or --dry-run) |

### `rename`

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON |
| `--silent` | `bool` | Suppress progress messages |

### `doctor`

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON |

### `notes`

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | (get) Output result as JSON including metadata |

### `exec`

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON; command stdout/stderr is redirected to stderr |
| `--key`, `-k` | `string` | Custom command key to trigger (e.g. 't' for tmux, 'Z' for zellij, 'H' for Herdr) |
| `--workspace`, `-w` | `string` | Target worktree name or path |

### `note`

| Flag | Type | Usage |
| --- | --- | --- |
| `--input`, `-i` | `string` | (edit) Read note from file (use '-' for stdin) |
| `--json` | `bool` | (show) Output note as JSON including metadata |

### `describe`

| Flag | Type | Usage |
| --- | --- | --- |
| `--all` | `bool` | Describe all commands and their flags |

### `adopt`

| Flag | Type | Usage |
| --- | --- | --- |
| `--dry-run` | `bool` | Preview moves without changing any files |
| `--yes` | `bool` | Apply the proposed moves without prompting |

### `skill`

| Flag | Type | Usage |
| --- | --- | --- |
| `--agent` | `string` | (install) Choose codex or claude |

<!-- END GENERATED:command-flags -->

## Validation Rules

These runtime rules are enforced in `internal/bootstrap/*.go`:

- `create`: `--from-pr`, `--from-issue`, `--from-pr-interactive`, and `--from-issue-interactive` are mutually exclusive.
- `create`: `--query` requires `--from-pr-interactive` or `--from-issue-interactive`.
- `create`: `--no-workspace` requires PR/issue creation mode and cannot be combined with `--with-change` or `--generate`.
- `list`: `--pristine` and `--json` are mutually exclusive.
- `cleanup`: `--json` requires `--all` or `--dry-run`.
- `exec`: use either positional command or `--key`, never both.
