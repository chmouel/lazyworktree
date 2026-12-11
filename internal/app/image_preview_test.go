package app

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appscreen "github.com/chmouel/lazyworktree/internal/app/screen"
	"github.com/chmouel/lazyworktree/internal/config"
	"github.com/chmouel/lazyworktree/internal/models"
)

func encodeTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func TestIsPreviewableImagePath(t *testing.T) {
	t.Parallel()

	assert.True(t, isPreviewableImagePath("logo.png"))
	assert.True(t, isPreviewableImagePath("photo.JPG"))
	assert.True(t, isPreviewableImagePath("photo.jpeg"))
	assert.True(t, isPreviewableImagePath("anim.GIF"))
	assert.False(t, isPreviewableImagePath("README.md"))
	assert.False(t, isPreviewableImagePath("archive.png.zip"))
	assert.False(t, isPreviewableImagePath(""))
}

func TestLoadPreviewImageFromDisk(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "img.png")
	require.NoError(t, os.WriteFile(path, encodeTestPNG(t, 8, 6), 0o600))

	img, format, size, err := loadPreviewImageFromDisk(path)
	require.NoError(t, err)
	assert.Equal(t, "png", format)
	assert.Equal(t, 8, img.Bounds().Dx())
	assert.Equal(t, 6, img.Bounds().Dy())
	assert.Positive(t, size)
}

func TestLoadPreviewImageFromGit(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) // #nosec G204 -- test helper with controlled paths
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	runGit("init")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")

	path := filepath.Join(dir, "img.png")
	require.NoError(t, os.WriteFile(path, encodeTestPNG(t, 4, 3), 0o600))
	runGit("add", "img.png")
	runGit("commit", "-m", "add image")

	img, format, size, err := loadPreviewImageFromGit(context.Background(), dir, "HEAD:img.png")
	require.NoError(t, err)
	assert.Equal(t, "png", format)
	assert.Equal(t, 4, img.Bounds().Dx())
	assert.Positive(t, size)
}

func TestLoadWorktreeImagePreviewFallsBackOnDecodeError(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	wt := &models.WorktreeInfo{Path: dir, Branch: featureBranch}
	m := newReviewerModel(t, &config.AppConfig{IconSet: "text"}, wt)

	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.png"), []byte("not an image"), 0o600))

	fallback := func() tea.Msg { return "fallback" }
	cmd := m.loadWorktreeImagePreview(StatusFile{Filename: "broken.png", Status: "M."}, wt, fallback)
	require.NotNil(t, cmd)

	msg, ok := cmd().(imagePreviewLoadedMsg)
	require.True(t, ok)
	assert.Empty(t, msg.items, "undecodable images should fall back to the text diff")
	require.NotNil(t, msg.fallbackCmd)
	assert.Equal(t, "fallback", msg.fallbackCmd())
}

func TestLoadWorktreeImagePreviewLoadsDiskAndHEAD(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) // #nosec G204 -- test helper with controlled paths
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	runGit("init")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")

	path := filepath.Join(dir, "img.png")
	require.NoError(t, os.WriteFile(path, encodeTestPNG(t, 4, 3), 0o600))
	runGit("add", "img.png")
	runGit("commit", "-m", "add image")
	require.NoError(t, os.WriteFile(path, encodeTestPNG(t, 5, 4), 0o600))

	wt := &models.WorktreeInfo{Path: dir, Branch: featureBranch}
	m := newReviewerModel(t, &config.AppConfig{IconSet: "text"}, wt)

	cmd := m.loadWorktreeImagePreview(StatusFile{Filename: "img.png", Status: "M."}, wt, nil)
	require.NotNil(t, cmd)
	msg := cmd().(imagePreviewLoadedMsg)
	require.Len(t, msg.items, 2)
	assert.Equal(t, "Working Tree", msg.items[0].Label)
	assert.Equal(t, "HEAD", msg.items[1].Label)
	assert.Equal(t, 5, msg.items[0].Image.Bounds().Dx())
	assert.Equal(t, 4, msg.items[1].Image.Bounds().Dx())
}

