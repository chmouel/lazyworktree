package screen

import (
	"image"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/chmouel/lazyworktree/internal/theme"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testPreviewImage(width, height int) image.Image {
	return image.NewRGBA(image.Rect(0, 0, width, height))
}

func testPreviewItems(n int) []ImagePreviewItem {
	items := []ImagePreviewItem{
		{Label: "Working Tree", Image: testPreviewImage(20, 10), Key: "one", Format: "png", Bytes: 512},
		{Label: "HEAD", Image: testPreviewImage(20, 10), Key: "two", Format: "png", Bytes: 1024},
	}
	return items[:n]
}

func TestImagePreviewScreenSingleItem(t *testing.T) {
	t.Parallel()

	s := NewImagePreviewScreen("logo.png", "M • 20×10 • PNG • 512 B", testPreviewItems(1), 120, 40, theme.Dracula())
	require.Len(t, s.Items, 1)
	assert.Contains(t, s.View(), "logo.png")

	images := s.Images(5, 2, nil)
	require.Len(t, images, 1)
	assert.Equal(t, "one", images[0].Key)
	assert.Equal(t, tea.FitContain, images[0].Fit)
	assertImageInsidePopup(t, s, 5, 2, images[0])
}

func TestImagePreviewScreenSideBySide(t *testing.T) {
	t.Parallel()

	s := NewImagePreviewScreen("logo.png", "M", testPreviewItems(2), 120, 40, theme.Dracula())
	require.True(t, s.sideBySide(), "wide terminal should render both images")

	images := s.Images(5, 2, nil)
	require.Len(t, images, 2)
	assert.Equal(t, "one", images[0].Key)
	assert.Equal(t, "two", images[1].Key)
	assert.Less(t, images[0].X, images[1].X)
	assertImageInsidePopup(t, s, 5, 2, images[0])
	assertImageInsidePopup(t, s, 5, 2, images[1])
	assert.Contains(t, s.View(), "HEAD")
	assert.Contains(t, s.View(), "Working Tree")
}

func TestImagePreviewScreenTabCyclesModes(t *testing.T) {
	t.Parallel()

	s := NewImagePreviewScreen("logo.png", "M", testPreviewItems(2), 120, 40, theme.Dracula())
	require.Equal(t, ImagePreviewModeSideBySide, s.Mode)

	next, _ := s.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	first := next.(*ImagePreviewScreen)
	require.Equal(t, ImagePreviewModeFirst, first.Mode)
	firstImages := first.Images(0, 0, nil)
	require.Len(t, firstImages, 1)
	assert.Equal(t, "one", firstImages[0].Key)

	next, _ = first.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	second := next.(*ImagePreviewScreen)
	require.Equal(t, ImagePreviewModeSecond, second.Mode)
	secondImages := second.Images(0, 0, nil)
	require.Len(t, secondImages, 1)
	assert.Equal(t, "two", secondImages[0].Key)

	next, _ = second.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	require.Equal(t, ImagePreviewModeSideBySide, next.(*ImagePreviewScreen).Mode)
}

func TestImagePreviewScreenTabOnSingleItemDoesNothing(t *testing.T) {
	t.Parallel()

	s := NewImagePreviewScreen("logo.png", "M", testPreviewItems(1), 120, 40, theme.Dracula())
	next, _ := s.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	assert.Equal(t, 0, next.(*ImagePreviewScreen).Mode)
}

func TestImagePreviewScreenNarrowTerminalShowsOneImage(t *testing.T) {
	t.Parallel()

	s := NewImagePreviewScreen("logo.png", "M", testPreviewItems(2), 60, 20, theme.Dracula())
	require.Equal(t, ImagePreviewModeSideBySide, s.Mode)
	assert.False(t, s.sideBySide(), "narrow terminal should fall back to one image")

	images := s.Images(2, 1, nil)
	require.Len(t, images, 1)
	assert.Equal(t, "one", images[0].Key)
	assertImageInsidePopup(t, s, 2, 1, images[0])
}

func TestImagePreviewScreenClose(t *testing.T) {
	t.Parallel()

	for _, key := range []tea.KeyPressMsg{
		{Code: tea.KeyEscape},
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	} {
		t.Run(key.String(), func(t *testing.T) {
			closed := false
			s := NewImagePreviewScreen("logo.png", "M", testPreviewItems(1), 120, 40, theme.Dracula())
			s.OnClose = func() tea.Cmd {
				closed = true
				return nil
			}
			next, _ := s.Update(key)
			assert.Nil(t, next)
			assert.True(t, closed)
		})
	}
}

func TestImagePreviewScreenDiffFallback(t *testing.T) {
	t.Parallel()

	called := false
	s := NewImagePreviewScreen("logo.png", "M", testPreviewItems(1), 120, 40, theme.Dracula())
	s.OnOpenDiff = func() tea.Cmd {
		called = true
		return nil
	}

	next, _ := s.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	assert.Same(t, s, next)
	assert.True(t, called)
}

func assertImageInsidePopup(t *testing.T, s *ImagePreviewScreen, popupX, popupY int, img tea.Image) {
	t.Helper()
	require.NotNil(t, img.Clip)
	assert.Equal(t, img.X, img.Clip.Min.X)
	assert.Equal(t, img.Y, img.Clip.Min.Y)
	assert.Equal(t, img.Width, img.Clip.Dx())
	assert.Equal(t, img.Height, img.Clip.Dy())

	// Border is one cell on each side; stay strictly within it.
	assert.Greater(t, img.X, popupX)
	assert.LessOrEqual(t, img.X+img.Width, popupX+s.Width-1)
	assert.Greater(t, img.Y, popupY)
	assert.LessOrEqual(t, img.Y+img.Height, popupY+s.Height-1)
}
