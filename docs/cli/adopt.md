# CLI `adopt`

Move linked worktrees into the directory LazyWorktree uses for new checkouts.
Run the preview from your main checkout to see the old and new paths.

```bash
lazyworktree adopt --dry-run
lazyworktree adopt
```

Close editors, builds and multiplexer sessions using the old paths before
confirming. Use `--yes` to apply the moves without a prompt. The main checkout
stays where it is. Git moves each directory with its local changes and keeps
the branch name. LazyWorktree updates notes, tags and colours in the configured
notes store. If you have changed `worktree_dir`, check that your notes are
available in that store first.

LazyWorktree refuses occupied destinations and protects locked worktrees and
detected live agents. Git can also refuse a move, for instance across volumes
or with submodules. If a move fails, check `git worktree list` and repeat the
preview. Worktrees already in place are omitted.
