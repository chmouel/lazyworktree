package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/chmouel/lazyworktree/internal/app/screen"
	"github.com/chmouel/lazyworktree/internal/models"
)

const maxPreviewImageBytes = 16 * 1024 * 1024

var errPreviewImageTooLarge = errors.New("image exceeds preview size limit")

type imagePreviewLoadedMsg struct {
	title       string
	subtitle    string
	items       []screen.ImagePreviewItem
	fallbackCmd tea.Cmd
}

func isPreviewableImagePath(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	default:
		return false
	}
}

func decodePreviewImage(data []byte) (image.Image, string, error) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	return img, format, nil
}

func loadPreviewImageFromDisk(path string) (image.Image, string, int, error) {
	f, err := os.Open(path) // #nosec G304 -- path is built from the worktree root and a status filename
	if err != nil {
		return nil, "", 0, err
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, maxPreviewImageBytes+1))
	if err != nil {
		return nil, "", 0, err
	}
	if len(data) > maxPreviewImageBytes {
		return nil, "", 0, errPreviewImageTooLarge
	}
	img, format, err := decodePreviewImage(data)
	if err != nil {
		return nil, "", 0, err
	}
	return img, format, len(data), nil
}

func loadPreviewImageFromGit(parentCtx context.Context, wtPath, spec string) (image.Image, string, int, error) {
	// Git blocks on a full pipe, so an abandoned read has to kill it before
	// waiting
	ctx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "-C", wtPath, "show", spec) // #nosec G204 -- arguments are worktree path and a git revision spec
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, "", 0, err
	}
	if err := cmd.Start(); err != nil {
		return nil, "", 0, err
	}

	stop := func() {
		cancel()
		_ = stdout.Close()
		_ = cmd.Wait()
	}

	data, readErr := io.ReadAll(io.LimitReader(stdout, maxPreviewImageBytes+1))
	if readErr != nil {
		stop()
		return nil, "", 0, readErr
	}
	if len(data) > maxPreviewImageBytes {
		stop()
		return nil, "", 0, errPreviewImageTooLarge
	}
	if waitErr := cmd.Wait(); waitErr != nil {
		return nil, "", 0, waitErr
	}
	img, format, err := decodePreviewImage(data)
	if err != nil {
		return nil, "", 0, err
	}
	return img, format, len(data), nil
}

func (m *Model) worktreeForPath(path string) *models.WorktreeInfo {
	for _, wt := range m.state.data.filteredWts {
		if wt.Path == path {
			return wt
		}
	}
	if path == "" {
		return nil
	}
	return &models.WorktreeInfo{Path: path}
}

func (m *Model) loadWorktreeImagePreview(sf StatusFile, wt *models.WorktreeInfo, fallback tea.Cmd) tea.Cmd {
	ctx := m.ctx
	return func() tea.Msg {
		items := make([]screen.ImagePreviewItem, 0, 2)

		diskPath := filepath.Join(wt.Path, sf.Filename)
		if img, format, size, err := loadPreviewImageFromDisk(diskPath); err == nil {
			items = append(items, screen.ImagePreviewItem{
				Label:  "Working Tree",
				Image:  img,
				Key:    "img:" + diskPath,
				Format: format,
				Bytes:  size,
			})
		}

		if !sf.IsUntracked && !strings.HasPrefix(sf.Status, "??") {
			headPath := sf.Filename
			if sf.OldPath != "" {
				headPath = sf.OldPath
			}
			if img, format, size, err := loadPreviewImageFromGit(ctx, wt.Path, "HEAD:"+headPath); err == nil {
				items = append(items, screen.ImagePreviewItem{
					Label:  "HEAD",
					Image:  img,
					Key:    "img:" + wt.Path + ":HEAD:" + headPath,
					Format: format,
					Bytes:  size,
				})
			}
		}

		return imagePreviewLoadedMsg{
			title:       sf.Filename,
			subtitle:    imagePreviewSubtitle(sf.Status, items),
			items:       items,
			fallbackCmd: fallback,
		}
	}
}

func (m *Model) loadCommitImagePreview(sha, filename, oldPath string, wt *models.WorktreeInfo, fallback tea.Cmd) tea.Cmd {
	ctx := m.ctx
	short := sha
	if len(short) > 7 {
		short = short[:7]
	}
	beforePath := filename
	if oldPath != "" {
		beforePath = oldPath
	}
	return func() tea.Msg {
		items := make([]screen.ImagePreviewItem, 0, 2)

		if img, format, size, err := loadPreviewImageFromGit(ctx, wt.Path, sha+":"+filename); err == nil {
			items = append(items, screen.ImagePreviewItem{
				Label:  fmt.Sprintf("Commit %s", short),
				Image:  img,
				Key:    "img:" + wt.Path + ":" + sha + ":" + filename,
				Format: format,
				Bytes:  size,
			})
		}
		if img, format, size, err := loadPreviewImageFromGit(ctx, wt.Path, sha+"^:"+beforePath); err == nil {
			items = append(items, screen.ImagePreviewItem{
				Label:  fmt.Sprintf("Parent %s^", short),
				Image:  img,
				Key:    "img:" + wt.Path + ":" + sha + "^:" + beforePath,
				Format: format,
				Bytes:  size,
			})
		}

		return imagePreviewLoadedMsg{
			title:       filename,
			subtitle:    imagePreviewSubtitle("Commit "+short, items),
			items:       items,
			fallbackCmd: fallback,
		}
	}
}

func imagePreviewSubtitle(prefix string, items []screen.ImagePreviewItem) string {
	parts := make([]string, 0, 3)
	if prefix != "" {
		parts = append(parts, prefix)
	}
	if len(items) > 0 {
		item := items[0]
		if item.Image != nil {
			bounds := item.Image.Bounds()
			parts = append(parts, fmt.Sprintf("%d×%d", bounds.Dx(), bounds.Dy()))
		}
		if item.Format != "" {
			parts = append(parts, strings.ToUpper(item.Format))
		}
		parts = append(parts, humanBytes(item.Bytes))
	}
	return strings.Join(parts, " • ")
}

func humanBytes(n int) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for value := int64(n) / unit; value >= unit; value /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
