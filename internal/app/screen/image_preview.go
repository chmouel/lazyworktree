package screen

import (
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/chmouel/lazyworktree/internal/theme"
)

// Image preview view modes.
const (
	ImagePreviewModeSideBySide = 0
	ImagePreviewModeFirst      = 1
	ImagePreviewModeSecond     = 2
)

const (
	imagePreviewMinSideBySideWidth = 70
	imagePreviewPanelGap           = 2
)

// ImagePreviewItem is a single image shown by ImagePreviewScreen.
type ImagePreviewItem struct {
	Label  string
	Image  image.Image
	Key    string
	Format string
	Bytes  int
}

// ImagePreviewScreen renders one or two images inside a modal popup.
type ImagePreviewScreen struct {
	Title    string
	Subtitle string
	Items    []ImagePreviewItem
	Mode     int
	Width    int
	Height   int
	Thm      *theme.Theme

	OnOpenDiff func() tea.Cmd
	OnClose    func() tea.Cmd
}

// NewImagePreviewScreen creates an image preview modal.
func NewImagePreviewScreen(title, subtitle string, items []ImagePreviewItem, maxWidth, maxHeight int, thm *theme.Theme) *ImagePreviewScreen {
	s := &ImagePreviewScreen{
		Title:    title,
		Subtitle: subtitle,
		Items:    items,
		Thm:      thm,
	}
	s.Resize(maxWidth, maxHeight)
	return s
}

// Type returns the screen type.
func (s *ImagePreviewScreen) Type() Type {
	return TypeImagePreview
}

// Resize updates the popup dimensions based on terminal size.
func (s *ImagePreviewScreen) Resize(maxWidth, maxHeight int) {
	s.Width = 96
	s.Height = 30
	if maxWidth > 0 {
		s.Width = clampInt(int(float64(maxWidth)*0.85), 60, 130)
		s.Width = min(s.Width, maxWidth)
	}
	if maxHeight > 0 {
		s.Height = clampInt(int(float64(maxHeight)*0.85), 18, 44)
		s.Height = min(s.Height, maxHeight)
	}
	s.Width = max(s.Width, 20)
	s.Height = max(s.Height, 8)
}

// Update handles close, mode cycling, and the text diff fallback.
func (s *ImagePreviewScreen) Update(raw tea.Msg) (Screen, tea.Cmd) {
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
	case keyTab:
		if len(s.Items) == 2 {
			s.Mode = (s.Mode + 1) % 3
		}
		return s, nil
	case keyShiftTab:
		if len(s.Items) == 2 {
			s.Mode = (s.Mode + 2) % 3
		}
		return s, nil
	case "d":
		if s.OnOpenDiff != nil {
			return s, s.OnOpenDiff()
		}
		return s, nil
	}
	return s, nil
}

