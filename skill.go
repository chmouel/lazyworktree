// Package lazyworktree provides the agent skill bundled with the CLI.
package lazyworktree

import _ "embed"

// WorktreeManagerSkill is the same skill used by the repository.
//
//go:embed .claude/skills/worktree-manager/SKILL.md
var WorktreeManagerSkill string
