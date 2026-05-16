package filepathutil

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestIsPathWithinDirectory(t *testing.T) {
	baseDir := t.TempDir()
	childFile := filepath.Join(baseDir, "nested", "child.txt")
	if err := os.MkdirAll(filepath.Dir(childFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(childFile, []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}

	if !IsPathWithinDirectory(childFile, baseDir) {
		t.Fatalf("expected %q to be inside %q", childFile, baseDir)
	}

	outsideFile := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outsideFile, []byte("nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if IsPathWithinDirectory(outsideFile, baseDir) {
		t.Fatalf("expected %q to be outside %q", outsideFile, baseDir)
	}
}

func TestIsPathWithinDirectoryWithSymlinkedDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is not reliable on all Windows runners")
	}

	realDir := t.TempDir()
	aliasDir := filepath.Join(t.TempDir(), "templates-link")
	if err := os.Symlink(realDir, aliasDir); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	childFile := filepath.Join(realDir, "helpers", "allowed.js")
	if err := os.MkdirAll(filepath.Dir(childFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(childFile, []byte("module.exports = {};"), 0o600); err != nil {
		t.Fatal(err)
	}

	if !IsPathWithinDirectory(childFile, aliasDir) {
		t.Fatalf("expected %q to be inside symlinked dir %q", childFile, aliasDir)
	}
}

func TestSafeJoin(t *testing.T) {
	base := t.TempDir()

	cases := []struct {
		name    string
		sub     string
		wantErr bool
	}{
		{"plain filename", "template.yaml", false},
		{"nested subdir", filepath.Join("cves", "2024", "x.yaml"), false},
		{"single dot-segment", filepath.Join(".", "ok.yaml"), false},
		{"empty sub", "", true},
		{"absolute sub", string(filepath.Separator) + "etc" + string(filepath.Separator) + "passwd", true},
		{"parent traversal", filepath.Join("..", "escape.yaml"), true},
		{"deep parent traversal", filepath.Join("..", "..", "..", "escape.yaml"), true},
		{"mid-segment traversal", filepath.Join("subdir", "..", "..", "escape.yaml"), true},
		{"resolves to base itself", ".", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			joined, err := SafeJoin(base, tc.sub)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("SafeJoin(%q, %q) returned %q; expected error", base, tc.sub, joined)
				}
				return
			}
			if err != nil {
				t.Fatalf("SafeJoin(%q, %q) returned unexpected error: %v", base, tc.sub, err)
			}
			// Verify textually (no symlink resolution): the cleaned join of
			// base/sub must have the cleaned base as its prefix.
			absBase, err := filepath.Abs(filepath.Clean(base))
			if err != nil {
				t.Fatalf("Abs(base) failed: %v", err)
			}
			absJoined, err := filepath.Abs(joined)
			if err != nil {
				t.Fatalf("Abs(joined) failed: %v", err)
			}
			rel, err := filepath.Rel(absBase, absJoined)
			if err != nil || rel == "." || rel == ".." {
				t.Fatalf("SafeJoin returned %q which is not strictly inside base %q (rel=%q err=%v)", joined, base, rel, err)
			}
		})
	}
}

// TestSafeJoinAgainstSymlinkAsymmetry guards against regressions where the
// joined file does not yet exist (so EvalSymlinks fails on it) while the base
// directory itself is a symlink target (so EvalSymlinks would rewrite it).
// SafeJoin must remain a textual check and accept the call.
func TestSafeJoinAgainstSymlinkAsymmetry(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation is not reliable on all Windows runners")
	}
	realDir := t.TempDir()
	aliasDir := filepath.Join(t.TempDir(), "templates-link")
	if err := os.Symlink(realDir, aliasDir); err != nil {
		t.Fatalf("create symlink: %v", err)
	}
	joined, err := SafeJoin(aliasDir, "template.yaml")
	if err != nil {
		t.Fatalf("SafeJoin via symlinked base returned unexpected error: %v", err)
	}
	if joined != filepath.Join(aliasDir, "template.yaml") {
		t.Fatalf("SafeJoin returned %q, expected %q", joined, filepath.Join(aliasDir, "template.yaml"))
	}
}
