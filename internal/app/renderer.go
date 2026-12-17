package app

import (
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/chmouel/lazyworktree/internal/app/screen"
	"github.com/chmouel/lazyworktree/internal/app/state"
)

// View renders the active screen for the Bubble Tea program.
func (m *Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.ReportFocus = true
	v.WindowTitle = m.windowTitle()
	if m.loading.active {
		v.ProgressBar = tea.NewProgressBar(tea.ProgressBarIndeterminate, 0)
	}

	if m.quitting {
		return v
	}

	// Wait for window size before rendering full UI
	if m.state.view.WindowWidth == 0 || m.state.view.WindowHeight == 0 {
		v.SetContent("Loading...")
		return v
	}

	// Always render base layout first to allow overlays
	layout := m.computeLayout()
	m.ensureRenderStyles()
	m.applyLayout(layout)

	header := m.renderHeader(layout)
	footer := m.renderFooter(layout)
	body := m.renderBody(layout)

	// Truncate body to fit, leaving room for header and footer
	maxBodyLines := m.state.view.WindowHeight - 3 // 2 for header (with border), 1 for footer
	if layout.filterHeight > 0 {
		maxBodyLines--
	}
	body = truncateToHeight(body, maxBodyLines)

	sections := []string{header}
	if layout.filterHeight > 0 {
		sections = append(sections, m.renderFilter(layout))
	}
	sections = append(sections, body, footer)

	baseView := lipgloss.JoinVertical(lipgloss.Left, sections...)

	// New path: render screens from screen manager
	if m.state.ui.screenManager.IsActive() {
		scr := m.state.ui.screenManager.Current()
		switch scr.Type() {
		case screen.TypeWelcome, screen.TypeTrust:
			// Full-screen replacement for welcome/trust screens
			content := scr.View()
			if m.state.view.WindowWidth > 0 && m.state.view.WindowHeight > 0 {
				v.SetContent(lipgloss.Place(m.state.view.WindowWidth, m.state.view.WindowHeight, lipgloss.Center, lipgloss.Center, content))
				return v
			}
			v.SetContent(content)
			return v
		case screen.TypeCommit:
			// Resize viewport to fit window
			if cs, ok := scr.(*screen.CommitScreen); ok {
				vpWidth := int(float64(m.state.view.WindowWidth) * 0.95)
				if m.state.view.WindowWidth >= 80 {
					vpWidth = max(80, vpWidth)
				} else {
					vpWidth = max(20, vpWidth)
				}
				vpHeight := max(20, int(float64(m.state.view.WindowHeight)*0.85))
				cs.Viewport.SetWidth(vpWidth)
				cs.Viewport.SetHeight(vpHeight)
			}
			v.SetContent(m.overlayPopup(baseView, scr.View(), 2))
			return v
		case screen.TypeNoteView:
			if ns, ok := scr.(*screen.NoteViewScreen); ok {
				ns.Resize(m.state.view.WindowWidth, m.state.view.WindowHeight)
				rendered, popupX, popupY := m.overlayPopupOrigin(baseView, scr.View(), 2)
				v.SetContent(rendered)
				v.Images = ns.Images(popupX, popupY)
				return v
			}
			v.SetContent(m.overlayPopup(baseView, scr.View(), 2))
			return v
		case screen.TypeImagePreview:
			if ips, ok := scr.(*screen.ImagePreviewScreen); ok {
				ips.Resize(m.state.view.WindowWidth, m.state.view.WindowHeight)
				rendered, popupX, popupY := m.overlayPopupOrigin(baseView, scr.View(), 2)
				var support *tea.ImageSupportMsg
				if m.imageSupportKnown {
					support = &m.imageSupport
				}
				v.SetContent(rendered)
				v.Images = ips.Images(popupX, popupY, support)
				return v
			}
			v.SetContent(m.overlayPopup(baseView, scr.View(), 2))
			return v
		case screen.TypeTaskboard:
			if ts, ok := scr.(*screen.TaskboardScreen); ok {
				ts.Resize(m.state.view.WindowWidth, m.state.view.WindowHeight)
			}
			v.SetContent(m.overlayPopup(baseView, scr.View(), 2))
			return v
		case screen.TypeHelp:
			if hs, ok := scr.(*screen.HelpScreen); ok {
				hs.SetSize(m.state.view.WindowWidth, m.state.view.WindowHeight)
			}
			v.SetContent(m.overlayPopup(baseView, scr.View(), 3))
			return v
		case screen.TypePRSelect:
			// PR selection screen with 2-margin popup
			v.SetContent(m.overlayPopup(baseView, scr.View(), 2))
			return v
		case screen.TypePalette:
			v.SetContent(m.overlayPopup(baseView, scr.View(), 3))
			return v
		default:
			// Default: overlay popup
			v.SetContent(m.overlayPopup(baseView, scr.View(), 3))
			return v
		}
	}

	v.SetContent(baseView)
	v.Images = m.infoAvatarImages(layout, lipgloss.Height(header), layout.filterHeight)
	return v
}

