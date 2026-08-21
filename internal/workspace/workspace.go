package workspace

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	defaultDataDir   = ".goprep-data"
	defaultWorkspace = "default"
	exercisesDir     = "exercises"
	solutionsDir     = "solutions"
	internalDir      = "internal"
	goModFile        = "go.mod"
	docsTheoryDir    = "docs/theory"
)

// Workspace is an isolated copy of exercises used for editing and testing.
type Workspace struct {
	ID       string
	Root     string
	RepoRoot string
}

// Config holds workspace bootstrap settings.
type Config struct {
	RepoRoot    string
	DataDir     string
	WorkspaceID string
}

// Open creates or loads a workspace under DataDir.
func Open(cfg Config) (*Workspace, error) {
	if cfg.RepoRoot == "" {
		root, err := RepoRoot()
		if err != nil {
			return nil, err
		}
		cfg.RepoRoot = root
	}
	if cfg.DataDir == "" {
		cfg.DataDir = os.Getenv("GOPREP_DATA")
		if cfg.DataDir == "" {
			cfg.DataDir = filepath.Join(cfg.RepoRoot, defaultDataDir)
		}
	}
	if cfg.WorkspaceID == "" {
		cfg.WorkspaceID = os.Getenv("GOPREP_WORKSPACE")
		if cfg.WorkspaceID == "" {
			cfg.WorkspaceID = defaultWorkspace
		}
	}

	wsRoot := filepath.Join(cfg.DataDir, "workspaces", cfg.WorkspaceID)
	if err := os.MkdirAll(wsRoot, 0o755); err != nil {
		return nil, err
	}

	w := &Workspace{
		ID:       cfg.WorkspaceID,
		Root:     wsRoot,
		RepoRoot: cfg.RepoRoot,
	}

	if err := w.ensureBootstrap(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Workspace) ensureBootstrap() error {
	for _, rel := range []string{goModFile, internalDir} {
		if err := syncTree(
			filepath.Join(w.RepoRoot, rel),
			filepath.Join(w.Root, rel),
			func(string) syncPolicy { return alwaysOverwrite },
		); err != nil {
			return fmt.Errorf("sync %s: %w", rel, err)
		}
	}

	if err := syncExercises(
		filepath.Join(w.RepoRoot, exercisesDir),
		filepath.Join(w.Root, exercisesDir),
	); err != nil {
		return fmt.Errorf("sync %s: %w", exercisesDir, err)
	}

	marker := filepath.Join(w.Root, ".bootstrapped")
	return os.WriteFile(marker, []byte("ok\n"), 0o644)
}

// ExercisesPath returns exercises/<topic>.
func (w *Workspace) ExercisesPath(topic string) string {
	return filepath.Join(w.Root, exercisesDir, topic)
}

// ReadFile reads exercises/<topic>/<filename>.
func (w *Workspace) ReadFile(topic, filename string) ([]byte, error) {
	path, err := w.taskFilePath(topic, filename)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// WriteFile writes exercises/<topic>/<filename>. Valid Go is gofmt'd first;
// invalid syntax is still saved so incomplete edits are not lost. A *GofmtError
// is returned after a successful write when formatting failed.
func (w *Workspace) WriteFile(topic, filename string, content []byte) error {
	return w.writeFile(topic, filename, content, true)
}

// WriteFileRaw writes exercises/<topic>/<filename> without running gofmt.
func (w *Workspace) WriteFileRaw(topic, filename string, content []byte) error {
	return w.writeFile(topic, filename, content, false)
}

func (w *Workspace) writeFile(topic, filename string, content []byte, format bool) error {
	path, err := w.taskFilePath(topic, filename)
	if err != nil {
		return err
	}
	toWrite := content
	var fmtErr error
	if format {
		toWrite, fmtErr = gofmt(content, filepath.Join(exercisesDir, topic, filename))
		if fmtErr != nil {
			toWrite = content
		}
	}
	if err := os.WriteFile(path, toWrite, 0o644); err != nil {
		return err
	}
	return fmtErr
}

// ResetFile restores exercises/<topic>/<filename> from the repository stub.
func (w *Workspace) ResetFile(topic, filename string) error {
	dest, err := w.taskFilePath(topic, filename)
	if err != nil {
		return err
	}
	src := filepath.Join(w.RepoRoot, exercisesDir, topic, filename)
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read original: %w", err)
	}
	return os.WriteFile(dest, data, 0o644)
}

func (w *Workspace) taskFilePath(topic, filename string) (string, error) {
	if topic == "" || filename == "" {
		return "", fmt.Errorf("topic and filename are required")
	}
	if strings.Contains(topic, "/") || strings.Contains(filename, "/") {
		return "", fmt.Errorf("path traversal is not allowed")
	}
	if strings.HasSuffix(filename, "_test.go") {
		return "", fmt.Errorf("test files cannot be edited")
	}
	if !strings.HasSuffix(filename, ".go") {
		return "", fmt.Errorf("only .go files can be edited")
	}
	path := filepath.Join(w.ExercisesPath(topic), filename)
	if _, err := os.Stat(path); err != nil {
		return "", err
	}
	return path, nil
}

// ReadSolution returns solutions/<topic>/<filename> from the repository.
// It does not write to the workspace.
func (w *Workspace) ReadSolution(topic, filename string) ([]byte, error) {
	if topic == "" || filename == "" {
		return nil, fmt.Errorf("topic and filename are required")
	}
	if strings.Contains(topic, "/") || strings.Contains(filename, "/") {
		return nil, fmt.Errorf("path traversal is not allowed")
	}
	if !strings.HasSuffix(filename, ".go") || strings.HasSuffix(filename, "_test.go") {
		return nil, fmt.Errorf("only exercise .go files have solutions")
	}
	path := filepath.Join(w.RepoRoot, solutionsDir, topic, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read solution: %w", err)
	}
	return data, nil
}

// ReadTheory returns docs/theory/<topic>.md from the repository.
func (w *Workspace) ReadTheory(topic string) ([]byte, error) {
	if strings.Contains(topic, "/") {
		return nil, fmt.Errorf("invalid topic")
	}
	path := filepath.Join(w.RepoRoot, docsTheoryDir, topic+".md")
	return os.ReadFile(path)
}

// ReadTopicREADME returns exercises/<topic>/README.md from the workspace.
func (w *Workspace) ReadTopicREADME(topic string) ([]byte, error) {
	if strings.Contains(topic, "/") {
		return nil, fmt.Errorf("invalid topic")
	}
	path := filepath.Join(w.ExercisesPath(topic), "README.md")
	return os.ReadFile(path)
}

// HintForTask extracts a <details> block from README by task number prefix.
func HintForTask(readme []byte, number int, name string) string {
	content := string(readme)
	prefix := fmt.Sprintf("%02d", number)
	markers := []string{
		fmt.Sprintf("<summary>%s %s</summary>", prefix, name),
		fmt.Sprintf("<summary>%s</summary>", prefix),
		fmt.Sprintf("<summary>%s %s</summary>", prefix, strings.ToLower(name)),
	}
	for _, marker := range markers {
		idx := strings.Index(content, marker)
		if idx == -1 {
			continue
		}
		rest := content[idx+len(marker):]
		end := strings.Index(rest, "</details>")
		if end == -1 {
			continue
		}
		return strings.TrimSpace(rest[:end])
	}
	return ""
}

// RepoRoot walks up from the working directory looking for go.mod.
func RepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, goModFile)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above the working directory")
		}
		dir = parent
	}
}

