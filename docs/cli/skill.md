# CLI `skill`

Print the worktree-manager instructions bundled with this version of LazyWorktree.

```bash
lazyworktree skill
```

To install the skill for your account, choose the command for your agent.

```bash
lazyworktree skill install --agent codex
lazyworktree skill install --agent claude
```

The installer writes `skills/worktree-manager/SKILL.md` under `~/.codex` or
`~/.claude`. It respects `CODEX_HOME` and `CLAUDE_CONFIG_DIR`. If a different
skill already exists there, the installer leaves it alone. Use `lazyworktree
skill` to review the bundled version before updating your copy.

For live session tracking, see [`setup-hooks`](setup-hooks.md).
