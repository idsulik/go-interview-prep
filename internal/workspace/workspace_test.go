package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHintForTask(t *testing.T) {
	readme := []byte(`
## Hints

<details>
<summary>03 DedupInPlace</summary>

Use two indices and write in place.
</details>
`)

	hint := HintForTask(readme, 3, "DedupInPlace")
	if !strings.Contains(hint, "two indices") {
		t.Fatalf("unexpected hint: %q", hint)
	}
}

func TestOpenSyncsNewTopic(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}

	data := t.TempDir()
	cfg := Config{RepoRoot: repo, DataDir: data, WorkspaceID: "test"}

	ws, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteFile("slices", "01_sample.go", []byte("package slices\n\nfunc RemoveAt(s []int, i int) []int { return s }\n")); err != nil {
		t.Fatal(err)
	}

	mapsExercise := `package maps

// --- Task 01: WordCount ------------------------------------------------------
// Level: easy | Type: implement
func WordCount(words []string) map[string]int { return nil }
`
	if err := writeFile(repo, "exercises/maps/01_word_count.go", mapsExercise); err != nil {
		t.Fatal(err)
	}

	if _, err := Open(cfg); err != nil {
		t.Fatal(err)
	}

	slices, err := ws.ReadFile("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(slices), "return s") {
		t.Fatal("edited solution was overwritten during sync")
	}

	mapsPath := joinPath(data, "workspaces/test/exercises/maps/01_word_count.go")
	if _, err := os.Stat(mapsPath); err != nil {
		t.Fatalf("new topic was not synced: %v", err)
	}
}

func TestOpenPreservesEditedSolutions(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}

	data := t.TempDir()
	cfg := Config{RepoRoot: repo, DataDir: data, WorkspaceID: "test"}

	if _, err := Open(cfg); err != nil {
		t.Fatal(err)
	}

	ws, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := ws.WriteFile("slices", "01_sample.go", []byte("package slices\n\nfunc RemoveAt(s []int, i int) []int { return s }\n")); err != nil {
		t.Fatal(err)
	}

	updatedStub := `package slices

// --- Task 01: RemoveAt -------------------------------------------------------
// Level: easy | Type: implement
func RemoveAt(s []int, i int) []int { return []int{} }
`
	if err := writeFile(repo, "exercises/slices/01_sample.go", updatedStub); err != nil {
		t.Fatal(err)
	}

	if _, err := Open(cfg); err != nil {
		t.Fatal(err)
	}

	content, err := ws.ReadFile("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "return s") {
		t.Fatal("edited solution was overwritten when repo stub changed")
	}
	if strings.Contains(string(content), "return []int{}") {
		t.Fatal("sync replaced user solution with newer repo stub")
	}
}

func TestOpenUpdatesTests(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(repo, "exercises/slices/01_sample_test.go", "package slices\n\nfunc Test01_RemoveAt(t *testing.T) {}\n"); err != nil {
		t.Fatal(err)
	}

	data := t.TempDir()
	cfg := Config{RepoRoot: repo, DataDir: data, WorkspaceID: "test"}
	if _, err := Open(cfg); err != nil {
		t.Fatal(err)
	}

	if err := writeFile(repo, "exercises/slices/01_sample_test.go", "package slices\n\nfunc Test01_RemoveAt(t *testing.T) { t.Fatal(\"updated\") }\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(cfg); err != nil {
		t.Fatal(err)
	}

	testPath := joinPath(data, "workspaces/test/exercises/slices/01_sample_test.go")
	content, err := os.ReadFile(testPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "updated") {
		t.Fatal("test file was not updated from repo during sync")
	}
}

func TestOpenPreservesProgressCache(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}

	data := t.TempDir()
	cfg := Config{RepoRoot: repo, DataDir: data, WorkspaceID: "test"}
	if _, err := Open(cfg); err != nil {
		t.Fatal(err)
	}

	progress := `{"updated_at":"2026-08-19T20:09:46Z","results":{"concurrency":{"Test01_Generator":true}}}`
	progressPath := joinPath(data, "workspaces/test/.progress.json")
	if err := os.WriteFile(progressPath, []byte(progress), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Open(cfg); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(progressPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != progress {
		t.Fatalf("progress cache changed during sync:\ngot  %q\nwant %q", got, progress)
	}
}

func TestWriteFileReportsGofmtSyntaxError(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}

	ws, err := Open(Config{RepoRoot: repo, DataDir: t.TempDir(), WorkspaceID: "test"})
	if err != nil {
		t.Fatal(err)
	}

	invalid := []byte("package slices\n\nfunc RemoveAt(s []int, i int) []int {\n\treturn\n")
	err = ws.WriteFile("slices", "01_sample.go", invalid)
	if err == nil {
		t.Fatal("expected gofmt error for invalid syntax")
	}
	if !strings.Contains(err.Error(), "exercises/slices/01_sample.go") {
		t.Fatalf("unexpected error: %v", err)
	}
	var ge *GofmtError
	if !errors.As(err, &ge) {
		t.Fatalf("expected *GofmtError, got %T", err)
	}
	if ge.Line != 4 || ge.Column != 9 {
		t.Fatalf("location = %d:%d, want 4:9", ge.Line, ge.Column)
	}
	if ge.Detail == "" {
		t.Fatal("expected non-empty detail")
	}
	got, err := ws.ReadFile("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(invalid) {
		t.Fatalf("invalid syntax was not saved:\ngot  %q\nwant %q", got, invalid)
	}
}

