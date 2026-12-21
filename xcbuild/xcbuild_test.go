package xcbuild

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModuleMapForFwListsFilesRecursively(t *testing.T) {
	includeDir := t.TempDir()
	headerDir := filepath.Join(includeDir, "libexample")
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

	gotDir, gotMap, err := moduleMapForFw("libexample", includeDir)
	if err != nil {
		t.Fatal(err)
	}
	if gotDir != headerDir {
		t.Fatalf("module map source dir = %q, want %q", gotDir, headerDir)
	}
	for _, header := range []string{"example.h", "nested/details.h"} {
		if !strings.Contains(gotMap, `header "`+header+`"`) {
			t.Errorf("module map does not list %q:\n%s", header, gotMap)
		}
	}
}

func TestModuleMapForFwFallsBackToNamedHeader(t *testing.T) {
	includeDir := t.TempDir()
	header := filepath.Join(includeDir, "libexample.h")
	if err := os.WriteFile(header, []byte("// umbrella header"), 0644); err != nil {
		t.Fatal(err)
	}

	gotDir, gotMap, err := moduleMapForFw("libexample", includeDir)
	if err != nil {
		t.Fatal(err)
	}
	if gotDir != includeDir {
		t.Fatalf("module map source dir = %q, want %q", gotDir, includeDir)
	}
	if !strings.Contains(gotMap, `header "libexample.h"`) {
		t.Fatalf("module map does not list fallback header:\n%s", gotMap)
	}
}

func TestModuleMapForFwErrorsWhenHeadersAreMissing(t *testing.T) {
	_, _, err := moduleMapForFw("libexample", t.TempDir())
	if err == nil {
		t.Fatal("expected an error when neither the header directory nor named header exists")
	}
}
