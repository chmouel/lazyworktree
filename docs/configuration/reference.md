# Configuration Reference

This page is generated from `internal/config/config.go`. Run `make docs-sync` after changing config parsing/defaults.

<!-- BEGIN GENERATED:config-reference -->
| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `worktree_dir` | `string` | `none` | Root directory for managed worktrees. Supports `$LWT_REPO_PATH` (auto-set to the git repository root) for repo-local placement, e.g. `$LWT_REPO_PATH/.worktrees`. When the directory is inside the repository, the `<repoName>` path segment is omitted automatically. |
| `worktree_copy_on_write` | `bool` | `false` | Share matching tracked files in new worktrees using native copy-on-write on supported macOS and Linux filesystems. Git writes other files. Herdr creation takes precedence. |
| `theme` | `string` | `auto-detect` | UI theme selection. |
| `icon_set` | `enum(nerd-font-v3\|text)` | `nerd-font-v3` | Icon rendering mode for terminal compatibility. |
| `avatar_badges` | `enum(auto\|never\|always)` | `auto` | Show tiny PR/MR author and reviewer avatar badges in the Info pane on terminals with a native graphics protocol. |
| `pr_reviewers` | `enum(auto\|never)` | `auto` | Show the reviewers of the selected PR/MR, and their review state, in the Info pane. |
| `layout` | `enum(default\|top\|compact)` | `default` | Pane layout strategy (`default`, `top`, or `compact` single-pane mode). |
| `auto_compact` | `bool` | `true` | Automatically switch to compact single-pane layout on narrow terminals (<80 columns). |
| `sort_mode` | `enum(path\|active\|switched)` | `switched` | Primary sort behaviour in the worktree list. |
| `sort_by_active` | `bool (legacy)` | `none` | Compatibility key for older sort configuration. |
| `auto_refresh` | `bool` | `true` | Enable background refresh of repository state. |
| `refresh_interval` | `int` | `10` | Background refresh cadence in seconds. |
| `ci_auto_refresh` | `bool` | `false` | Enable periodic CI refresh for GitHub repositories. |
| `ci_remote` | `string` | `auto` | Git remote to target for CI and PR status queries (GitHub only). When unset or set to `auto`, an `upstream` remote is preferred when present, otherwise `origin`. Set to a remote name (e.g. `origin`) to target a specific remote. This setting does not change repository identity. Useful for fork workflows where pull requests live on the upstream repository. |
| `auto_fetch_prs` | `bool` | `false` | Automatically fetch PR/MR data. |
| `disable_pr` | `bool` | `false` | Disable PR/MR integration. |
| `prune_stale_branches` | `bool` | `false` | Include merged branches without worktrees in prune. |
| `use_herdr_for_workspace_create` | `bool` | `false` | Let Herdr create new worktrees as workspaces grouped under the repository. Off unless enabled. |
| `herdr_workspace_create_layout` | `string` | `none` | Custom command key whose `herdr` block lays out workspaces created with `use_herdr_for_workspace_create`, resolved as in the worktrees pane. Empty uses Herdr's plain worktree workspace. |
| `search_auto_select` | `bool` | `false` | Focus filter and auto-select first match. |
| `fuzzy_finder_input` | `bool` | `false` | Enable fuzzy helper input in selection dialogues. |
| `max_name_length` | `int` | `95` | Maximum displayed worktree name length. |
| `max_untracked_diffs` | `int` | `10` | Limit number of untracked file diffs rendered. |
| `max_diff_chars` | `int` | `200000` | Maximum characters read from diff output. |
| `git_pager` | `string` | `delta` | Diff formatter/pager command. |
| `git_pager_args` | `[]string` | `auto-matched delta syntax theme` | Extra arguments passed to configured git pager. Omit with delta to auto-match the final UI theme. |
| `delta_path` | `string (legacy)` | `none` | Legacy alias for git_pager. |
| `delta_args` | `[]string (legacy)` | `none` | Legacy alias for git_pager_args. |
| `git_pager_interactive` | `bool` | `false` | Use interactive pager mode for terminal-native tools. |
| `git_pager_command_mode` | `bool` | `false` | Use command mode for pagers that run git themselves. |
| `pager` | `string` | `none` | Pager for command output views. |
| `ci_script_pager` | `string` | `none` | Dedicated pager for CI logs. |
| `editor` | `string` | `none` | Editor used in file open actions. |
| `commit.auto_generate_command` | `string` | `none` | Command used by Ctrl+O in the commit screen to generate a message from the staged diff. |
| `merge_method` | `enum(rebase\|merge)` | `rebase` | Absorb strategy for integrating a worktree. |
| `trust_mode` | `enum(tofu\|never\|always)` | `tofu` | Trust policy for repository `.wt` commands. |
| `branch_name_script` | `string` | `none` | Script to generate branch naming suggestions. |
| `issue_branch_name_template` | `string` | `issue-{number}-{title}` | Template for issue-based branch naming. |
| `pr_branch_name_template` | `string` | `pr-{number}-{title}` | Template for PR-based branch naming. |
| `worktree_note_script` | `string` | `none` | Script to prefill worktree notes from issue/PR context. |
| `worktree_notes_path` | `string` | `none` | Optional shared JSON file path for notes storage. |
| `session_prefix` | `string` | `wt-` | Palette prefix for zellij, Herdr session and untagged tmux/Herdr workspace names. |
| `palette_mru` | `bool` | `true` | Enable MRU sorting in command palette. |
| `palette_mru_limit` | `int` | `5` | Maximum MRU items in command palette. |
| `init_commands` | `[]string` | `none` | Global commands run after worktree creation. |
| `terminate_commands` | `[]string` | `none` | Global commands run before worktree removal. |
| `custom_commands` | `map[string]map[string]object` | `universal: t, Z` | Pane-scoped custom key bindings. Use `universal` for all panes or a pane name (`worktrees`, `info`, `status`, `log`, `notes`) for context-specific commands. |
| `keybindings` | `map[string]map[string]string` | `none` | Pane-scoped bindings to built-in palette action IDs. Use `universal` for all panes or a pane name for context-specific bindings (see docs/action-ids.md). |
| `custom_create_menus` | `[]object` | `none` | Custom create menu entries. |
| `custom_themes` | `map[string]object` | `none` | Custom theme definitions. |
| `debug_log` | `string` | `none` | Debug log file path. |
| `agent_sessions` | `object` | `none` | Agent-session pane settings. Options: `claude_root` and `pi_root` (custom transcript base directories); `disabled` (`bool`, default `false`) to turn off transcript watching and hide the Agent Sessions pane; `refresh_debounce_ms` (`int`, default `600`) sets the transcript re-parsing debounce in milliseconds. Increase it to reduce CPU while an agent is writing, or set it to `0` to disable throttling; `process_scan` (`bool`, default `false`) is deprecated. Set it to `true` to restore the ps/lsof process-table liveness scan; prefer `lazyworktree setup-hooks` instead. |
| `layout_sizes` | `object` | `none` | Configurable baseline layout weights for panes (`worktrees`, `info`, `git_status`, `commit`, `agent_sessions`, `notes`). Relative weights are normalised at runtime. |
| `worktree_note_type` | `enum(onejson\|splitted)` | `onejson` | Note storage format strategy. Use `onejson` (default) for a single shared JSON file, or `splitted` for individual markdown files with YAML frontmatter. |
<!-- END GENERATED:config-reference -->

For examples and grouped explanations, see:

- [Configuration Overview](overview.md)
- [Display and Themes](display-and-themes.md)
- [Refresh and Performance](refresh-and-performance.md)
- [Diff, Pager, and Editor](diff-pager-and-editor.md)
- [Lifecycle Hooks](lifecycle-hooks.md)
- [Branch Naming](branch-naming.md)
- [Custom Themes](custom-themes.md)
