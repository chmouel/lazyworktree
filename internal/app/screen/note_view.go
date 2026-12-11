package screen

import (
	"image"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/chmouel/lazyworktree/internal/theme"
	"github.com/chmouel/lazyworktree/internal/utils"
)

const (
	noteDefaultCellWidth  = 10
	noteDefaultCellHeight = 20
)

// NoteSegment is a block of the notes viewer: either styled text or an image.
type NoteSegment struct {
	Text  string      // ANSI-styled text block (used when Image == nil)
	Image image.Image // Decoded image (when non-nil, rendered via View.Images)
	Key   string      // Stable cache key for tea.Image
	Alt   string      // Optional alt-text caption
}

type noteImagePlacement struct {
	image  image.Image
	key    string
	line   int
	width  int
	height int
}

// NoteViewScreen displays rendered worktree notes in a pager-like modal.
type NoteViewScreen struct {
	Title    string
	Content  string
	Segments []NoteSegment
	Viewport viewport.Model
	Width    int
	Height   int
	Thm      *theme.Theme

	imageSupport    *tea.ImageSupportMsg
	imagePlacements []noteImagePlacement

	OnEdit         func() tea.Cmd
	OnEditExternal func() tea.Cmd
	OnClose        func() tea.Cmd
}

// NewNoteViewScreen creates a scrollable notes viewer modal.
func NewNoteViewScreen(title, content string, maxWidth, maxHeight int, thm *theme.Theme) *NoteViewScreen {
	s := &NoteViewScreen{
		Title: title,
		Thm:   thm,
	}
	s.Resize(maxWidth, maxHeight)
	if strings.TrimSpace(content) == "" {
		content = "  "
	}
	s.Content = content
	s.setViewportContent()
	return s
}

// Type returns the screen type.
func (s *NoteViewScreen) Type() Type {
	return TypeNoteView
}

// Resize updates modal and viewport dimensions based on terminal size.
func (s *NoteViewScreen) Resize(maxWidth, maxHeight int) {
	s.Width = 96
	s.Height = 30
	if maxWidth > 0 {
		s.Width = clampInt(int(float64(maxWidth)*0.8), 70, 120)
	}
	if maxHeight > 0 {
		s.Height = clampInt(int(float64(maxHeight)*0.8), 18, 42)
	}
	s.Viewport.SetWidth(max(1, s.Width-6))
	s.Viewport.SetHeight(max(3, s.Height-6))
	s.setViewportContent()
}

// Update handles navigation, close, and edit actions.
func (s *NoteViewScreen) Update(raw tea.Msg) (Screen, tea.Cmd) {
	msg, ok := raw.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch msg.String() {
	case keyQ, keyEsc, keyEscRaw, keyCtrlC:
		if s.OnClose != nil {
			return nil, s.OnClose()
		}
		return nil, nil
	case "e":
		if s.OnEdit != nil {
			return nil, s.OnEdit()
		}
		return s, nil
	case "E":
		if s.OnEditExternal != nil {
			return nil, s.OnEditExternal()
		}
		return s, nil
	case "j", "down":
		s.Viewport.ScrollDown(1)
		return s, nil
	case "k", "up":
		s.Viewport.ScrollUp(1)
		return s, nil
	case "ctrl+d", "space":
		s.Viewport.HalfPageDown()
		return s, nil
	case "ctrl+u":
		s.Viewport.HalfPageUp()
		return s, nil
	case "g":
		s.Viewport.GotoTop()
		return s, nil
	case "G":
		s.Viewport.GotoBottom()
		return s, nil
	}

	var cmd tea.Cmd
	s.Viewport, cmd = s.Viewport.Update(msg)
	return s, cmd
}

// View renders the notes viewer modal.
func (s *NoteViewScreen) View() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(s.Thm.Accent).
		Bold(true).
		Width(s.Width - 4).
		Align(lipgloss.Center)

	footerStyle := lipgloss.NewStyle().
		Foreground(s.Thm.MutedFg).
		Width(s.Width - 4).
		Align(lipgloss.Center)

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Thm.Accent).
		Padding(0, 1).
		Width(s.Width).
		Height(s.Height)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		titleStyle.Render(s.Title),
		s.Viewport.View(),
		footerStyle.Render("e edit • E editor • q close • j/k scroll • Ctrl+D/U half page • g/G top/bottom"),
	)

	return boxStyle.Render(content)
}