var taskFileRe = regexp.MustCompile(`^\d{2}_[^/]+\.go$`)

type syncPolicy int

const (
	alwaysOverwrite syncPolicy = iota
	copyIfMissing
)

func syncExercises(src, dst string) error {
	return syncTree(src, dst, func(rel string) syncPolicy {
		if isUserSolution(rel) {
			return copyIfMissing
		}
		return alwaysOverwrite
	})
}

func isUserSolution(rel string) bool {
	base := filepath.Base(rel)
	if base == "doc.go" || strings.HasSuffix(base, "_test.go") {
		return false
	}
	return taskFileRe.MatchString(base)
}

func syncTree(src, dst string, policy func(rel string) syncPolicy) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return copyFile(src, dst)
	}

	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		switch policy(rel) {
		case alwaysOverwrite:
			return copyFile(path, target)
		case copyIfMissing:
			if _, err := os.Stat(target); err == nil {
				return nil
			}
			return copyFile(path, target)
		default:
			return fmt.Errorf("unknown sync policy for %s", rel)
		}
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func gofmt(content []byte, filename string) ([]byte, error) {
	cmd := exec.Command("gofmt", "-s")
	cmd.Stdin = bytes.NewReader(content)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return nil, fmt.Errorf("gofmt failed: %w", err)
		}
		return nil, newGofmtError(msg, filename)
	}
	return bytes.TrimSpace(out), nil
}
