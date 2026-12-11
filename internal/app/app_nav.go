package app

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/chmouel/lazyworktree/internal/models"
	"github.com/chmouel/lazyworktree/internal/worktreecolor"
)

func (m *Model) inputLabel() string {
	if m.state.view.ShowingSearch {
		return m.searchLabel()
	}
	return m.filterLabel()
}

func (m *Model) searchLabel() string {
	showIcons := m.config.IconsEnabled()
	switch m.state.view.SearchTarget {
	case searchTargetStatus, searchTargetGitStatus:
		return labelWithIcon(UIIconSearch, "Search Files", showIcons)
	case searchTargetLog:
		return labelWithIcon(UIIconSearch, "Search Commits", showIcons)
	default:
		return labelWithIcon(UIIconSearch, "Search Worktrees", showIcons)
	}
}

func (m *Model) filterLabel() string {
	showIcons := m.config.IconsEnabled()
	switch m.state.view.FilterTarget {
	case filterTargetStatus, filterTargetGitStatus:
		return labelWithIcon(UIIconFilter, "Filter Files", showIcons)
	case filterTargetLog:
		return labelWithIcon(UIIconFilter, "Filter Commits", showIcons)
	default:
		return labelWithIcon(UIIconFilter, "Filter Worktrees", showIcons)
	}
}

func (m *Model) filterPlaceholder(target filterTarget) string {
	switch target {
	case filterTargetStatus, filterTargetGitStatus:
		return placeholderFilterFiles
	case filterTargetLog:
		return "Filter commits..."
	default:
		return filterWorktreesPlaceholder
	}
}

func (m *Model) filterQueryForTarget(target filterTarget) string {
	return m.state.services.filter.FilterQueryForTarget(target)
}

func (m *Model) setFilterQuery(target filterTarget, query string) {
	m.state.services.filter.SetFilterQuery(target, query)
}

func (m *Model) hasActiveFilterForPane(paneIndex int) bool {
	return m.state.services.filter.HasActiveFilterForPane(paneIndex)
}

func (m *Model) setFilterTarget(target filterTarget) {
	m.state.view.FilterTarget = target
	m.state.ui.filterInput.Placeholder = m.filterPlaceholder(target)
	m.state.ui.filterInput.SetValue(m.filterQueryForTarget(target))
	m.state.ui.filterInput.CursorEnd()
}

func (m *Model) searchPlaceholder(target searchTarget) string {
	switch target {
	case searchTargetStatus, searchTargetGitStatus:
		return searchFiles
	case searchTargetLog:
		return "Search commit titles..."
	default:
		return "Search worktrees..."
	}
}

func (m *Model) searchQueryForTarget(target searchTarget) string {
	return m.state.services.filter.SearchQueryForTarget(target)
}

func (m *Model) setSearchQuery(target searchTarget, query string) {
	m.state.services.filter.SetSearchQuery(target, query)
}

func (m *Model) setSearchTarget(target searchTarget) {
	m.state.view.SearchTarget = target
	m.state.ui.filterInput.Placeholder = m.searchPlaceholder(target)
	m.state.ui.filterInput.SetValue(m.searchQueryForTarget(target))
	m.state.ui.filterInput.CursorEnd()
}

func (m *Model) startSearch(target searchTarget) tea.Cmd {
	m.state.view.ShowingSearch = true
	m.state.view.ShowingFilter = false
	m.setSearchTarget(target)
	m.state.ui.filterInput.Focus()
	return textinput.Blink
}

func (m *Model) startFilter(target filterTarget) tea.Cmd {
	m.state.view.ShowingFilter = true
	m.state.view.ShowingSearch = false
	m.setFilterTarget(target)
	m.state.ui.filterInput.Focus()
	return textinput.Blink
}

func sortWorktrees(wts []*models.WorktreeInfo, mode int) {
	switch mode {
	case sortModeLastActive:
		sort.SliceStable(wts, func(i, j int) bool {
			ti, tj := wts[i].LastActiveTS, wts[j].LastActiveTS
			if ti != tj {
				return ti > tj
			}
			return wts[i].Path < wts[j].Path
		})
	case sortModeLastSwitched:
		sort.SliceStable(wts, func(i, j int) bool {
			ti, tj := wts[i].LastSwitchedTS, wts[j].LastSwitchedTS
			if ti != tj {
				return ti > tj
			}
			return wts[i].Path < wts[j].Path
		})
	default: // sortModePath
		sort.SliceStable(wts, func(i, j int) bool {
			return wts[i].Path < wts[j].Path
		})
	}
}