// SetTheme updates the screen theme.
func (s *NoteViewScreen) SetTheme(thm *theme.Theme) {
	s.Thm = thm
}

// SetSegments replaces the viewer body with text and image segments.
func (s *NoteViewScreen) SetSegments(segments []NoteSegment) {
	s.Segments = segments
	s.setViewportContent()
}

// SetImageSupport records the terminal image capabilities used for cell sizing.
func (s *NoteViewScreen) SetImageSupport(support *tea.ImageSupportMsg) {
	s.imageSupport = support
	s.setViewportContent()
}

func (s *NoteViewScreen) setViewportContent() {
	vpWidth := s.Viewport.Width()
	if vpWidth <= 0 {
		return
	}
	if len(s.Segments) == 0 {
		s.imagePlacements = nil
		s.Viewport.SetContent(utils.WrapANSIContent(s.Content, vpWidth))
		return
	}

	maxRows := max(3, min(16, s.Viewport.Height()-2))
	lines := make([]string, 0, len(s.Segments))
	placements := make([]noteImagePlacement, 0, len(s.Segments))
	captionStyle := lipgloss.NewStyle().Foreground(s.Thm.MutedFg)

	for _, seg := range s.Segments {
		if seg.Image == nil {
			if seg.Text == "" {
				continue
			}
			lines = append(lines, strings.Split(utils.WrapANSIContent(seg.Text, vpWidth), "\n")...)
			continue
		}

		cols, rows := s.imageCellSize(seg.Image, vpWidth)
		cols = clampInt(cols, 1, vpWidth)
		rows = clampInt(rows, 1, maxRows)
		placements = append(placements, noteImagePlacement{
			image:  seg.Image,
			key:    seg.Key,
			line:   len(lines),
			width:  cols,
			height: rows,
		})
		for range rows {
			lines = append(lines, "")
		}
		if strings.TrimSpace(seg.Alt) != "" {
			caption := captionStyle.Render(seg.Alt)
			lines = append(lines, strings.Split(utils.WrapANSIContent(caption, vpWidth), "\n")...)
		}
	}

	s.imagePlacements = placements
	s.Viewport.SetContent(strings.Join(lines, "\n"))
}

func (s *NoteViewScreen) imageCellSize(img image.Image, width int) (int, int) {
	support := tea.ImageSupportMsg{CellWidth: noteDefaultCellWidth, CellHeight: noteDefaultCellHeight}
	if s.imageSupport != nil {
		support = *s.imageSupport
	}
	return support.ImageSize(img, width, 0)
}

// Images returns the screen-space images for the visible viewport region.
func (s *NoteViewScreen) Images(popupX, popupY int) []tea.Image {
	if len(s.imagePlacements) == 0 {
		return nil
	}

	titleHeight := max(1, lipgloss.Height(lipgloss.NewStyle().Width(max(1, s.Width-4)).Render(s.Title)))
	vpX := popupX + 2 // border + left padding
	vpY := popupY + 1 + titleHeight
	vpW := max(1, s.Viewport.Width())
	vpH := max(1, s.Viewport.Height())
	clip := image.Rect(vpX, vpY, vpX+vpW, vpY+vpH)

	offset := s.Viewport.YOffset()
	images := make([]tea.Image, 0, len(s.imagePlacements))
	for _, p := range s.imagePlacements {
		y := vpY + p.line - offset
		if y+p.height <= vpY || y >= vpY+vpH {
			continue
		}
		images = append(images, tea.Image{
			Image:  p.image,
			Key:    p.key,
			X:      vpX,
			Y:      y,
			Width:  p.width,
			Height: p.height,
			Fit:    tea.FitContain,
			Clip:   &clip,
		})
	}
	return images
}
