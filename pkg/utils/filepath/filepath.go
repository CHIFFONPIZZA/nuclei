package filepathutil

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrPathEscape is returned by SafeJoin when the joined path would resolve
// outside of the supplied base directory.
var ErrPathEscape = errors.New("filepathutil: resolved path escapes base directory")

// IsPathWithinDirectory returns true when path resolves inside directory.
// Both values are canonicalized to handle symlinks and platform-specific case rules.
func IsPathWithinDirectory(path string, directory string) bool {
	canonicalPath := canonicalizePath(path)
	canonicalDirectory := canonicalizePath(directory)

	relativePath, err := filepath.Rel(canonicalDirectory, canonicalPath)
	if err != nil {
		return false
	}
	return relativePath == "." || (relativePath != ".." && !strings.HasPrefix(relativePath, ".."+string(filepath.Separator)))
}

// SafeJoin returns filepath.Join(base, sub) only when sub resolves to a path
// strictly under base. It rejects absolute sub-paths and any sub that uses
// parent-directory traversal to escape base. Use this anywhere a path
// component originates from an untrusted source (API response, remote bucket
// listing, decoded archive entry, etc.) before passing the result to
// os.WriteFile, os.Create, or any filesystem mutation.
//
// Returns ErrPathEscape when sub is empty, absolute, or would escape base.
//
// SafeJoin operates on the textual path: it does not follow symlinks (the
// joined file typically does not exist yet, so symlink resolution would be
// asymmetric anyway). Callers that need symlink-aware containment for an
// existing path should use [IsPathWithinDirectory] on the resolved result.
func SafeJoin(base, sub string) (string, error) {
	if sub == "" {
		return "", ErrPathEscape
	}
	if filepath.IsAbs(sub) {
		return "", ErrPathEscape
	}
	joined := filepath.Join(base, sub)
	absBase, err := filepath.Abs(filepath.Clean(base))
	if err != nil {
		return "", err
	}
	absJoined, err := filepath.Abs(joined)
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		absBase = strings.ToLower(absBase)
		absJoined = strings.ToLower(absJoined)
	}
	rel, err := filepath.Rel(absBase, absJoined)
	if err != nil {
		return "", ErrPathEscape
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", ErrPathEscape
	}
	return joined, nil
}

func canonicalizePath(path string) string {
	canonicalPath, err := filepath.Abs(path)
	if err != nil {
		canonicalPath = filepath.Clean(path)
	}
	if resolvedPath, err := filepath.EvalSymlinks(canonicalPath); err == nil {
		canonicalPath = resolvedPath
	}
	canonicalPath = filepath.Clean(canonicalPath)
	if runtime.GOOS == "windows" {
		canonicalPath = strings.ToLower(canonicalPath)
	}
	return canonicalPath
}