func (m *Model) updateTable() {
	// Filter worktrees
	query := strings.TrimSpace(m.state.services.filter.FilterQuery)
	parsedQuery := parseWorktreeFilterQuery(query)
	m.state.data.filteredWts = []*models.WorktreeInfo{}

	if query == "" {
		m.state.data.filteredWts = make([]*models.WorktreeInfo, len(m.state.data.worktrees))
		copy(m.state.data.filteredWts, m.state.data.worktrees)
	} else {
		for _, wt := range m.state.data.worktrees {
			var note models.WorktreeNote
			hasNote := false
			if n, ok := m.getWorktreeNote(wt.Path); ok {
				note = n
				hasNote = true
			}
			if worktreeMatchesFilter(wt, note, hasNote, parsedQuery) {
				m.state.data.filteredWts = append(m.state.data.filteredWts, wt)
			}
		}
	}

	sortWorktrees(m.state.data.filteredWts, m.sortMode)

	selectedCursor := max(m.state.ui.worktreeTable.Cursor(), 0)
	if len(m.state.data.filteredWts) == 0 {
		selectedCursor = -1
	} else if selectedCursor >= len(m.state.data.filteredWts) {
		selectedCursor = len(m.state.data.filteredWts) - 1
	}

	// Update table rows
	showIcons := m.config.IconsEnabled()
	rows := make([]table.Row, 0, len(m.state.data.filteredWts))
	for idx, wt := range m.state.data.filteredWts {
		name := filepath.Base(wt.Path)
		worktreeIcon := UIIconWorktree
		if wt.IsMain {
			worktreeIcon = UIIconWorktreeMain
			name = mainWorktreeName
		}

		prefix := iconPrefix(worktreeIcon, showIcons)
		var note models.WorktreeNote
		hasNote := false
		if n, ok := m.getWorktreeNote(wt.Path); ok {
			note = n
			hasNote = true
		}
		if hasNote && note.Icon != "" && showIcons {
			prefix = note.Icon + " "
		}
		if hasNote && note.Description != "" {
			name = note.Description
		}
		name = "  " + prefix + name

		// Truncate to configured max length with ellipsis if needed
		// (operates on plain text only, before any ANSI styling)
		if m.config.MaxNameLength > 0 {
			nameRunes := []rune(name)
			if len(nameRunes) > m.config.MaxNameLength {
				name = string(nameRunes[:m.config.MaxNameLength]) + "..."
			}
		}
		if hasNote && note.Color != "" && idx != selectedCursor {
			if c := worktreecolor.Resolve(note.Color); c != nil {
				name = lipgloss.NewStyle().Foreground(c).Render(name)
			}
		}

		// Append tag pills after truncation and colour styling
		// so truncation never corrupts ANSI sequences
		if hasNote && len(note.Tags) > 0 {
			tagPills := m.renderTagPills(note.Tags)
			if idx == selectedCursor {
				tagPills = m.renderPlainTagPills(note.Tags)
			}
			name = name + " " + tagPills
		}
		statusStr := combinedStatusIndicator(wt.Dirty, wt.HasUpstream, wt.Ahead, wt.Behind, wt.Unpushed, showIcons)

		row := table.Row{
			name,
			statusStr,
			wt.LastActive,
		}

		// Only include PR column if PR data has been loaded and PR is not disabled
		if m.loading.prDataLoaded && !m.config.DisablePR {
			prStr := "-"
			if wt.PR != nil && !wt.IsMain {
				prIcon := ""
				if showIcons {
					prIcon = iconWithSpace(getIconPR())
				}
				stateSymbol := prStateIndicator(wt.PR.State, showIcons)
				stateSymbol = m.prStateCompactStyle(wt.PR.State).Render(stateSymbol)
				prStr = fmt.Sprintf("%s#%-5d%s", prIcon, wt.PR.Number, stateSymbol)
			}
			row = append(row, prStr)
		}

		rows = append(rows, row)
	}

	m.state.ui.worktreeTable.SetRows(rows)
	if len(m.state.data.filteredWts) > 0 && m.state.data.selectedIndex >= len(m.state.data.filteredWts) {
		m.state.data.selectedIndex = len(m.state.data.filteredWts) - 1
	}
	if len(m.state.data.filteredWts) > 0 {
		m.state.data.selectedIndex = selectedCursor
		m.state.ui.worktreeTable.SetCursor(selectedCursor)
	}
	m.updateWorktreeTableStyles()
	m.updateWorktreeArrows()
}

func (m *Model) syncSelectedIndexFromCursor() {
	cursor := m.state.ui.worktreeTable.Cursor()
	if cursor < 0 || cursor >= len(m.state.data.filteredWts) {
		m.state.data.selectedIndex = -1
		return
	}
	m.state.data.selectedIndex = cursor
}