func TestWriteFileRawSkipsGofmt(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}

	ws, err := Open(Config{RepoRoot: repo, DataDir: t.TempDir(), WorkspaceID: "test"})
	if err != nil {
		t.Fatal(err)
	}

	invalid := []byte("package slices\n\nfunc RemoveAt(s []int, i int) []int {\n\treturn\n")
	if err := ws.WriteFileRaw("slices", "01_sample.go", invalid); err != nil {
		t.Fatalf("raw write should not run gofmt: %v", err)
	}
	got, err := ws.ReadFile("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(invalid) {
		t.Fatalf("raw write changed content:\ngot  %q\nwant %q", got, invalid)
	}
}

func TestOpenBootstrap(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}

	data := t.TempDir()
	ws, err := Open(Config{RepoRoot: repo, DataDir: data, WorkspaceID: "test"})
	if err != nil {
		t.Fatal(err)
	}

	content, err := ws.ReadFile("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "RemoveAt") {
		t.Fatal("expected bootstrap file content")
	}

	if err := ws.WriteFile("slices", "01_sample.go", []byte("package slices\n\nfunc RemoveAt(s []int, i int) []int { return s }\n")); err != nil {
		t.Fatal(err)
	}

	updated, err := ws.ReadFile("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), "return s") {
		t.Fatal("write did not persist")
	}

	if err := ws.ResetFile("slices", "01_sample.go"); err != nil {
		t.Fatal(err)
	}
	reset, err := ws.ReadFile("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(reset), "return nil") {
		t.Fatal("reset did not restore original stub")
	}
	if strings.Contains(string(reset), "return s") {
		t.Fatal("reset left edited content in place")
	}
}

func TestReadSolution(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}
	solution := `package slices

func RemoveAt(s []int, i int) []int { return append(s[:i], s[i+1:]...) }
`
	if err := writeFile(repo, "solutions/slices/01_sample.go", solution); err != nil {
		t.Fatal(err)
	}

	ws, err := Open(Config{RepoRoot: repo, DataDir: t.TempDir(), WorkspaceID: "test"})
	if err != nil {
		t.Fatal(err)
	}

	got, err := ws.ReadSolution("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != solution {
		t.Fatalf("got %q\nwant %q", got, solution)
	}

	workspaceFile, err := ws.ReadFile("slices", "01_sample.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(workspaceFile), "append") {
		t.Fatal("ReadSolution wrote into the workspace")
	}
}

func TestReadSolutionRejectsTraversal(t *testing.T) {
	repo := t.TempDir()
	if err := writeMinimalRepo(repo); err != nil {
		t.Fatal(err)
	}
	ws, err := Open(Config{RepoRoot: repo, DataDir: t.TempDir(), WorkspaceID: "test"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ws.ReadSolution("../secret", "01_sample.go"); err == nil {
		t.Fatal("expected error for topic traversal")
	}
	if _, err := ws.ReadSolution("slices", "../go.mod"); err == nil {
		t.Fatal("expected error for filename traversal")
	}
	if _, err := ws.ReadSolution("slices", "99_missing.go"); err == nil {
		t.Fatal("expected error for missing solution")
	}
}

func writeMinimalRepo(root string) error {
	exercises := `package slices

// --- Task 01: RemoveAt -------------------------------------------------------
// Level: easy | Type: implement
func RemoveAt(s []int, i int) []int { return nil }
`
	if err := writeFile(root, "go.mod", "module goprep\n\ngo 1.23\n"); err != nil {
		return err
	}
	if err := writeFile(root, "exercises/slices/01_sample.go", exercises); err != nil {
		return err
	}
	if err := writeFile(root, "internal/predicttest/predicttest.go", "package predicttest\n"); err != nil {
		return err
	}
	return nil
}

func writeFile(root, rel, content string) error {
	path := joinPath(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func joinPath(root, rel string) string {
	return filepath.Join(root, filepath.FromSlash(rel))
}