func TestLoadPreviewImageFromGitRejectsOversizedBlob(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) // #nosec G204 -- test helper with controlled paths
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	runGit("init")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")

	// A blob well past the preview limit: git show blocks once the pipe fills
	// up, so the loader must stop it instead of waiting on it.
	big := bytes.Repeat([]byte("a"), maxPreviewImageBytes+(8<<20))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "big.png"), big, 0o600))
	runGit("add", "big.png")
	runGit("commit", "-m", "add big image")

	type result struct {
		err error
	}
	done := make(chan result, 1)
	go func() {
		_, _, _, err := loadPreviewImageFromGit(context.Background(), dir, "HEAD:big.png")
		done <- result{err: err}
	}()

	select {
	case got := <-done:
		require.ErrorIs(t, got.err, errPreviewImageTooLarge)
	case <-time.After(30 * time.Second):
		t.Fatal("loadPreviewImageFromGit hung on an oversized blob")
	}
}

func TestLoadWorktreeImagePreviewUsesOldPathForRenames(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) // #nosec G204 -- test helper with controlled paths
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	runGit("init")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")

	oldPath := filepath.Join(dir, "old.png")
	require.NoError(t, os.WriteFile(oldPath, encodeTestPNG(t, 4, 3), 0o600))
	runGit("add", "old.png")
	runGit("commit", "-m", "add image")

	newPath := filepath.Join(dir, "renamed.png")
	require.NoError(t, os.Rename(oldPath, newPath))
	require.NoError(t, os.WriteFile(newPath, encodeTestPNG(t, 6, 5), 0o600))
	// The rename is only reported with the old path once staged.
	runGit("add", "old.png", "renamed.png")

	wt := &models.WorktreeInfo{Path: dir, Branch: featureBranch}
	m := newReviewerModel(t, &config.AppConfig{IconSet: "text"}, wt)

	sf := StatusFile{Filename: "renamed.png", OldPath: "old.png", Status: "R."}
	fallback := func() tea.Msg { return "fallback" }
	cmd := m.loadWorktreeImagePreview(sf, wt, fallback)
	require.NotNil(t, cmd)

	msg, ok := cmd().(imagePreviewLoadedMsg)
	require.True(t, ok)
	require.Len(t, msg.items, 2)
	assert.Equal(t, "Working Tree", msg.items[0].Label)
	assert.Equal(t, 6, msg.items[0].Image.Bounds().Dx(), "working tree image comes from the new path")
	assert.Equal(t, "HEAD", msg.items[1].Label)
	assert.Equal(t, 4, msg.items[1].Image.Bounds().Dx(), "HEAD image comes from the old path")
	assert.Equal(t, "img:"+dir+":HEAD:old.png", msg.items[1].Key)
}

func TestLoadCommitImagePreviewUsesOldPathForRenames(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) // #nosec G204 -- test helper with controlled paths
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	runGit("init")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "user.name", "Test")

	oldPath := filepath.Join(dir, "old.png")
	require.NoError(t, os.WriteFile(oldPath, encodeTestPNG(t, 4, 3), 0o600))
	runGit("add", "old.png")
	runGit("commit", "-m", "add image")

	require.NoError(t, os.Rename(oldPath, filepath.Join(dir, "renamed.png")))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "renamed.png"), encodeTestPNG(t, 6, 5), 0o600))
	runGit("add", "old.png", "renamed.png")
	runGit("commit", "-m", "rename image")

	shaCmd := exec.Command("git", "-C", dir, "rev-parse", "HEAD") // #nosec G204 -- test helper with controlled paths
	shaOut, err := shaCmd.Output()
	require.NoError(t, err)
	sha := strings.TrimSpace(string(shaOut))

	wt := &models.WorktreeInfo{Path: dir, Branch: featureBranch}
	m := newReviewerModel(t, &config.AppConfig{IconSet: "text"}, wt)

	cmd := m.loadCommitImagePreview(sha, "renamed.png", "old.png", wt, nil)
	require.NotNil(t, cmd)

	msg, ok := cmd().(imagePreviewLoadedMsg)
	require.True(t, ok)
	require.Len(t, msg.items, 2)
	assert.Equal(t, 6, msg.items[0].Image.Bounds().Dx(), "committed image comes from the new path")
	assert.Equal(t, 4, msg.items[1].Image.Bounds().Dx(), "parent image comes from the old path")
	assert.Equal(t, "img:"+dir+":"+sha+"^:old.png", msg.items[1].Key)
}