// updateWorktreeArrows updates the arrow indicator on the selected row.
func (m *Model) updateWorktreeArrows() {
	rows := m.state.ui.worktreeTable.Rows()
	cursor := m.state.ui.worktreeTable.Cursor()

	if len(rows) == 0 {
		m.details.lastArrow = -1
		return
	}

	changed := false
	previous := m.details.lastArrow
	if previous >= 0 && previous < len(rows) {
		if previous != cursor {
			rowChanged := false
			rows[previous], rowChanged = setRowLeadingMarker(rows[previous], false)
			changed = changed || rowChanged
		}
	}

	if cursor >= 0 && cursor < len(rows) {
		rowChanged := false
		rows[cursor], rowChanged = setRowLeadingMarker(rows[cursor], true)
		changed = changed || rowChanged
		m.details.lastArrow = cursor
	} else {
		m.details.lastArrow = -1
	}

	if changed {
		m.state.ui.worktreeTable.SetRows(rows)
	}
}

func setRowLeadingMarker(row table.Row, selected bool) (table.Row, bool) {
	if len(row) == 0 {
		return row, false
	}
	next, changed := setLeadingMarker(row[0], selected)
	if !changed {
		return row, false
	}
	row[0] = next
	return row, true
}

func setLeadingMarker(value string, selected bool) (string, bool) {
	if value == "" {
		return value, false
	}

	prefix := leadingANSIPrefixRegexp.FindString(value)
	visible := value[len(prefix):]
	if visible == "" {
		return value, false
	}

	// Fast-path: check first visible byte(s) before allocating []rune.
	// Space is ASCII 0x20; '›' is UTF-8 \xe2\x80\xba.
	if selected {
		if strings.HasPrefix(visible, "›") {
			return value, false
		}
	} else {
		if visible[0] == ' ' {
			return value, false
		}
	}

	runes := []rune(visible)
	next := ' '
	if selected {
		next = '›'
	}
	runes[0] = next
	return prefix + string(runes), true
}

var leadingANSIPrefixRegexp = regexp.MustCompile(`^(?:\x1b\[[0-9;]*m)*`)

func (m *Model) updateDetailsView() tea.Cmd {
	m.state.data.selectedIndex = m.state.ui.worktreeTable.Cursor()
	if m.state.data.selectedIndex < 0 || m.state.data.selectedIndex >= len(m.state.data.filteredWts) {
		return nil
	}

	// Reset CI check selection when worktree changes
	m.ciCheckIndex = -1

	wt := m.state.data.filteredWts[m.state.data.selectedIndex]
	m.refreshSelectedWorktreeNotesPane()
	m.refreshSelectedWorktreeAgentSessionsPane()
	if !m.worktreesLoaded {
		m.setInfoContent(wt, m.infoContentWidth)
		if m.statusContent == "" || m.statusContent == "Loading..." {
			m.statusContent = loadingRefreshWorktrees
		}
		return nil
	}
	// Capture on the UI thread; the returned command runs in a goroutine.
	allowRevalidate := m.gitWatcherActive()
	infoWidth := m.infoContentWidth
	return func() tea.Msg {
		statusRaw, logRaw, unpushed, unmerged := m.getCachedDetails(wt, allowRevalidate)

		// Parse log
		logEntries := []commitLogEntry{}
		for line := range strings.SplitSeq(logRaw, "\n") {
			parts := strings.SplitN(line, "\t", 3)
			if len(parts) < 2 {
				continue
			}
			sha := parts[0]
			message := parts[len(parts)-1]
			author := ""
			if len(parts) == 3 {
				author = parts[1]
			}
			logEntries = append(logEntries, commitLogEntry{
				sha:            sha,
				authorName:     author,
				authorInitials: authorInitials(author),
				message:        message,
				isUnpushed:     unpushed[sha],
				isUnmerged:     unmerged[sha],
			})
		}
		info, placements := m.buildInfoContentWithPlacements(wt, infoWidth)
		return statusUpdatedMsg{
			info:        info,
			placements:  placements,
			infoWidth:   infoWidth,
			statusFiles: parseStatusFiles(statusRaw),
			log:         logEntries,
			path:        wt.Path,
		}
	}
}

func (m *Model) debouncedUpdateDetailsView() tea.Cmd {
	// Cancel any existing pending detail update
	if m.details.updateCancel != nil {
		m.details.updateCancel()
		m.details.updateCancel = nil
	}

	// Get current selected index
	m.details.pendingIndex = m.state.ui.worktreeTable.Cursor()
	selectedIndex := m.details.pendingIndex

	ctx, cancel := context.WithCancel(context.Background())
	m.details.updateCancel = cancel

	return func() tea.Msg {
		timer := time.NewTimer(debounceDelay)
		defer timer.Stop()

		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
		}
		return debouncedDetailsMsg{
			selectedIndex: selectedIndex,
		}
	}
}

