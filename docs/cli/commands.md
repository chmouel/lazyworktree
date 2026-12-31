# CLI Commands Reference

This page is generated from `internal/bootstrap/*.go`. Run `make docs-sync` after changing command definitions.

<!-- BEGIN GENERATED:cli-commands -->
| Command | Usage | Args | Aliases | Guide |
| --- | --- | --- | --- | --- |
| `list` | List all worktrees | `-` | `ls` | [`list`](list.md) |
| `setup-hooks` | Install agent session hooks for Claude Code, Codex CLI, and Copilot CLI | `-` | - | [`setup-hooks`](setup-hooks.md) |
| `create` | Create a new worktree | `[worktree-name]` | - | [`create`](create.md) |
| `delete` | Delete a worktree | `[worktree-path]` | - | [`delete`](delete.md) |
| `absorb` | Integrate a branch into main and remove its worktree and local branch | `<worktree>` | - | [`absorb`](absorb.md) |
| `cleanup` | Remove merged worktrees, stale branches, and orphaned directories | `-` | - | [`cleanup`](cleanup.md) |
| `rename` | Rename a worktree | `<new-name> \| <worktree> <new-name>` | - | [`rename`](rename.md) |
| `doctor` | Report CLI, repository, and tooling health for automation | `-` | - | [`doctor`](doctor.md) |
| `worktrees` | Discover and inspect worktrees with stable machine-readable output | `-` | - | [`worktrees`](worktrees.md) |
| `notes` | Read worktree notes with machine-readable output | `-` | - | [`notes`](notes.md) |
| `exec` | Run a command or trigger a key action in a worktree | `[command]` | - | [`exec`](exec.md) |
| `note` | Show or edit worktree notes | `-` | - | [`note`](note.md) |
| `describe` | Describe the CLI structure as JSON for machine-readable introspection | `[command] [subcommand]` | - | [`describe`](describe.md) |
| `adopt` | Move linked worktrees into the configured worktree directory | `-` | - | [`adopt`](adopt.md) |
| `skill` | Print or install the bundled worktree-manager skill | `-` | - | [`skill`](skill.md) |

## `list`

List all worktrees

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output as JSON |
| `--main`, `-m` | `bool` | Show only the main branch worktree |
| `--no-agent` | `bool` | Skip agent session data in JSON output (faster for scripting) |
| `--pristine`, `-p` | `bool` | Output paths only (one per line, suitable for scripting) |

## `setup-hooks`

Install agent session hooks for Claude Code, Codex CLI, and Copilot CLI

| Flag | Type | Usage |
| --- | --- | --- |
| `--dry-run` | `bool` | Show the changes without writing any files |

## `create`

Create a new worktree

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

## `delete`

Delete a worktree

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON |
| `--no-branch` | `bool` | Skip branch deletion |
| `--silent` | `bool` | Suppress progress messages |

## `absorb`

Integrate a branch into main and remove its worktree and local branch

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON |
| `--no-branch` | `bool` | Keep the local branch after removing the worktree |
| `--silent` | `bool` | Suppress progress messages |

## `cleanup`

Remove merged worktrees, stale branches, and orphaned directories

| Flag | Type | Usage |
| --- | --- | --- |
| `--all`, `--non-interactive` | `bool` | Clean up every candidate without prompting |
| `--dry-run` | `bool` | Preview cleanup without removing anything |
| `--json` | `bool` | Output result as JSON (requires --all or --dry-run) |

## `rename`

Rename a worktree

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON |
| `--silent` | `bool` | Suppress progress messages |

## `doctor`

Report CLI, repository, and tooling health for automation

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON |

## `worktrees`

Discover and inspect worktrees with stable machine-readable output

No command-specific flags.

## `notes`

Read worktree notes with machine-readable output

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | (get) Output result as JSON including metadata |

## `exec`

Run a command or trigger a key action in a worktree

| Flag | Type | Usage |
| --- | --- | --- |
| `--json` | `bool` | Output result as JSON; command stdout/stderr is redirected to stderr |
| `--key`, `-k` | `string` | Custom command key to trigger (e.g. 't' for tmux, 'Z' for zellij, 'H' for Herdr) |
| `--workspace`, `-w` | `string` | Target worktree name or path |

## `note`

Show or edit worktree notes

| Flag | Type | Usage |
| --- | --- | --- |
| `--input`, `-i` | `string` | (edit) Read note from file (use '-' for stdin) |
| `--json` | `bool` | (show) Output note as JSON including metadata |

## `describe`

Describe the CLI structure as JSON for machine-readable introspection

| Flag | Type | Usage |
| --- | --- | --- |
| `--all` | `bool` | Describe all commands and their flags |

## `adopt`

Move linked worktrees into the configured worktree directory

| Flag | Type | Usage |
| --- | --- | --- |
| `--dry-run` | `bool` | Preview moves without changing any files |
| `--yes` | `bool` | Apply the proposed moves without prompting |

## `skill`

Print or install the bundled worktree-manager skill

| Flag | Type | Usage |
| --- | --- | --- |
| `--agent` | `string` | (install) Choose codex or claude |

<!-- END GENERATED:cli-commands -->
