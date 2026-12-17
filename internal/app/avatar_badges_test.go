package app

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appscreen "github.com/chmouel/lazyworktree/internal/app/screen"
	"github.com/chmouel/lazyworktree/internal/app/services"
	"github.com/chmouel/lazyworktree/internal/app/state"
	"github.com/chmouel/lazyworktree/internal/config"
	"github.com/chmouel/lazyworktree/internal/models"
)

func newAvatarModel(t *testing.T, badges string, wt *models.WorktreeInfo) *Model {
	t.Helper()
	m := newReviewerModel(t, &config.AppConfig{AvatarBadges: badges, IconSet: "text"}, wt)
	return m
}

func loadAuthorAvatar(t *testing.T, m *Model, wt *models.WorktreeInfo) string {
	t.Helper()
	url := "https://example.com/alice.png"
	wt.PR.AuthorAvatarURL = url
	m.avatarStates[url] = &avatarRuntimeState{
		status: avatarStateLoaded,
		image:  testAvatarImage(url, "alice-key"),
	}
	return url
}

// addAgentSession registers a discovered agent session for a worktree so the
// Agent Sessions row is part of the layout.
func addAgentSession(t *testing.T, m *Model, worktreePath string) {
	t.Helper()
	root := t.TempDir()
	projectDir := filepath.Join(root, "project")
	require.NoError(t, os.MkdirAll(projectDir, 0o700))
	line := fmt.Sprintf(`{"type":"user","cwd":%q,"timestamp":%q,"message":{"role":"user","content":"hello"}}`,
		worktreePath, time.Now().UTC().Format(time.RFC3339Nano))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "session.jsonl"), []byte(line+"\n"), 0o600))

	m.state.services.agentSessions = services.NewAgentSessionServiceWithRoots(root, t.TempDir(), nil)
	_, err := m.state.services.agentSessions.Refresh()
	require.NoError(t, err)
	m.state.view.ShowAllAgentSessions = true
}

func TestAvatarBadgesEnabled(t *testing.T) {
	tests := []struct {
		name    string
		badges  string
		known   bool
		msg     tea.ImageSupportMsg
		enabled bool
	}{
		{name: "auto with kitty", badges: "auto", known: true, msg: tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty}, enabled: true},
		{name: "auto with iterm2", badges: "auto", known: true, msg: tea.ImageSupportMsg{Protocol: tea.ImageProtocolITerm2}, enabled: true},
		{name: "auto with sixel", badges: "auto", known: true, msg: tea.ImageSupportMsg{Protocol: tea.ImageProtocolSixel}, enabled: true},
		{name: "auto with half blocks", badges: "auto", known: true, msg: tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks}, enabled: false},
		{name: "always ignores half blocks", badges: "always", known: true, msg: tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks}, enabled: true},
		{name: "never ignores kitty", badges: "never", known: true, msg: tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty}, enabled: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newAvatarModel(t, tt.badges, reviewerWorktree(t, "feature", 1))
			m.imageSupportKnown = tt.known
			m.imageSupport = tt.msg
			assert.Equal(t, tt.enabled, m.avatarBadgesEnabled())
		})
	}
}

func TestBuildInfoContentIsSafeToCallConcurrently(t *testing.T) {
	// The details command runs buildInfoContent in a goroutine whilst the UI
	// thread rebuilds the pane, so it must not write model state. Run with
	// -race to catch a regression.
	wt := reviewerWorktree(t, "feature", 1)
	m := newAvatarModel(t, "always", wt)
	loadAuthorAvatar(t, m, wt)
	m.infoContentWidth = 80
	m.setInfoContent(wt, 80)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 20 {
			assert.NotEmpty(t, m.buildInfoContent(wt, 80))
		}
	}()
	for range 20 {
		m.setInfoContent(wt, 80)
	}
	wg.Wait()

	require.Len(t, m.infoAvatarPlacements, 1)
}

