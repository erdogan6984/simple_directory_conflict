# simple_directory_conflict

Compares two directory trees and reports every path that cannot be synced without a decision: paths present in only one tree, and paths that are a directory on one side and a file on the other.

## Usage

```go
package main

import (
	"fmt"

	sdc "simple_directory_conflict"
)

func main() {
	report, err := sdc.Compare("left", "right")
	if err != nil {
		panic(err)
	}
	for _, c := range report.Conflicts {
		fmt.Printf("%s: %s (inA=%v inB=%v)\n", c.Path, c.Kind, c.InA, c.InB)
	}
}
```

The exported API is small:

- `Scan(root string) (map[string]Entry, error)` walks a tree and returns every entry below `root`, keyed by its forward-slash relative path.
- `Compare(rootA, rootB string) (Report, error)` scans both trees and returns the differences.
- `Entry{Path string, IsDir bool}` is one scanned path.
- `Conflict{Path string, Kind ConflictKind, InA, InB bool}` is one difference.
- `Report{Conflicts []Conflict}` is the sorted result.
- `ConflictKind` is one of `KindOnlyInA`, `KindOnlyInB`, `KindTypeMismatch`.

## Why this exists

A directory sync tool has to decide, for every path, whether to copy, delete, or stop and ask. The expensive part of that decision is not reading bytes; it is knowing which paths exist on both sides and whether their types agree. This library does only that pass. It deliberately does not read file contents, so it cannot tell you that two files with the same name have different bytes. That trade-off keeps `Compare` cheap enough to run before any transfer and keeps the result deterministic: the output depends only on the tree shapes, not on file sizes or timestamps.

## The awkward edge

`Compare` includes directories in its scan. That means an empty directory that exists on only one side is reported as `KindOnlyInA` or `KindOnlyInB`, even though no file would be copied. If you only care about files, filter out entries whose `IsDir` is true on the side that has them. The alternative — skipping directories — would make `KindTypeMismatch` impossible to detect, because a path that is a directory on one side and a file on the other would look like a single file present on both sides.
