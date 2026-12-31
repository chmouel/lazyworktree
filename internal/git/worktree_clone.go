package git

import (
	"bytes"
	"context"
	"crypto/sha1" // #nosec G505 -- Git's blob format.
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/chmouel/lazyworktree/internal/models"
)

// SetWorktreeCopyOnWrite enables verified filesystem clones for new checkouts.
func (s *Service) SetWorktreeCopyOnWrite(enabled bool) { s.copyOnWrite = enabled }

type clonePlan struct {
	commit    string
	files     map[string]string
	remaining bytes.Buffer
}

func (s *Service) cloneGit(ctx context.Context, dir string, stdin io.Reader, args ...string) (string, error) {
	cmd, err := s.prepareAllowedCommand(ctx, append([]string{"git"}, args...), nil)
	if err != nil {
		return "", err
	}
	cmd.Dir = dir
	cmd.Stdin = stdin
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

func (s *Service) addWithClones(ctx context.Context, add models.WorktreeAdd, args []string) error {
	parent := filepath.Dir(add.Path)
	stage, err := os.MkdirTemp(parent, ".lwt-clones-")
	if err != nil {
		return s.runChecked(ctx, args, add.Dir)
	}
	defer func() {
		if err := os.RemoveAll(stage); err != nil {
			s.debugf("copy-on-write: could not clear staging directory %s: %v", stage, err)
		}
	}()
	plan, err := s.prepareClones(ctx, add, stage)
	if err != nil {
		s.debugf("copy-on-write: using Git: %v", err)
		return s.runChecked(ctx, args, add.Dir)
	}
	// Git owns branch creation, upstream settings and registration. Never
	// retry an add after this point: even a failed command may have registered it.
	noCheckout := append([]string{"git", "worktree", "add", "--no-checkout"}, args[3:]...)
	if err := s.runChecked(ctx, noCheckout, add.Dir); err != nil {
		return err
	}
	if err := s.installClones(ctx, add.Path, plan); err != nil {
		return fmt.Errorf("checkout incomplete at %q: %w. Inspect git status there before retrying. Use git checkout-index --all to restore missing indexed files", add.Path, err)
	}
	s.debugf("copy-on-write: shared %d files in %s", len(plan.files), add.Path)
	return nil
}

func (s *Service) prepareClones(ctx context.Context, add models.WorktreeAdd, stage string) (*clonePlan, error) {
	source, err := s.cloneGit(ctx, add.Dir, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	hook, err := s.cloneGit(ctx, source, nil, "rev-parse", "--path-format=absolute", "--git-path", "hooks/post-checkout")
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(hook); !os.IsNotExist(err) {
		return nil, fmt.Errorf("post-checkout hook")
	}
	keys, err := s.cloneGit(ctx, source, nil, "config", "--name-only", "--null", "--list")
	if err != nil {
		return nil, err
	}
	for key := range strings.SplitSeq(keys, "\x00") {
		if strings.HasPrefix(key, "hook.") || key == "core.sparsecheckout" || key == "core.hookspath" {
			return nil, fmt.Errorf("checkout configuration %s", key)
		}
		if key == "core.autocrlf" {
			value, err := s.cloneGit(ctx, source, nil, "config", "--get", key)
			if err != nil || (value != "false" && value != "input") {
				return nil, fmt.Errorf("line ending conversion")
			}
		}
	}
	// Probe the actual destination before trying a clone for every tracked file.
	probe, err := os.OpenFile(filepath.Join(stage, "probe"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o666) // #nosec G302 G304 -- honour the checkout umask inside private staging
	if err != nil {
		return nil, err
	}
	defer func() { _ = probe.Close() }()
	if _, err := probe.WriteString("clone"); err != nil {
		return nil, err
	}
	if err := cloneFile(probe, filepath.Join(stage, "probe-clone")); err != nil {
		return nil, err
	}
	mode, err := probe.Stat()
	if err != nil {
		return nil, err
	}
	plan := &clonePlan{files: make(map[string]string)}
	plan.commit, err = s.cloneGit(ctx, source, nil, "rev-parse", "--verify", add.Ref+"^{commit}")
	if err != nil {
		return nil, err
	}
	tree, err := s.cloneGit(ctx, source, nil, "ls-tree", "-rz", plan.commit)
	if err != nil {
		return nil, err
	}
	var paths bytes.Buffer
	blobs := make(map[string]string)
	for record := range strings.SplitSeq(tree, "\x00") {
		if record == "" {
			continue
		}
		header, name, ok := strings.Cut(record, "\t")
		if !ok || !filepath.IsLocal(name) || strings.HasPrefix(header, "160000 ") {
			return nil, fmt.Errorf("unsupported tree entry")
		}
		paths.WriteString(name)
		paths.WriteByte(0)
		if id, ok := strings.CutPrefix(header, "100644 blob "); ok {
			blobs[name] = id
		}
	}
	// Let Git materialise paths affected by attributes, including filters,
	// encodings and end-of-line conversion, using the target revision's rules.
	attributes, err := s.cloneGit(ctx, source, bytes.NewReader(paths.Bytes()), "check-attr", "--source="+plan.commit, "-z", "--all", "--stdin")
	if err != nil {
		return nil, err
	}
	fields := strings.Split(attributes, "\x00")
	for i := 0; i+2 < len(fields); i += 3 {
		delete(blobs, fields[i])
	}
	root, err := os.OpenRoot(source)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	for i, name := range strings.Split(paths.String(), "\x00") {
		if name == "" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		tmp := filepath.Join(stage, strconv.Itoa(i))
		if id, ok := blobs[name]; ok && verifiedClone(root, name, tmp, id, mode.Mode().Perm()) {
			plan.files[name] = tmp
		} else {
			plan.remaining.WriteString(name)
			plan.remaining.WriteByte(0)
		}
	}
	if len(plan.files) == 0 {
		return nil, fmt.Errorf("no matching files or filesystem cloning unavailable")
	}
	return plan, nil
}

// Verify the private clone, not the live source, which can change during creation.
func verifiedClone(root *os.Root, name, tmp, id string, perm os.FileMode) bool {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	source, err := root.Open(name)
	if err != nil {
		return false
	}
	defer func() { _ = source.Close() }()
	if cloneFile(source, tmp) != nil {
		return false
	}
	f, err := os.Open(tmp) // #nosec G304 -- private numbered staging file
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Mode()&(os.ModeSetuid|os.ModeSetgid|0o111) != 0 || st.Mode().Perm()&0o600 != 0o600 {
		return false
	}
	if st.Mode().Perm() != perm && f.Chmod(perm) != nil {
		return false
	}
	h := sha1.New() // #nosec G401 -- Git SHA-1 object identifiers.
	if len(id) == sha256.Size*2 {
		h = sha256.New()
	}
	fmt.Fprintf(h, "blob %d%c", st.Size(), 0)
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return fmt.Sprintf("%x", h.Sum(nil)) == id
}

func (s *Service) installClones(ctx context.Context, path string, plan *clonePlan) error {
	head, err := s.cloneGit(ctx, path, nil, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if head != plan.commit {
		return fmt.Errorf("branch changed whilst preparing checkout")
	}
	if err := s.runChecked(ctx, []string{"git", "read-tree", head}, path); err != nil {
		return err
	}
	parent, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	for name, tmp := range plan.files {
		if err := ctx.Err(); err != nil {
			return err
		}
		dest := filepath.Join(filepath.Base(path), name)
		if err := parent.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
			return err
		}
		// Publish the private clone without overwriting a concurrent edit.
		// Its temporary name is removed with staging. The source inode is never linked.
		staged := filepath.Join(filepath.Base(filepath.Dir(tmp)), filepath.Base(tmp))
		if err := parent.Link(staged, dest); err != nil {
			return err
		}
	}
	if plan.remaining.Len() > 0 {
		if _, err := s.cloneGit(ctx, path, &plan.remaining, "checkout-index", "-z", "--stdin"); err != nil {
			return err
		}
	}
	return s.runChecked(ctx, []string{"git", "update-index", "--refresh"}, path)
}