func TestImageSupportMsgReservesAndClearsAvatarGaps(t *testing.T) {
	wt := reviewerWorktree(t, "feature", 1)
	m := newAvatarModel(t, "auto", wt)
	loadAuthorAvatar(t, m, wt)
	m.imageSupportKnown = true
	m.imageSupport = tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty}
	m.infoContentWidth = 80
	m.setInfoContent(wt, 80)
	require.Len(t, m.infoAvatarPlacements, 1)

	updated, _ := m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolHalfBlocks})
	half := updated.(*Model)
	assert.True(t, half.imageSupportKnown)
	assert.Equal(t, tea.ImageProtocolHalfBlocks, half.imageSupport.Protocol)
	assert.Empty(t, half.infoAvatarPlacements, "half blocks leave no gap in the content")
	assert.NotContains(t, stripTerminalSequences(half.infoContent), "   alice")

	updated, _ = half.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	kitty := updated.(*Model)
	assert.Equal(t, tea.ImageProtocolKitty, kitty.imageSupport.Protocol)
	require.Len(t, kitty.infoAvatarPlacements, 1)
	assert.Contains(t, stripTerminalSequences(kitty.infoContent), "   alice")
}

func TestImageSupportMsgQueuesAvatarFetches(t *testing.T) {
	wt := reviewerWorktree(t, "feature", 1)
	wt.PR.AuthorAvatarURL = "https://example.com/alice.png"
	m := newAvatarModel(t, "auto", wt)

	_, cmd := m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})

	require.NotNil(t, cmd, "enabling badges queues the avatar fetches")
	assert.Contains(t, m.avatarStates, wt.PR.AuthorAvatarURL)
	assert.Equal(t, avatarStateFetching, m.avatarStates[wt.PR.AuthorAvatarURL].status)
}

// avatarAnchor returns the rendered cells at an avatar image's screen position
func avatarAnchor(t *testing.T, v tea.View) string {
	t.Helper()
	require.Len(t, v.Images, 1)
	img := v.Images[0]
	lines := strings.Split(v.Content, "\n")
	require.Less(t, img.Y, len(lines), "image row %d is outside the rendered view", img.Y)
	return stripTerminalSequences(ansi.Cut(lines[img.Y], img.X, img.X+8))
}

