package app

import (
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/chmouel/lazyworktree/internal/app/services"
	"github.com/chmouel/lazyworktree/internal/models"
)

const (
	avatarStateFetching = "fetching"
	avatarStateLoaded   = "loaded"
	avatarStateError    = "error"
)

type avatarRuntimeState struct {
	image  *services.AvatarImage
	status string
	err    string
}

// infoAvatarPlacement records where an avatar badge is reserved in the Info
// pane content, in display cells.
type infoAvatarPlacement struct {
	url  string
	line int
	col  int
}

func (m *Model) avatarBadgesEnabled() bool {
	if m == nil || m.config == nil || m.config.DisablePR {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(m.config.AvatarBadges)) {
	case "never":
		return false
	case "always":
		return true
	default:
		if m.imageSupportKnown {
			return m.imageSupport.Protocol != tea.ImageProtocolHalfBlocks
		}
		return nativeImageTerminal()
	}
}

// nativeImageTerminal guesses whether the terminal can draw images natively,
// before Bubble Tea has reported its image support.
func nativeImageTerminal() bool {
	env := func(key string) string {
		return strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	}
	term := env("TERM")
	program := env("TERM_PROGRAM")
	switch {
	case env("KITTY_WINDOW_ID") != "":
		return true
	case env("WEZTERM_EXECUTABLE") != "":
		return true
	case strings.Contains(program, "kitty"),
		strings.Contains(program, "wezterm"),
		strings.Contains(program, "ghostty"),
		strings.Contains(program, "iterm"):
		return true
	case strings.Contains(term, "kitty"),
		strings.Contains(term, "ghostty"),
		strings.Contains(term, "foot"),
		strings.Contains(term, "mintty"),
		strings.Contains(term, "rio"),
		strings.Contains(term, "contour"):
		return true
	default:
		return false
	}
}

func (m *Model) queuePRAvatarFetches() tea.Cmd {
	if !m.avatarBadgesEnabled() || m.avatarCache == nil {
		return nil
	}
	cmds := make([]tea.Cmd, 0)
	queue := func(rawURL string) {
		url := strings.TrimSpace(rawURL)
		if url == "" {
			return
		}
		if m.avatarStates == nil {
			m.avatarStates = make(map[string]*avatarRuntimeState)
		}
		if state, ok := m.avatarStates[url]; ok && state.status != "" {
			return
		}
		m.avatarStates[url] = &avatarRuntimeState{status: avatarStateFetching}
		cmds = append(cmds, m.fetchAvatarCmd(url))
	}
	for _, wt := range m.state.data.worktrees {
		if wt == nil || wt.PR == nil {
			continue
		}
		queue(wt.PR.AuthorAvatarURL)
	}
	// Reviewers are only fetched for the worktree on screen, so only its
	// reviewer avatars are worth downloading.
	for _, url := range m.selectedReviewerAvatarURLs() {
		queue(url)
	}
	return tea.Batch(cmds...)
}

// selectedReviewerAvatarURLs lists the avatar URLs of the reviewers currently
// known for the selected worktree.
func (m *Model) selectedReviewerAvatarURLs() []string {
	summary := m.reviewersForWorktree(m.selectedWorktree())
	if summary == nil {
		return nil
	}
	urls := make([]string, 0, len(summary.Reviewers))
	for _, reviewer := range summary.Reviewers {
		if reviewer != nil && reviewer.AvatarURL != "" {
			urls = append(urls, reviewer.AvatarURL)
		}
	}
	return urls
}

func (m *Model) fetchAvatarCmd(rawURL string) tea.Cmd {
	return func() tea.Msg {
		image, err := m.avatarCache.Fetch(m.ctx, rawURL)
		return avatarLoadedMsg{url: rawURL, image: image, err: err}
	}
}

func (m *Model) handleAvatarLoaded(msg avatarLoadedMsg) (tea.Model, tea.Cmd) {
	if m.avatarStates == nil {
		m.avatarStates = make(map[string]*avatarRuntimeState)
	}
	state := &avatarRuntimeState{}
	if msg.err != nil {
		state.status = avatarStateError
		state.err = msg.err.Error()
		m.avatarStates[msg.url] = state
		m.debugf("avatar badge fetch failed for %s: %v", msg.url, msg.err)
		return m, nil
	}
	if msg.image == nil || len(msg.image.PNG) == 0 || msg.image.Img == nil {
		state.status = avatarStateError
		state.err = "avatar image is empty"
		m.avatarStates[msg.url] = state
		m.debugf("avatar badge fetch returned empty image for %s", msg.url)
		return m, nil
	}

	state.status = avatarStateLoaded
	state.image = msg.image
	m.avatarStates[msg.url] = state
	if wt := m.selectedWorktree(); wt != nil && m.selectedUsesAvatarURL(wt, msg.url) {
		m.setInfoContent(wt, m.infoContentWidth)
	}
	return m, nil
}

// selectedUsesAvatarURL reports whether the Info pane for a worktree shows the
// given avatar, either as the author or as one of the reviewers.
func (m *Model) selectedUsesAvatarURL(wt *models.WorktreeInfo, url string) bool {
	if wt != nil && wt.PR != nil && wt.PR.AuthorAvatarURL == url {
		return true
	}
	for _, reviewerURL := range m.selectedReviewerAvatarURLs() {
		if reviewerURL == url {
			return true
		}
	}
	return false
}

// avatarImageReady returns the loaded avatar for a URL when badges are enabled
// and the picture has been decoded, or nil when there is nothing to draw.
func (m *Model) avatarImageReady(rawURL string) *services.AvatarImage {
	if !m.avatarBadgesEnabled() {
		return nil
	}
	url := strings.TrimSpace(rawURL)
	if url == "" || m.avatarStates == nil {
		return nil
	}
	state, ok := m.avatarStates[url]
	if !ok || state.status != avatarStateLoaded || state.image == nil || state.image.Img == nil {
		return nil
	}
	return state.image
}
