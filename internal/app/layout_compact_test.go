package app

import (
	"testing"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/chmouel/lazyworktree/internal/app/state"
	"github.com/chmouel/lazyworktree/internal/config"
	"github.com/chmouel/lazyworktree/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompactLayoutAutoActivation(t *testing.T) {
	t.Parallel()

	t.Run("activates automatically below threshold when auto_compact is enabled", func(t *testing.T) {
		t.Parallel()
		cfg := config.DefaultConfig()
		cfg.WorktreeDir = t.TempDir()
		m := NewModel(cfg, "")

		m.setWindowSize(45, 30)
		layout := m.computeLayout()
		assert.Equal(t, state.LayoutCompact, layout.layoutMode)
		assert.Equal(t, 45, layout.leftWidth)
		assert.Equal(t, 45, layout.rightWidth)
		assert.Equal(t, 0, layout.gapX)

		// Resizing back to >= 80 restores default layout
		m.setWindowSize(100, 30)
		layout = m.computeLayout()
		assert.Equal(t, state.LayoutDefault, layout.layoutMode)
	})

	t.Run("stays in default layout when auto_compact is disabled", func(t *testing.T) {
		t.Parallel()
		cfg := config.DefaultConfig()
		cfg.WorktreeDir = t.TempDir()
		cfg.AutoCompact = false
		m := NewModel(cfg, "")

		m.setWindowSize(60, 30)
		layout := m.computeLayout()
		assert.Equal(t, state.LayoutDefault, layout.layoutMode)
	})

	t.Run("layout compact config forces compact mode at wide widths", func(t *testing.T) {
		t.Parallel()
		cfg := config.DefaultConfig()
		cfg.WorktreeDir = t.TempDir()
		cfg.Layout = "compact"
		m := NewModel(cfg, "")

		m.setWindowSize(140, 40)
		layout := m.computeLayout()
		assert.Equal(t, state.LayoutCompact, layout.layoutMode)
		assert.Equal(t, 140, layout.leftWidth)
		assert.Equal(t, 140, layout.rightWidth)
	})
}

func TestCompactLayoutWorktreeColumnsOnPhoneWidth(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	cfg.WorktreeDir = t.TempDir()
	m := NewModel(cfg, "")
	m.loading.prDataLoaded = true

	m.setWindowSize(42, 30)
	cols := m.state.ui.worktreeTable.Columns()
	require.Len(t, cols, 2, "narrow phone widths should show only Name and Status")
	assert.Equal(t, "Name", cols[0].Title)
	assert.Equal(t, "Status", cols[1].Title)
	assert.GreaterOrEqual(t, cols[0].Width, 20)

	// Wide screen restores all 4 columns (Name, Status, Last Active, PR)
	m.setWindowSize(120, 40)
	cols = m.state.ui.worktreeTable.Columns()
	require.Len(t, cols, 4)
}

func TestCompactLayoutRenderSinglePane(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	cfg.WorktreeDir = t.TempDir()
	cfg.Layout = "compact"
	cfg.IconSet = "text"
	m := NewModel(cfg, "")
	m.setWindowSize(45, 24)
	m.ensureRenderStyles()

	wt := &models.WorktreeInfo{Path: "/tmp/wt-main", Branch: "main", IsMain: true}
	m.state.data.worktrees = []*models.WorktreeInfo{wt}
	m.state.data.filteredWts = []*models.WorktreeInfo{wt}
	m.state.data.selectedIndex = 0
	m.state.data.statusFilesAll = []StatusFile{{Filename: "main.go", Status: ".M"}}
	m.infoContent = "Branch: main"
	m.statusContent = "M main.go"

	// Default focus is Worktrees — only Worktrees pane is rendered
	layout := m.computeLayout()
	body := stripTerminalSequences(m.renderBody(layout))
	assert.Contains(t, body, "Worktrees")
	assert.NotContains(t, body, "Git Status")
	assert.NotContains(t, body, "Commit")

	// Switch to Info pane
	m.switchPane(paneInfo)
	layout = m.computeLayout()
	body = stripTerminalSequences(m.renderBody(layout))
	assert.Contains(t, body, "Info")
	assert.Contains(t, body, "Branch: main")
	assert.NotContains(t, body, "Worktrees")

	// Switch to Git Status pane, then clear status files — falls back to Worktrees
	m.switchPane(paneGitStatus)
	m.state.data.statusFilesAll = nil
	layout = m.computeLayout()
	body = stripTerminalSequences(m.renderBody(layout))
	assert.Equal(t, paneWorktrees, m.state.view.FocusedPane)
	assert.Contains(t, body, "Worktrees")
}