// View renders the image preview modal.
func (s *ImagePreviewScreen) View() string {
	contentWidth := max(1, s.Width-4)

	titleStyle := lipgloss.NewStyle().
		Foreground(s.Thm.Accent).
		Bold(true).
		Width(contentWidth).
		Align(lipgloss.Center)
	subtitleStyle := lipgloss.NewStyle().
		Foreground(s.Thm.MutedFg).
		Width(contentWidth).
		Align(lipgloss.Center)
	footerStyle := lipgloss.NewStyle().
		Foreground(s.Thm.MutedFg).
		Width(contentWidth).
		Align(lipgloss.Center)

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(s.Thm.Accent).
		Padding(0, 1).
		Width(s.Width).
		Height(s.Height)

	lines := []string{
		titleStyle.Render(ansi.Truncate(s.Title, contentWidth, "")),
		subtitleStyle.Render(ansi.Truncate(s.Subtitle, contentWidth, "")),
	}
	lines = append(lines, s.imageAreaLines(contentWidth)...)
	lines = append(lines, footerStyle.Render(s.footerHint()))

	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// SetTheme updates the screen theme.
func (s *ImagePreviewScreen) SetTheme(thm *theme.Theme) {
	s.Thm = thm
}

// Images returns the screen-space rectangles for the displayed images.
func (s *ImagePreviewScreen) Images(popupX, popupY int, support *tea.ImageSupportMsg) []tea.Image {
	_ = support
	items := s.displayedItems()
	if len(items) == 0 {
		return nil
	}

	leftPad := 2
	contentWidth := max(1, s.Width-4)
	imageTop := popupY + 3 // border + title + subtitle
	imageHeight := max(1, s.Height-5)
	images := make([]tea.Image, 0, len(items))

	if len(items) == 2 {
		// The per-panel label row sits between the subtitle and the images.
		imageTop++
		imageHeight = max(1, s.Height-6)
		panelWidth := max(1, (contentWidth-imagePreviewPanelGap)/2)
		leftX := popupX + leftPad
		rightX := leftX + panelWidth + imagePreviewPanelGap
		rects := []image.Rectangle{
			image.Rect(leftX, imageTop, leftX+panelWidth, imageTop+imageHeight),
			image.Rect(rightX, imageTop, rightX+panelWidth, imageTop+imageHeight),
		}
		for i, item := range items {
			clip := rects[i]
			images = append(images, tea.Image{
				Image:  item.Image,
				Key:    item.Key,
				X:      clip.Min.X,
				Y:      clip.Min.Y,
				Width:  clip.Dx(),
				Height: clip.Dy(),
				Fit:    tea.FitContain,
				Clip:   &clip,
			})
		}
		return images
	}

	clip := image.Rect(popupX+leftPad, imageTop, popupX+leftPad+contentWidth, imageTop+imageHeight)
	item := items[0]
	images = append(images, tea.Image{
		Image:  item.Image,
		Key:    item.Key,
		X:      clip.Min.X,
		Y:      clip.Min.Y,
		Width:  clip.Dx(),
		Height: clip.Dy(),
		Fit:    tea.FitContain,
		Clip:   &clip,
	})
	return images
}

func (s *ImagePreviewScreen) sideBySide() bool {
	return len(s.Items) == 2 && s.Mode == ImagePreviewModeSideBySide && s.Width >= imagePreviewMinSideBySideWidth
}

func (s *ImagePreviewScreen) displayedItems() []ImagePreviewItem {
	switch {
	case len(s.Items) == 0:
		return nil
	case len(s.Items) == 1:
		return s.Items[:1]
	case s.sideBySide():
		return s.Items[:2]
	case s.Mode == ImagePreviewModeSecond:
		return s.Items[1:2]
	default:
		return s.Items[:1]
	}
}

func (s *ImagePreviewScreen) imageAreaLines(contentWidth int) []string {
	height := max(0, s.Height-5)
	if height == 0 {
		return nil
	}
	lines := make([]string, height)
	if !s.sideBySide() {
		for i := range lines {
			lines[i] = strings.Repeat(" ", contentWidth)
		}
		return lines
	}

	panelWidth := max(1, (contentWidth-imagePreviewPanelGap)/2)
	labelStyle := lipgloss.NewStyle().Foreground(s.Thm.MutedFg).Width(panelWidth).Align(lipgloss.Center)
	leftLabel := labelStyle.Render(ansi.Truncate(s.Items[0].Label, panelWidth, ""))
	rightLabel := labelStyle.Render(ansi.Truncate(s.Items[1].Label, panelWidth, ""))
	lines[0] = leftLabel + strings.Repeat(" ", imagePreviewPanelGap) + rightLabel
	for i := 1; i < height; i++ {
		lines[i] = strings.Repeat(" ", contentWidth)
	}
	return lines
}

func (s *ImagePreviewScreen) footerHint() string {
	hints := make([]string, 0, 3)
	if len(s.Items) == 2 {
		hints = append(hints, "Tab: toggle")
	}
	if s.OnOpenDiff != nil {
		hints = append(hints, "d: text diff")
	}
	hints = append(hints, "q/Esc: close")
	return strings.Join(hints, " • ")
}
