//go:build !windows && !darwin

package uiserve

import "io/fs"

// hiddenEntry — hidden by something other than a leading dot.
func hiddenEntry(fs.DirEntry) bool { return false }

// roots — the tops of the file tree, where there is more than one.
func roots() []string { return nil }