func TestCommitFileOldPath(t *testing.T) {
	t.Parallel()

	files := []models.CommitFile{
		{Filename: "renamed.png", OldPath: "old.png", ChangeType: "R"},
		{Filename: "plain.txt"},
	}
	assert.Equal(t, "old.png", commitFileOldPath(files, "renamed.png"))
	assert.Empty(t, commitFileOldPath(files, "plain.txt"))
	assert.Empty(t, commitFileOldPath(files, "missing.png"))
}

func TestUpdateImagePreviewLoadedMsgPushesScreen(t *testing.T) {
	t.Parallel()

	wt := reviewerWorktree(t, featureBranch, 1)
	m := newReviewerModel(t, &config.AppConfig{IconSet: "text"}, wt)

	_, cmd := m.Update(imagePreviewLoadedMsg{
		title: "img.png",
		items: []appscreen.ImagePreviewItem{{
			Label: "Working Tree",
			Image: image.NewRGBA(image.Rect(0, 0, 4, 3)),
			Key:   "preview",
		}},
	})
	assert.Nil(t, cmd)
	assert.Equal(t, appscreen.TypeImagePreview, m.state.ui.screenManager.Type())
}

func TestUpdateImagePreviewLoadedMsgFallsBackWhenEmpty(t *testing.T) {
	t.Parallel()

	wt := reviewerWorktree(t, featureBranch, 1)
	m := newReviewerModel(t, &config.AppConfig{IconSet: "text"}, wt)

	called := false
	fallback := func() tea.Msg {
		called = true
		return nil
	}
	_, cmd := m.Update(imagePreviewLoadedMsg{fallbackCmd: fallback})
	require.NotNil(t, cmd)
	cmd()
	assert.True(t, called)
	assert.False(t, m.state.ui.screenManager.IsActive())
}

func TestViewRendersImagePreviewImages(t *testing.T) {
	// Not parallel because View mutates the screen's resolved size.

	wt := reviewerWorktree(t, featureBranch, 1)
	m := newReviewerModel(t, &config.AppConfig{IconSet: "text"}, wt)
	m.setWindowSize(120, 40)

	items := []appscreen.ImagePreviewItem{{
		Label:  "Working Tree",
		Image:  image.NewRGBA(image.Rect(0, 0, 8, 6)),
		Key:    "preview",
		Format: "png",
		Bytes:  128,
	}}
	m.state.ui.screenManager.Push(appscreen.NewImagePreviewScreen(
		"img.png", "M. • 8×6 • PNG • 128 B", items, 120, 40, m.theme,
	))

	v := m.View()
	require.Len(t, v.Images, 1)
	img := v.Images[0]
	assert.Equal(t, "preview", img.Key)
	assert.Equal(t, tea.FitContain, img.Fit)

	ips := m.state.ui.screenManager.Current().(*appscreen.ImagePreviewScreen)
	popupX := img.X - 2
	assert.Greater(t, img.X, popupX)
	assert.Positive(t, img.Y)
	assert.LessOrEqual(t, img.X+img.Width, popupX+ips.Width-1)
}