func (m *Model) refreshWorktrees() tea.Cmd {
	return func() tea.Msg {
		worktrees, err := m.state.services.git.GetWorktrees(m.ctx)
		return worktreesLoadedMsg{
			worktrees: worktrees,
			err:       err,
		}
	}
}

func findMatchIndex(count, start int, forward bool, matches func(int) bool) int {
	if count == 0 {
		return -1
	}
	if start < 0 {
		if forward {
			start = 0
		} else {
			start = count - 1
		}
	} else if count > 0 {
		start %= count
	}
	for i := range count {
		var idx int
		if forward {
			idx = (start + i) % count
		} else {
			idx = (start - i + count) % count
		}
		if matches(idx) {
			return idx
		}
	}
	return -1
}

func (m *Model) findWorktreeMatchIndex(query string, start int, forward bool) int {
	lowerQuery := strings.ToLower(strings.TrimSpace(query))
	if lowerQuery == "" {
		return -1
	}
	hasPathSep := strings.Contains(lowerQuery, "/")
	return findMatchIndex(len(m.state.data.filteredWts), start, forward, func(i int) bool {
		wt := m.state.data.filteredWts[i]
		name := filepath.Base(wt.Path)
		if wt.IsMain {
			name = mainWorktreeName
		}
		if strings.Contains(strings.ToLower(name), lowerQuery) {
			return true
		}
		if strings.Contains(strings.ToLower(wt.Branch), lowerQuery) {
			return true
		}
		if n, ok := m.getWorktreeNote(wt.Path); ok {
			if n.Description != "" && strings.Contains(strings.ToLower(n.Description), lowerQuery) {
				return true
			}
			if len(n.Tags) > 0 && strings.Contains(strings.ToLower(strings.Join(n.Tags, " ")), lowerQuery) {
				return true
			}
		}
		return hasPathSep && strings.Contains(strings.ToLower(wt.Path), lowerQuery)
	})
}

func (m *Model) findStatusMatchIndex(query string, start int, forward bool) int {
	lowerQuery := strings.ToLower(strings.TrimSpace(query))
	if lowerQuery == "" {
		return -1
	}
	return findMatchIndex(len(m.state.services.statusTree.TreeFlat), start, forward, func(i int) bool {
		return strings.Contains(strings.ToLower(m.state.services.statusTree.TreeFlat[i].Path), lowerQuery)
	})
}

func (m *Model) findLogMatchIndex(query string, start int, forward bool) int {
	lowerQuery := strings.ToLower(strings.TrimSpace(query))
	if lowerQuery == "" {
		return -1
	}
	return findMatchIndex(len(m.state.data.logEntries), start, forward, func(i int) bool {
		return strings.Contains(strings.ToLower(m.state.data.logEntries[i].message), lowerQuery)
	})
}

func (m *Model) applySearchQuery(query string) tea.Cmd {
	switch m.state.view.SearchTarget {
	case searchTargetStatus, searchTargetGitStatus:
		if idx := m.findStatusMatchIndex(query, 0, true); idx >= 0 {
			m.state.services.statusTree.Index = idx
			m.rebuildStatusContentWithHighlight()
		}
	case searchTargetLog:
		if idx := m.findLogMatchIndex(query, 0, true); idx >= 0 {
			m.state.ui.logTable.SetCursor(idx)
		}
	default:
		if idx := m.findWorktreeMatchIndex(query, 0, true); idx >= 0 {
			m.state.ui.worktreeTable.SetCursor(idx)
			m.state.data.selectedIndex = idx
			return m.debouncedUpdateDetailsView()
		}
	}
	return nil
}

func (m *Model) advanceSearchMatch(forward bool) tea.Cmd {
	query := strings.TrimSpace(m.searchQueryForTarget(m.state.view.SearchTarget))
	if query == "" {
		return nil
	}
	switch m.state.view.SearchTarget {
	case searchTargetStatus, searchTargetGitStatus:
		start := m.state.services.statusTree.Index
		if forward {
			start++
		} else {
			start--
		}
		if idx := m.findStatusMatchIndex(query, start, forward); idx >= 0 {
			m.state.services.statusTree.Index = idx
			m.rebuildStatusContentWithHighlight()
		}
	case searchTargetLog:
		start := m.state.ui.logTable.Cursor()
		if forward {
			start++
		} else {
			start--
		}
		if idx := m.findLogMatchIndex(query, start, forward); idx >= 0 {
			m.state.ui.logTable.SetCursor(idx)
		}
	default:
		start := m.state.ui.worktreeTable.Cursor()
		if forward {
			start++
		} else {
			start--
		}
		if idx := m.findWorktreeMatchIndex(query, start, forward); idx >= 0 {
			m.state.ui.worktreeTable.SetCursor(idx)
			m.state.data.selectedIndex = idx
			return m.debouncedUpdateDetailsView()
		}
	}
	return nil
}
