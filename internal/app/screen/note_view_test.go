package screen

import (
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/chmouel/lazyworktree/internal/theme"
)

func TestNoteViewScreenType(t *testing.T) {
	s := NewNoteViewScreen("Notes", "line one", 120, 40, theme.Dracula())
	if s.Type() != TypeNoteView {
		t.Fatalf("expected TypeNoteView, got %v", s.Type())
	}
}

func TestNoteViewScreenEditClosesAndCallsCallback(t *testing.T) {
	s := NewNoteViewScreen("Notes", "line one", 120, 40, theme.Dracula())
	called := false
	s.OnEdit = func() tea.Cmd {
		called = true
		return nil
	}

	next, _ := s.Update(tea.KeyPressMsg{Code: 'e', Text: string('e')})
	if next != nil {
		t.Fatal("expected screen to close on edit")
	}
	if !called {
		t.Fatal("expected edit callback to be called")
	}
}

func TestNoteViewScreenScrollKeys(t *testing.T) {
	content := "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nline 10\nline 11\nline 12\nline 13\nline 14"
	s := NewNoteViewScreen("Notes", content, 80, 18, theme.Dracula())

	start := s.Viewport.YOffset()
	next, _ := s.Update(tea.KeyPressMsg{Code: 'j', Text: string('j')})
	updated := next.(*NoteViewScreen)
	if updated.Viewport.YOffset() <= start {
		t.Fatalf("expected y offset to increase after scroll down, start=%d now=%d", start, updated.Viewport.YOffset())
	}

	next, _ = updated.Update(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	updated = next.(*NoteViewScreen)
	if updated.Viewport.YOffset() != 0 {
		t.Fatalf("expected y offset to return to top after ctrl+u, got %d", updated.Viewport.YOffset())
	}
}

func TestNoteViewScreenEditExternalClosesAndCallsCallback(t *testing.T) {
	s := NewNoteViewScreen("Notes", "line one", 120, 40, theme.Dracula())
	called := false
	s.OnEditExternal = func() tea.Cmd {
		called = true
		return nil
	}

	next, _ := s.Update(tea.KeyPressMsg{Code: 'E', Text: string('E')})
	if next != nil {
		t.Fatal("expected screen to close on edit external")
	}
	if !called {
		t.Fatal("expected edit external callback to be called")
	}
}

func TestNoteViewScreenEditExternalNoCallbackIsNoop(t *testing.T) {
	s := NewNoteViewScreen("Notes", "line one", 120, 40, theme.Dracula())

	next, _ := s.Update(tea.KeyPressMsg{Code: 'E', Text: string('E')})
	if next != s {
		t.Fatal("expected screen to remain when no OnEditExternal callback is set")
	}
}

func TestNoteViewScreenWrapsLongLines(t *testing.T) {
	content := strings.Repeat("a", 240)
	s := NewNoteViewScreen("Notes", content, 90, 20, theme.Dracula())
	if !strings.Contains(s.Viewport.View(), "\n") {
		t.Fatalf("expected wrapped content in viewport view, got %q", s.Viewport.View())
	}
}

func TestNoteViewScreenWrapsStyledContentWithoutLeakingANSITails(t *testing.T) {
	thm := theme.Dracula()
	content := lipgloss.NewStyle().
		Foreground(thm.TextFg).
		Render("- Linked Jira: [SRVKP-10952] " + strings.Repeat("a", 160))

	s := NewNoteViewScreen("Notes", content, 70, 18, thm)
	plain := ansi.Strip(s.Viewport.View())

	if strings.Contains(plain, "38;2;") {
		t.Fatalf("expected wrapped viewer content to hide raw ANSI fragments, got %q", plain)
	}
	if !strings.Contains(plain, "Linked Jira: [SRVKP-10952]") {
		t.Fatalf("expected note content to remain visible, got %q", plain)
	}
}

func testNoteImage(w, h int) image.Image {
	return image.NewRGBA(image.Rect(0, 0, w, h))
}

func TestNoteViewScreenSegmentLayout(t *testing.T) {
	s := NewNoteViewScreen("Notes", "", 120, 40, theme.Dracula())
	s.SetImageSupport(&tea.ImageSupportMsg{CellWidth: 10, CellHeight: 20})
	s.SetSegments([]NoteSegment{
		{Text: "before"},
		{Image: testNoteImage(100, 100), Key: "img:test", Alt: "caption"},
		{Text: "after"},
	})

	if got := len(s.imagePlacements); got != 1 {
		t.Fatalf("expected 1 image placement, got %d", got)
	}
	p := s.imagePlacements[0]
	if p.line != 1 {
		t.Fatalf("expected image at line 1, got %d", p.line)
	}
	if p.width != s.Viewport.Width() {
		t.Fatalf("expected image width %d, got %d", s.Viewport.Width(), p.width)
	}
	if p.height != 16 {
		t.Fatalf("expected image height clamped to 16, got %d", p.height)
	}
	// 100x100 at 90x20px cells wants 45 rows, clamped to 16.
	lines := strings.Split(s.Viewport.GetContent(), "\n")
	if lines[0] != "before" {
		t.Fatalf("expected text before image, got %q", lines[0])
	}
	if ansi.Strip(lines[17]) != "caption" {
		t.Fatalf("expected caption after image rows, got %q", lines[17])
	}
	if ansi.Strip(lines[18]) != "after" {
		t.Fatalf("expected trailing text after caption, got %q", lines[18])
	}
}

func TestNoteViewScreenImagesCoordinatesAndClip(t *testing.T) {
	s := NewNoteViewScreen("Notes", "", 120, 40, theme.Dracula())
	s.SetSegments([]NoteSegment{
		{Text: "before"},
		{Image: testNoteImage(100, 100), Key: "img:test"},
	})

	images := s.Images(2, 2)
	if len(images) != 1 {
		t.Fatalf("expected 1 image, got %d", len(images))
	}
	img := images[0]
	vpX := 4 // popupX + border + padding
	vpY := 4 // popupY + border + title line
	if img.X != vpX || img.Y != vpY+1 {
		t.Fatalf("expected image at (%d,%d), got (%d,%d)", vpX, vpY+1, img.X, img.Y)
	}
	if img.Width != s.Viewport.Width() || img.Height != 16 {
		t.Fatalf("unexpected image size %dx%d", img.Width, img.Height)
	}
	if img.Fit != tea.FitContain {
		t.Fatalf("expected FitContain, got %v", img.Fit)
	}
	if img.Key != "img:test" {
		t.Fatalf("expected key to be preserved, got %q", img.Key)
	}
	want := image.Rect(vpX, vpY, vpX+s.Viewport.Width(), vpY+s.Viewport.Height())
	if img.Clip == nil || *img.Clip != want {
		t.Fatalf("expected clip %v, got %v", want, img.Clip)
	}
}

func TestNoteViewScreenImagesFollowScroll(t *testing.T) {
	s := NewNoteViewScreen("Notes", "", 120, 40, theme.Dracula())
	s.SetSegments([]NoteSegment{
		{Image: testNoteImage(100, 100), Key: "img:test"},
		{Text: strings.Repeat("line\n", 60)},
	})

	baseY := s.Images(2, 2)[0].Y

	s.Viewport.SetYOffset(1)
	if got := s.Images(2, 2)[0].Y; got != baseY-1 {
		t.Fatalf("expected image to shift up by one row, got %d want %d", got, baseY-1)
	}

	// Partially visible images stay clipped to the viewport rect.
	s.Viewport.SetYOffset(3)
	partial := s.Images(2, 2)
	if len(partial) != 1 {
		t.Fatalf("expected partially visible image to be kept, got %d", len(partial))
	}
	if partial[0].Clip == nil || partial[0].Y >= partial[0].Clip.Min.Y {
		t.Fatalf("expected partially visible image to start above the clip, got Y=%d", partial[0].Y)
	}

	// Once the whole image scrolls past the viewport it is dropped.
	s.Viewport.SetYOffset(20)
	if got := s.Images(2, 2); len(got) != 0 {
		t.Fatalf("expected scrolled-out image to be hidden, got %d", len(got))
	}
}

func TestNoteViewScreenSetImageSupportResizesRows(t *testing.T) {
	s := NewNoteViewScreen("Notes", "", 120, 40, theme.Dracula())
	s.SetSegments([]NoteSegment{{Image: testNoteImage(200, 50), Key: "img:test"}})
	defaultRows := s.imagePlacements[0].height

	s.SetImageSupport(&tea.ImageSupportMsg{CellWidth: 20, CellHeight: 10})
	tallRows := s.imagePlacements[0].height
	if tallRows == defaultRows {
		t.Fatalf("expected taller cells to change row count, both %d", defaultRows)
	}
	if tallRows != 16 {
		t.Fatalf("expected clamped 16 rows for tall cells, got %d", tallRows)
	}
}

func TestNoteViewScreenResizeRewrapsSegmentOffsets(t *testing.T) {
	s := NewNoteViewScreen("Notes", "", 120, 40, theme.Dracula())
	s.SetSegments([]NoteSegment{
		{Text: strings.Repeat("a", 160)},
		{Image: testNoteImage(100, 100), Key: "img:test"},
	})
	before := s.imagePlacements[0].line

	s.Resize(80, 40)
	after := s.imagePlacements[0].line
	if after <= before {
		t.Fatalf("expected image line to shift after re-wrap, before=%d after=%d", before, after)
	}
}