func TestCompactLayoutNavigation(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	cfg.WorktreeDir = t.TempDir()
	cfg.Layout = "compact"
	m := NewModel(cfg, "")
	m.setWindowSize(45, 24)
	m.state.data.statusFilesAll = []StatusFile{{Filename: "main.go", Status: ".M"}}

	// Starts on worktrees
	assert.Equal(t, paneWorktrees, m.state.view.FocusedPane)

	// Tab switches to Info
	updated, _ := m.handleBuiltInKey(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(*Model)
	assert.Equal(t, paneInfo, m.state.view.FocusedPane)
	assert.Equal(t, -1, m.state.view.ZoomedPane)

	// Pressing 2 again in compact mode does NOT toggle ZoomedPane
	updated, _ = m.handleBuiltInKey(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = updated.(*Model)
	assert.Equal(t, paneInfo, m.state.view.FocusedPane)
	assert.Equal(t, -1, m.state.view.ZoomedPane)

	// Pressing '=' in compact mode does NOT toggle ZoomedPane
	updated, _ = m.handleBuiltInKey(tea.KeyPressMsg{Code: '=', Text: "="})
	m = updated.(*Model)
	assert.Equal(t, -1, m.state.view.ZoomedPane)

	// Pressing 4 jumps directly to Commit pane
	updated, _ = m.handleBuiltInKey(tea.KeyPressMsg{Code: '4', Text: "4"})
	m = updated.(*Model)
	assert.Equal(t, paneCommit, m.state.view.FocusedPane)

	// If a filter is active on Commit pane, Esc clears the filter first
	m.state.services.filter.LogFilterQuery = "fix"
	updated, _ = m.handleBuiltInKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = updated.(*Model)
	assert.Empty(t, m.state.services.filter.LogFilterQuery)
	assert.Equal(t, paneCommit, m.state.view.FocusedPane)

	// Next Esc returns to Worktrees pane
	updated, _ = m.handleBuiltInKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	m = updated.(*Model)
	assert.Equal(t, paneWorktrees, m.state.view.FocusedPane)
}

func TestLayoutToggleCyclesAllThreeModes(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	cfg.WorktreeDir = t.TempDir()
	m := NewModel(cfg, "")
	m.setWindowSize(120, 40)

	assert.Equal(t, state.LayoutDefault, m.state.view.Layout)

	updated, _ := m.handleBuiltInKey(tea.KeyPressMsg{Code: 'L', Text: "L"})
	m = updated.(*Model)
	assert.Equal(t, state.LayoutTop, m.state.view.Layout)

	updated, _ = m.handleBuiltInKey(tea.KeyPressMsg{Code: 'L', Text: "L"})
	m = updated.(*Model)
	assert.Equal(t, state.LayoutCompact, m.state.view.Layout)

	updated, _ = m.handleBuiltInKey(tea.KeyPressMsg{Code: 'L', Text: "L"})
	m = updated.(*Model)
	assert.Equal(t, state.LayoutDefault, m.state.view.Layout)
}

func TestCompactHeaderAndFooterChrome(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	cfg.WorktreeDir = t.TempDir()
	cfg.IconSet = "text"
	m := NewModel(cfg, "")
	m.loading.active = false
	m.repoKey = "chmouel/very-long-repository-name-for-testing"
	m.setWindowSize(40, 24)
	m.ensureRenderStyles()

	layout := m.computeLayout()
	assert.Equal(t, state.LayoutCompact, layout.layoutMode)

	header := stripTerminalSequences(m.renderHeader(layout))
	assert.Contains(t, header, "LW")
	assert.Equal(t, 2, lipgloss.Height(header), "header should stay 2 lines (text + bottom border)")
	assert.LessOrEqual(t, lipgloss.Width(header), 40)

	// Worktrees footer: Tab panes · ? help · q quit on a single line
	m.state.view.FocusedPane = paneWorktrees
	footer := stripTerminalSequences(m.renderFooter(layout))
	assert.Contains(t, footer, "Tab")
	assert.Contains(t, footer, "panes")
	assert.Contains(t, footer, "help")
	assert.Contains(t, footer, "quit")
	assert.NotContains(t, footer, "Esc")
	assert.NotContains(t, footer, "\n")
	assert.LessOrEqual(t, lipgloss.Width(footer), 40)

	// Non-worktree pane footer includes Esc back and stays single-line
	m.state.view.FocusedPane = paneInfo
	footer = stripTerminalSequences(m.renderFooter(layout))
	assert.Contains(t, footer, "Esc")
	assert.Contains(t, footer, "back")
	assert.Contains(t, footer, "help")
	assert.Contains(t, footer, "quit")
	assert.NotContains(t, footer, "\n")
	assert.LessOrEqual(t, lipgloss.Width(footer), 40)

	// Extra-narrow width (34 cols) drops lower-priority hints to stay single-line
	m.setWindowSize(34, 24)
	layout = m.computeLayout()
	footer = stripTerminalSequences(m.renderFooter(layout))
	assert.Contains(t, footer, "help")
	assert.Contains(t, footer, "quit")
	assert.NotContains(t, footer, "Tab")
	assert.NotContains(t, footer, "\n")
	assert.LessOrEqual(t, lipgloss.Width(footer), 34)
}

func TestCompactLayoutMouseAndInfoRect(t *testing.T) {
	t.Parallel()

	cfg := config.DefaultConfig()
	cfg.WorktreeDir = t.TempDir()
	cfg.Layout = "compact"
	m := NewModel(cfg, "")
	m.setWindowSize(45, 24)
	m.state.data.filteredWts = []*models.WorktreeInfo{
		{Path: "/tmp/wt1", Branch: "main"},
		{Path: "/tmp/wt2", Branch: "feat"},
	}
	m.state.ui.worktreeTable.SetRows([]table.Row{
		{"main", "clean", "now"},
		{"feat", "clean", "now"},
	})

	// Clicking twice in compact mode does not set ZoomedPane
	click := tea.MouseClickMsg{X: 5, Y: 6, Button: tea.MouseLeft}
	_, _ = m.handleMouseClick(click)
	_, _ = m.handleMouseClick(click)
	assert.Equal(t, -1, m.state.view.ZoomedPane)

	// infoViewportScreenRect is hidden on Worktrees pane and visible on Info pane
	layout := m.computeLayout()
	m.state.view.FocusedPane = paneWorktrees
	_, _, _, _, ok := m.infoViewportScreenRect(layout, 2, 0)
	assert.False(t, ok)

	m.state.view.FocusedPane = paneInfo
	_, _, vpW, vpH, ok := m.infoViewportScreenRect(layout, 2, 0)
	assert.True(t, ok)
	assert.Positive(t, vpW)
	assert.Positive(t, vpH)
}
