package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	appscreen "github.com/chmouel/lazyworktree/internal/app/screen"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseNoteImageLine(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		line       string
		wantAlt    string
		wantTarget string
		wantOK     bool
	}{
		{name: "relative", line: "![shot](shot.png)", wantAlt: "shot", wantTarget: "shot.png", wantOK: true},
		{name: "angle brackets", line: `![shot](<space pic.png>)`, wantAlt: "shot", wantTarget: "space pic.png", wantOK: true},
		{name: "double quoted title", line: `![shot](shot.png "title")`, wantAlt: "shot", wantTarget: "shot.png", wantOK: true},
		{name: "single quoted title", line: `![shot](shot.png 'title')`, wantAlt: "shot", wantTarget: "shot.png", wantOK: true},
		{name: "indented", line: "  ![shot](shot.png)  ", wantAlt: "shot", wantTarget: "shot.png", wantOK: true},
		{name: "inline text", line: "see ![shot](shot.png)", wantOK: false},
		{name: "plain line", line: "shot.png", wantOK: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			alt, target, ok := parseNoteImageLine(tc.line)
			assert.Equal(t, tc.wantOK, ok)
			if !tc.wantOK {
				return
			}
			assert.Equal(t, tc.wantAlt, alt)
			assert.Equal(t, tc.wantTarget, target)
		})
	}
}

func TestNoteImageSegmentsLoadsLocalImages(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shot.png"), encodeTestPNG(t, 4, 3), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "space pic.png"), encodeTestPNG(t, 4, 3), 0o600))

	note := strings.Join([]string{
		"# Heading",
		"![shot](shot.png)",
		"![spaced](<space pic.png> \"caption\")",
		"![remote](https://example.com/x.png)",
		"![missing](missing.png)",
	}, "\n")

	m := newTestModel(t)
	valueStyle := testNoteValueStyle()
	segments, hasImage := m.noteImageSegments(dir, note, valueStyle)
	require.True(t, hasImage)

	images := 0
	var keys []string
	var text strings.Builder
	for _, seg := range segments {
		if seg.Image == nil {
			text.WriteString(seg.Text)
			text.WriteString("\n")
			continue
		}
		images++
		keys = append(keys, seg.Key)
	}
	require.Equal(t, 2, images)
	assert.Contains(t, keys, "img:"+filepath.Join(dir, "shot.png"))
	assert.Contains(t, keys, "img:"+filepath.Join(dir, "space pic.png"))

	body := text.String()
	assert.Contains(t, body, "Heading")
	assert.Contains(t, body, "example.com/x.png")
	assert.Contains(t, body, "missing.png")
}

func TestNoteImageSegmentsIgnoresRemoteAndMissing(t *testing.T) {
	m := newTestModel(t)
	segments, hasImage := m.noteImageSegments(t.TempDir(),
		"![remote](https://example.com/x.png)\n![missing](missing.png)", testNoteValueStyle())
	assert.False(t, hasImage)
	require.Len(t, segments, 1)
	assert.Nil(t, segments[0].Image)
	assert.Contains(t, segments[0].Text, "example.com/x.png")
	assert.Contains(t, segments[0].Text, "missing.png")
}

func TestNoteViewerKeepsLegacyContentWithoutImages(t *testing.T) {
	m := newTestModel(t)
	m.showWorktreeNoteViewer(t.TempDir(), "just text")

	ns, ok := m.state.ui.screenManager.Current().(*appscreen.NoteViewScreen)
	require.True(t, ok)
	assert.Empty(t, ns.Segments)
	assert.NotEmpty(t, ns.Viewport.GetContent())
}

func TestViewRendersNoteViewerImages(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shot.png"), encodeTestPNG(t, 8, 6), 0o600))

	m := newTestModel(t)
	m.setWindowSize(120, 40)
	m.imageSupportKnown = true
	m.imageSupport = tea.ImageSupportMsg{CellWidth: 10, CellHeight: 20}
	m.showWorktreeNoteViewer(dir, "# Heading\n![shot](shot.png)")

	ns, ok := m.state.ui.screenManager.Current().(*appscreen.NoteViewScreen)
	require.True(t, ok)
	require.NotEmpty(t, ns.Segments)

	v := m.View()
	require.Len(t, v.Images, 1)
	img := v.Images[0]
	assert.Equal(t, "img:"+filepath.Join(dir, "shot.png"), img.Key)
	assert.Equal(t, tea.FitContain, img.Fit)
	assert.Positive(t, img.X)
	assert.Positive(t, img.Y)
	require.NotNil(t, img.Clip)
	assert.Equal(t, img.X, img.Clip.Min.X)
	assert.LessOrEqual(t, img.Clip.Max.X, img.X+ns.Width)
}

func TestImageSupportMsgUpdatesNoteViewerRows(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "wide.png"), encodeTestPNG(t, 200, 50), 0o600))

	m := newTestModel(t)
	m.setWindowSize(120, 40)
	m.showWorktreeNoteViewer(dir, "![wide](wide.png)")

	ns, ok := m.state.ui.screenManager.Current().(*appscreen.NoteViewScreen)
	require.True(t, ok)
	before := strings.Count(ns.Viewport.GetContent(), "\n")

	_, _ = m.Update(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty, CellWidth: 20, CellHeight: 10})

	after := strings.Count(ns.Viewport.GetContent(), "\n")
	assert.Greater(t, after, before)
}

func TestNoteImageSegmentsSkipsFencedCodeBlocks(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "existing.png"), encodeTestPNG(t, 4, 3), 0o600))

	note := strings.Join([]string{
		"Example:",
		"```markdown",
		"![example](existing.png)",
		"",
		"still inside the fence",
		"```",
		"~~~",
		"![example](existing.png)",
		"~~~",
		"![real](existing.png)",
	}, "\n")

	m := newTestModel(t)
	segments, hasImage := m.noteImageSegments(dir, note, testNoteValueStyle())
	require.True(t, hasImage)

	images := 0
	var text strings.Builder
	for _, seg := range segments {
		if seg.Image != nil {
			images++
			continue
		}
		text.WriteString(seg.Text)
		text.WriteString("\n")
	}

	assert.Equal(t, 1, images, "only the image outside the fences may become a segment")
	require.Len(t, segments, 2, "the fenced blocks and the trailing image are not split further")
	body := text.String()
	assert.Contains(t, body, "![example](existing.png)")
	assert.Contains(t, body, "still inside the fence")
}

func TestParseNoteFence(t *testing.T) {
	t.Parallel()

	cases := []struct {
		line   string
		opens  bool
		closes bool
	}{
		{line: "```", opens: true, closes: true},
		{line: "```go", opens: true, closes: false},
		{line: "~~~", opens: true, closes: true},
		{line: "  ~~~text", opens: true, closes: false},
		{line: "    ```", opens: false},
		{line: "``", opens: false},
		{line: "plain text", opens: false},
	}
	fence := noteFence{char: '`', length: 3}
	for _, tc := range cases {
		opened, ok := parseNoteFence(tc.line)
		assert.Equal(t, tc.opens, ok, tc.line)
		if ok && opened.char == '`' {
			assert.Equal(t, tc.closes, fence.closes(tc.line), tc.line)
		}
	}

	assert.True(t, noteFence{char: '`', length: 3}.closes("````"))
	assert.False(t, noteFence{char: '`', length: 4}.closes("```"))
	assert.False(t, noteFence{char: '`', length: 3}.closes("```go"))
	assert.False(t, noteFence{char: '`', length: 3}.closes("~~~"))
}

func testNoteValueStyle() lipgloss.Style {
	return lipgloss.NewStyle()
}
