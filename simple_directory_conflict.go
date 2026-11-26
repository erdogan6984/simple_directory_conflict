package simple_directory_conflict

import (
	"os"
	"path/filepath"
	"sort"
)

// Entry describes a single file or directory found during a scan.
type Entry struct {
	Path  string // path relative to the scanned root, using forward slashes
	IsDir bool
}

// ConflictKind classifies how a path differs between two directory trees.
type ConflictKind string

const (
	// KindOnlyInA means the path exists only in the first tree.
	KindOnlyInA ConflictKind = "only_in_a"
	// KindOnlyInB means the path exists only in the second tree.
	KindOnlyInB ConflictKind = "only_in_b"
	// KindTypeMismatch means the path exists in both trees but one side is a
	// directory and the other is a regular file (or another non-directory).
	KindTypeMismatch ConflictKind = "type_mismatch"
)

// Conflict reports a single path that cannot be synchronised without a
// decision from the caller.
type Conflict struct {
	Path string
	Kind ConflictKind
	// InA and InB record whether the path was present in each tree. They are
	// both true only for KindTypeMismatch.
	InA bool
	InB bool
}

// Report is the complete result of comparing two directory trees.
type Report struct {
	// Conflicts lists every path that exists in only one tree or that is a
	// different type in the two trees, sorted by path.
	Conflicts []Conflict
}

// Scan walks root and returns every entry beneath it, keyed by its relative
// path. Directories are included so that type mismatches can be detected.
// The root itself is not included.
func Scan(root string) (map[string]Entry, error) {
	entries := make(map[string]Entry)
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		// Normalise to forward slashes so that the same tree compares equal
		// regardless of the host separator.
		rel = filepath.ToSlash(rel)
		entries[rel] = Entry{Path: rel, IsDir: d.IsDir()}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

// Compare scans both roots and returns a Report describing the differences.
// It does not read file contents; only paths and directory-ness are used.
func Compare(rootA, rootB string) (Report, error) {
	a, err := Scan(rootA)
	if err != nil {
		return Report{}, err
	}
	b, err := Scan(rootB)
	if err != nil {
		return Report{}, err
	}

	var conflicts []Conflict

	for path, ea := range a {
		eb, ok := b[path]
		if !ok {
			conflicts = append(conflicts, Conflict{
				Path: path,
				Kind: KindOnlyInA,
				InA:  true,
				InB:  false,
			})
			continue
		}
		if ea.IsDir != eb.IsDir {
			conflicts = append(conflicts, Conflict{
				Path: path,
				Kind: KindTypeMismatch,
				InA:  true,
				InB:  true,
			})
		}
	}

	for path := range b {
		if _, ok := a[path]; !ok {
			conflicts = append(conflicts, Conflict{
				Path: path,
				Kind: KindOnlyInB,
				InA:  false,
				InB:  true,
			})
		}
	}

	sort.Slice(conflicts, func(i, j int) bool {
		return conflicts[i].Path < conflicts[j].Path
	})

	return Report{Conflicts: conflicts}, nil
}
