// Package testenv prepares the process environment for tests that run git.
package testenv

import "os"

// gitRepoEnvVars is the list printed by `git rev-parse --local-env-vars`.
// Git exports some of them to hooks, with an absolute GIT_DIR in linked
// worktrees, so tests inheriting them would run git against the caller's
// repository instead of their temporary ones.
var gitRepoEnvVars = []string{
	"GIT_ALTERNATE_OBJECT_DIRECTORIES",
	"GIT_COMMON_DIR",
	"GIT_CONFIG",
	"GIT_CONFIG_COUNT",
	"GIT_CONFIG_PARAMETERS",
	"GIT_DIR",
	"GIT_GRAFT_FILE",
	"GIT_IMPLICIT_WORK_TREE",
	"GIT_INDEX_FILE",
	"GIT_NO_REPLACE_OBJECTS",
	"GIT_OBJECT_DIRECTORY",
	"GIT_PREFIX",
	"GIT_REPLACE_REF_BASE",
	"GIT_SHALLOW_FILE",
	"GIT_WORK_TREE",
}

// gitConfigEnvVars detaches git from the machine's own configuration, so a
// developer's commit.gpgsign, core.hooksPath or init.defaultBranch cannot
// decide whether a scratch repository in a test can commit.
var gitConfigEnvVars = map[string]string{
	"GIT_CONFIG_GLOBAL": os.DevNull,
	"GIT_CONFIG_SYSTEM": os.DevNull,
}

// ClearGitRepoEnv unsets the variables that tie git to a specific repository
// and detaches the process from the ambient git configuration.
func ClearGitRepoEnv() {
	for _, name := range gitRepoEnvVars {
		_ = os.Unsetenv(name)
	}
	for name, value := range gitConfigEnvVars {
		_ = os.Setenv(name, value)
	}
}
