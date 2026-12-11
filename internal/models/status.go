package models

// StatusFile represents a file entry from git status.
type StatusFile struct {
	Filename    string
	OldPath     string // Original path for renamed entries
	Status      string // XY status code (e.g., ".M", "M.", " ?")
	IsUntracked bool
}
