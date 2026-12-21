package xcbuild

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHeaderDirectoryForDylibUsesNameWithoutLibPrefix(t *testing.T) {
	includeDir := filepath.Join("build", "dist", "include")
	got := headerPathForDylib(includeDir, "libexample", "")
	want := filepath.Join(includeDir, "example")
	if got != want {
		t.Fatalf("header directory = %q, want %q", got, want)
	}
}

func TestHeaderDirectoryForDylibUsesExplicitMap(t *testing.T) {
	includeDir := filepath.Join("build", "dist", "include")
	got := headerPathForDylib(includeDir, "libexample", "custom/example")
	want := filepath.Join(includeDir, "custom", "example")
	if got != want {
		t.Fatalf("header directory = %q, want %q", got, want)
	}
}

func TestModuleMapForHeaderDirListsFilesRecursively(t *testing.T) {
	includeDir := t.TempDir()
	headerDir := filepath.Join(includeDir, "example")
	headers := []string{
		filepath.Join(headerDir, "example.h"),
		filepath.Join(headerDir, "nested", "details.h"),
	}
	for _, header := range headers {
		if err := os.MkdirAll(filepath.Dir(header), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(header, []byte("// header"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	gotMap, isDir, err := moduleMapForHeaderPath("libexample", headerDir, false)
	if err != nil {
		t.Fatal(err)
	}
	if !isDir {
		t.Fatal("expected directory source")
	}
	dest := t.TempDir()
	if output, err := exec.Command("cp", headerCopyArgs(headerDir, dest, isDir)...).CombinedOutput(); err != nil {
		t.Fatalf("copy headers: %v: %s", err, output)
	}
	for _, header := range []string{"example.h", "nested/details.h"} {
		if !strings.Contains(gotMap, `header "`+header+`"`) {
			t.Errorf("module map does not list %q:\n%s", header, gotMap)
		}
		if _, err := os.Stat(filepath.Join(dest, header)); err != nil {
			t.Errorf("module map header %q was not copied: %v", header, err)
		}
	}
}

func TestModuleMapForHeaderDirErrorsWhenHeadersAreMissing(t *testing.T) {
	_, _, err := moduleMapForHeaderPath("libexample", t.TempDir(), false)
	if err == nil {
		t.Fatal("expected an error when the header directory has no files")
	}
}

func TestMappedHeaderFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "single.h")
	if err := os.WriteFile(source, []byte("// header"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked.h")
	if err := os.Symlink("single.h", link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{source, link} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			gotMap, isDir, err := moduleMapForHeaderPath("libexample", path, true)
			if err != nil {
				t.Fatal(err)
			}
			if isDir || !strings.Contains(gotMap, `header "`+filepath.Base(path)+`"`) {
				t.Fatalf("unexpected module map or source type: %s", gotMap)
			}
			dest := t.TempDir()
			if output, err := exec.Command("cp", headerCopyArgs(path, dest, isDir)...).CombinedOutput(); err != nil {
				t.Fatalf("copy header: %v: %s", err, output)
			}
			data, err := os.ReadFile(filepath.Join(dest, filepath.Base(path)))
			if err != nil || string(data) != "// header" {
				t.Fatalf("copied header = %q, error = %v", data, err)
			}
		})
	}
}

func TestHeaderPathMissingOrDefaultFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "example")
	if err := os.WriteFile(file, []byte("// header"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path      string
		allowFile bool
	}{
		{file, false},
		{filepath.Join(dir, "missing"), false},
		{filepath.Join(dir, "missing.h"), true},
	} {
		if _, _, err := moduleMapForHeaderPath("libexample", tc.path, tc.allowFile); err == nil {
			t.Errorf("expected error for header source %s", tc.path)
		}
	}
}
