# CLI `absorb`

Use `lazyworktree absorb <worktree>` to integrate a finished branch into main and remove its worktree and local branch. The command runs without prompting.

```bash
lazyworktree absorb feature-login
lazyworktree absorb --no-branch fix/login
lazyworktree --config lw.merge_method=merge absorb --json /path/to/worktree
```

Specify the directory name, branch or path. [Shell completion](../shell-integration.md#shell-completion) suggests both names when they differ. If a name matches several worktrees, use the full path.

Both worktrees must be clean, with the main branch checked out in the main worktree. By default, LazyWorktree rebases the selected branch onto main, then fast-forwards main. Set `merge_method` to `merge` to merge directly instead.

If Git reports a conflict, the worktree and branch remain in place. Resolve the conflict in the directory shown, finish the rebase or merge, then run `absorb` again.

Use `--no-branch` to keep the local branch or `--silent` to suppress progress messages. For scripts, `--json` reports `name`, `path`, `branch`, `main_branch`, `merge_method` and `branch_deleted`.