// infoAvatarImages places the reserved avatar badges in screen space. The Info
// pane is a bordered, padded block around an inner box with its own border,
// padding and a title line, so the viewport origin is offset by both frames.
func (m *Model) infoAvatarImages(layout layoutDims, headerHeight, filterHeight int) []tea.Image {
	if len(m.infoAvatarPlacements) == 0 {
		return nil
	}
	vpX, vpY, vpW, vpH, ok := m.infoViewportScreenRect(layout, headerHeight, filterHeight)
	if !ok || vpW <= 0 || vpH <= 0 {
		return nil
	}
	clip := image.Rect(vpX, vpY, vpX+vpW, vpY+vpH)
	offset := m.state.ui.infoViewport.YOffset()
	lines := strings.Split(m.state.ui.infoViewport.GetContent(), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	images := make([]tea.Image, 0, len(m.infoAvatarPlacements))
	for _, placement := range m.infoAvatarPlacements {
		img := m.avatarImageReady(placement.url)
		if img == nil || img.Img == nil {
			continue
		}
		visualRow, visualCol := infoVisualPosition(lines, vpW, placement.line, placement.col)
		row := vpY + visualRow - offset
		col := vpX + visualCol
		if row < vpY || row >= vpY+vpH || col+2 <= vpX || col >= vpX+vpW {
			continue
		}
		images = append(images, tea.Image{
			Image:  img.Img,
			Key:    img.Key,
			X:      col,
			Y:      row,
			Width:  2,
			Height: 1,
			Fit:    tea.FitContain,
			Clip:   &clip,
		})
	}
	return images
}

// infoVisualPosition maps a logical line and column in the Info content to the
// visual row and column the soft-wrapped viewport draws it at, where a line
// wider than the viewport occupies ceil(width/vpWidth) rows
func infoVisualPosition(lines []string, vpWidth, line, col int) (int, int) {
	if vpWidth <= 0 {
		return line, col
	}
	row := 0
	for i := range min(line, len(lines)) {
		row += infoVisualLineHeight(lines[i], vpWidth)
	}
	return row + col/vpWidth, col % vpWidth
}

func infoVisualLineHeight(line string, vpWidth int) int {
	width := ansi.StringWidth(line)
	if width <= vpWidth {
		return 1
	}
	return (width + vpWidth - 1) / vpWidth
}

// infoViewportScreenRect returns the screen-space rectangle of the Info
// viewport for the current layout and focus state.
func (m *Model) infoViewportScreenRect(layout layoutDims, headerHeight, filterHeight int) (int, int, int, int, bool) {
	const (
		// paneInset is the pane block's left border plus its horizontal padding.
		paneInset = 2
		// boxInset is the inner box's left border plus its horizontal padding.
		boxInset = 2
		// boxVerticalInset is the inner box's top border plus the title line.
		boxVerticalInset = 2
		// paneTopBorder is the pane block's single top border line.
		paneTopBorder = 1
	)

	bodyTop := headerHeight + filterHeight
	zoomed := m.state.view.ZoomedPane
	if zoomed == paneGitStatus && !layout.hasGitStatus {
		zoomed = -1
	}

	var paneX, paneY, boxWidth, boxHeight int
	switch {
	case zoomed >= 0:
		if zoomed != paneInfo {
			return 0, 0, 0, 0, false
		}
		paneX = 0
		paneY = bodyTop
		boxWidth = layout.rightInnerWidth
		boxHeight = layout.rightTopInnerHeight
	case layout.layoutMode == state.LayoutCompact:
		if m.state.view.FocusedPane != paneInfo {
			return 0, 0, 0, 0, false
		}
		paneX = 0
		paneY = bodyTop
		boxWidth = layout.rightInnerWidth
		boxHeight = layout.rightTopInnerHeight
	case layout.layoutMode == state.LayoutTop:
		paneX = 0
		paneY = bodyTop + m.topLayoutInfoRow(layout)
		boxWidth = layout.bottomLeftInnerWidth
		boxHeight = layout.bottomLeftInnerHeight
	default:
		paneX = layout.leftWidth + layout.gapX
		paneY = bodyTop
		boxWidth = layout.rightInnerWidth
		boxHeight = layout.rightTopInnerHeight
	}

	vpX := paneX + paneInset + boxInset
	vpY := paneY + paneTopBorder + boxVerticalInset
	vpW := boxWidth - paneInset - boxInset
	vpH := boxHeight - boxVerticalInset - 1
	return vpX, vpY, vpW, vpH, true
}

// overlayPopup overlays a popup on top of the base view, preserving
// the portions of the base that fall outside the popup bounds so that
// underlying box borders remain visible.
func (m *Model) overlayPopup(base, popup string, marginTop int) string {
	rendered, _, _ := m.overlayPopupOrigin(base, popup, marginTop)
	return rendered
}

// overlayPopupOrigin overlays a popup and returns the popup's top-left
// coordinate so screen-space images can share the exact same origin.
func (m *Model) overlayPopupOrigin(base, popup string, marginTop int) (string, int, int) {
	if base == "" || popup == "" {
		return base, 0, 0
	}

	baseLines := strings.Split(base, "\n")
	popupLines := strings.Split(popup, "\n")

	if len(baseLines) == 0 {
		return popup, 0, 0
	}

	baseWidth := lipgloss.Width(baseLines[0])
	popupWidth := lipgloss.Width(popupLines[0])

	leftPad := max((baseWidth-popupWidth)/2, 0)
	leftStyle := m.renderStyles.overlayLeftStyle.Width(leftPad)
	lineStyle := m.renderStyles.overlayLineStyle.Width(baseWidth)

	for i, line := range popupLines {
		row := marginTop + i
		if row >= len(baseLines) {
			break
		}

		// Preserve left and right portions of the base line using
		// ANSI-aware truncation so box borders stay intact.
		leftPart := leftStyle.Render(ansi.Truncate(baseLines[row], leftPad, ""))
		rightPart := ansi.TruncateLeft(baseLines[row], leftPad+popupWidth, "")

		baseLines[row] = lineStyle.Render(leftPart + line + rightPart)
	}

	return strings.Join(baseLines, "\n"), leftPad, marginTop
}

// truncateToHeight ensures output doesn't exceed maxLines.
func truncateToHeight(s string, maxLines int) string {
	if maxLines <= 0 || s == "" {
		return ""
	}
	lines := 1
	for i := range len(s) {
		if s[i] != '\n' {
			continue
		}
		lines++
		if lines > maxLines {
			return s[:i]
		}
	}
	return s
}

// truncateToHeightFromEnd returns the last maxLines lines from the string.
// Useful for git errors where the actual error is at the end.
func truncateToHeightFromEnd(s string, maxLines int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return strings.Join(lines, "\n")
}