func TestViewPlacesAvatarImages(t *testing.T) {
	t.Run("default layout", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)

		layout := m.computeLayout()
		m.ensureRenderStyles()
		headerHeight := lipgloss.Height(m.renderHeader(layout))

		v := m.View()

		require.Len(t, v.Images, 1)
		img := v.Images[0]
		assert.Equal(t, "   alice", avatarAnchor(t, v), "the avatar sits on the reserved gap before the author")
		assert.Equal(t, 2, img.Width)
		assert.Equal(t, 1, img.Height)
		assert.Equal(t, "alice-key", img.Key)
		assert.Equal(t, tea.FitContain, img.Fit)
		require.NotNil(t, img.Clip)
		vpX := layout.leftWidth + layout.gapX + 4
		vpY := headerHeight + layout.filterHeight + 3
		assert.Equal(t, image.Rect(vpX, vpY, vpX+layout.rightInnerWidth-4, vpY+layout.rightTopInnerHeight-3), *img.Clip)
	})

	t.Run("top layout", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.state.view.Layout = state.LayoutTop
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)

		v := m.View()

		assert.Equal(t, "   alice", avatarAnchor(t, v))
	})

	t.Run("top layout with a notes row", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.setWorktreeNote(wt.Path, "remember the reviewer")
		m.state.view.Layout = state.LayoutTop
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)

		require.True(t, m.computeLayout().hasNotes)
		v := m.View()

		assert.Equal(t, "   alice", avatarAnchor(t, v))
	})

	t.Run("top layout with agent sessions and notes rows", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.setWorktreeNote(wt.Path, "remember the reviewer")
		addAgentSession(t, m, wt.Path)
		m.state.view.Layout = state.LayoutTop
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)

		layout := m.computeLayout()
		require.True(t, layout.hasAgentSessions)
		require.True(t, layout.hasNotes)
		v := m.View()

		assert.Equal(t, "   alice", avatarAnchor(t, v))
	})

	t.Run("default layout with a notes row", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.setWorktreeNote(wt.Path, "remember the reviewer")
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)

		require.True(t, m.computeLayout().hasNotes)

		assert.Equal(t, "   alice", avatarAnchor(t, m.View()))
	})

	t.Run("wrapped info content shifts the avatar down", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		wt.Path = "/tmp/" + strings.Repeat("wrapped-segment/", 4) + "worktree"
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)

		layout := m.computeLayout()
		m.ensureRenderStyles()
		headerHeight := lipgloss.Height(m.renderHeader(layout))
		m.applyLayout(layout)
		m.setInfoContent(wt, m.infoContentWidth)
		require.Len(t, m.infoAvatarPlacements, 1)
		placement := m.infoAvatarPlacements[0]
		vpWidth := m.state.ui.infoViewport.Width()
		contentLines := strings.Split(m.infoContent, "\n")
		require.Greater(t, ansi.StringWidth(contentLines[0]), vpWidth,
			"the path line must wrap for this test to mean anything")

		v := m.View()

		_, _, rectWidth, rectHeight, ok := m.infoViewportScreenRect(layout, headerHeight, layout.filterHeight)
		require.True(t, ok)
		assert.Equal(t, m.state.ui.infoViewport.Width(), rectWidth, "the wrap width must match the drawn viewport")
		assert.Equal(t, m.state.ui.infoViewport.Height(), rectHeight, "the clip height must match the drawn viewport")

		require.Len(t, v.Images, 1)
		img := v.Images[0]
		assert.Equal(t, "   alice", avatarAnchor(t, v))
		viewportTop := headerHeight + layout.filterHeight + 3
		assert.Greater(t, img.Y, viewportTop+placement.line,
			"wrapped lines above the author push the avatar onto a later visual row")
	})

	t.Run("scrolled viewport", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)
		checks := make([]*models.CICheck, 0, 20)
		for i := range 20 {
			checks = append(checks, &models.CICheck{Name: fmt.Sprintf("check-%d", i), Status: "completed", Conclusion: "success"})
		}
		m.cache.ciCache.Set(wt.Branch, checks)
		m.applyLayout(m.computeLayout())
		m.setInfoContent(wt, m.infoContentWidth)
		unscrolled := m.View()
		require.Len(t, unscrolled.Images, 1)

		m.state.ui.infoViewport.SetYOffset(1)
		scrolled := m.View()

		require.Len(t, scrolled.Images, 1)
		assert.Equal(t, unscrolled.Images[0].Y-1, scrolled.Images[0].Y)
		assert.Equal(t, "   alice", avatarAnchor(t, scrolled))
	})

	t.Run("zoomed info pane", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.state.view.ZoomedPane = paneInfo
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)

		layout := m.computeLayout()
		m.ensureRenderStyles()
		headerHeight := lipgloss.Height(m.renderHeader(layout))

		v := m.View()

		assert.Equal(t, "   alice", avatarAnchor(t, v))
		img := v.Images[0]
		require.NotNil(t, img.Clip)
		assert.Equal(t, image.Rect(4, headerHeight+3, 4+layout.rightInnerWidth-4, headerHeight+3+layout.rightTopInnerHeight-3), *img.Clip)
	})

	t.Run("zoomed other pane hides the info pane", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.state.view.ZoomedPane = paneCommit
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)

		assert.Empty(t, m.View().Images)
	})

	t.Run("an active popup suppresses images", func(t *testing.T) {
		wt := reviewerWorktree(t, "feature", 1)
		m := newAvatarModel(t, "always", wt)
		loadAuthorAvatar(t, m, wt)
		m.ensureRenderStyles()
		m.setWindowSize(120, 40)
		require.NotEmpty(t, m.View().Images)

		m.state.ui.screenManager.Push(appscreen.NewInfoScreen("hello", m.theme))

		assert.Empty(t, m.View().Images)
	})
}
