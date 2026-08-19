package workspace

import (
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
