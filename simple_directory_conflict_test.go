package simple_directory_conflict

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile creates parent directories as needed and writes content to path.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdirall %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// mkdir creates a directory and any parents.
func mkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

func TestCompareIdenticalTrees(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	writeFile(t, filepath.Join(a, "dir", "file.txt"), "hello")
	writeFile(t, filepath.Join(b, "dir", "file.txt"), "hello")

	report, err := Compare(a, b)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if len(report.Conflicts) != 0 {
		t.Fatalf("expected no conflicts, got %+v", report.Conflicts)
	}
}

func TestCompareOnlyInA(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	writeFile(t, filepath.Join(a, "only-a.txt"), "x")
	writeFile(t, filepath.Join(a, "shared.txt"), "x")
	writeFile(t, filepath.Join(b, "shared.txt"), "x")

	report, err := Compare(a, b)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	want := []Conflict{
		{Path: "only-a.txt", Kind: KindOnlyInA, InA: true, InB: false},
	}
	if len(report.Conflicts) != len(want) {
		t.Fatalf("got %d conflicts, want %d: %+v", len(report.Conflicts), len(want), report.Conflicts)
	}
	for i := range want {
		if report.Conflicts[i] != want[i] {
			t.Errorf("conflict %d = %+v, want %+v", i, report.Conflicts[i], want[i])
		}
	}
}

func TestCompareOnlyInB(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	writeFile(t, filepath.Join(b, "only-b.txt"), "x")

	report, err := Compare(a, b)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	want := []Conflict{
		{Path: "only-b.txt", Kind: KindOnlyInB, InA: false, InB: true},
	}
	if len(report.Conflicts) != len(want) {
		t.Fatalf("got %d conflicts, want %d: %+v", len(report.Conflicts), len(want), report.Conflicts)
	}
	if report.Conflicts[0] != want[0] {
		t.Errorf("conflict = %+v, want %+v", report.Conflicts[0], want[0])
	}
}

func TestCompareTypeMismatch(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	// In A, "thing" is a directory; in B it is a regular file.
	mkdir(t, filepath.Join(a, "thing"))
	writeFile(t, filepath.Join(b, "thing"), "file")

	report, err := Compare(a, b)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	want := []Conflict{
		{Path: "thing", Kind: KindTypeMismatch, InA: true, InB: true},
	}
	if len(report.Conflicts) != len(want) {
		t.Fatalf("got %d conflicts, want %d: %+v", len(report.Conflicts), len(want), report.Conflicts)
	}
	if report.Conflicts[0] != want[0] {
		t.Errorf("conflict = %+v, want %+v", report.Conflicts[0], want[0])
	}
}

func TestCompareSortedOutput(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	// Create paths in an order that would not be sorted if we relied on map
	// iteration order.
	writeFile(t, filepath.Join(a, "zeta.txt"), "x")
	writeFile(t, filepath.Join(a, "alpha.txt"), "x")
	writeFile(t, filepath.Join(a, "mid.txt"), "x")

	report, err := Compare(a, b)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if len(report.Conflicts) != 3 {
		t.Fatalf("got %d conflicts, want 3", len(report.Conflicts))
	}
	wantOrder := []string{"alpha.txt", "mid.txt", "zeta.txt"}
	for i, want := range wantOrder {
		if report.Conflicts[i].Path != want {
			t.Errorf("position %d = %q, want %q", i, report.Conflicts[i].Path, want)
		}
	}
}

func TestCompareEmptyTrees(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	report, err := Compare(a, b)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if len(report.Conflicts) != 0 {
		t.Fatalf("expected no conflicts, got %+v", report.Conflicts)
	}
}

func TestCompareMissingRoot(t *testing.T) {
	a := t.TempDir()
	_, err := Compare(a, filepath.Join(a, "does-not-exist"))
	if err == nil {
		t.Fatal("expected an error for a missing root, got nil")
	}
}

func TestScanReturnsRelativeSlashPaths(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sub", "file.txt"), "x")

	entries, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if _, ok := entries["sub"]; !ok {
		t.Errorf("expected directory entry %q, got keys %v", "sub", keys(entries))
	}
	e, ok := entries["sub/file.txt"]
	if !ok {
		t.Fatalf("expected entry %q, got keys %v", "sub/file.txt", keys(entries))
	}
	if e.IsDir {
		t.Errorf("sub/file.txt reported as directory")
	}
	if e.Path != "sub/file.txt" {
		t.Errorf("Path = %q, want %q", e.Path, "sub/file.txt")
	}
}

// keys is a small helper used only in test failure messages.
func keys(m map[string]Entry) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
