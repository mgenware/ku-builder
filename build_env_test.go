package ku

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildEnvDistPathsAreLazy(t *testing.T) {
	oldBuildDir := globalBuildDir
	globalBuildDir = t.TempDir()
	t.Cleanup(func() { globalBuildDir = oldBuildDir })

	shell := NewShell(CreateDefaultTunnel(), &CLIArgs{Target: "fixture"})
	be := NewBuildEnv(shell, NewOSEnv(shell, SDKMacos, ArchArm64))

	if be.DistDir != filepath.Join(be.TargetDir, "dist") ||
		be.DistIncludeDir != filepath.Join(be.DistDir, "include") ||
		be.DistLibDir != filepath.Join(be.DistDir, "lib") {
		t.Fatalf("unexpected dist paths: %q, %q, %q", be.DistDir, be.DistIncludeDir, be.DistLibDir)
	}
	if _, err := os.Stat(be.DistDir); !os.IsNotExist(err) {
		t.Fatalf("dist directory exists before install or cannot be inspected: %v", err)
	}
}

func TestCreateTmpPatchDir(t *testing.T) {
	be := &BuildEnv{TmpDir: filepath.Join(t.TempDir(), "tmp")}
	want := filepath.Join(be.TmpDir, "patch")
	if got := be.CreateTmpPatchDir(); got != want {
		t.Fatalf("got patch directory %q, want %q", got, want)
	}
	marker := filepath.Join(want, "marker")
	writeTestFile(t, marker, "existing", 0644)

	if got := be.CreateTmpPatchDir(); got != want {
		t.Fatalf("got patch directory %q on second call, want %q", got, want)
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "existing" {
		t.Fatalf("existing patch directory contents changed: %q, %v", data, err)
	}
}

func TestCreateTmpPatchDirFailure(t *testing.T) {
	be := &BuildEnv{TmpDir: t.TempDir()}
	writeTestFile(t, filepath.Join(be.TmpDir, "patch"), "not a directory", 0644)
	defer func() {
		if recover() == nil {
			t.Error("expected directory creation to fail")
		}
	}()
	be.CreateTmpPatchDir()
}

func TestCleanBuildDirs(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mode        AutoCleanTarget
		cleanOut    bool
		cleanDist   bool
		distMissing bool
	}{
		{name: "all", mode: AutoCleanAll, cleanOut: true, cleanDist: true},
		{name: "out", mode: AutoCleanOutDir, cleanOut: true},
		{name: "dist", mode: AutoCleanDistDir, cleanDist: true},
		{name: "none", mode: AutoCleanNone},
		{name: "missing-dist", mode: AutoCleanAll, cleanOut: true, cleanDist: true, distMissing: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			be := &BuildEnv{
				Shell:   NewShell(CreateDefaultTunnel(), &CLIArgs{}),
				OutDir:  filepath.Join(root, "out"),
				DistDir: filepath.Join(root, "dist"),
			}
			if err := os.MkdirAll(be.OutDir, 0755); err != nil {
				t.Fatal(err)
			}
			outMarker := filepath.Join(be.OutDir, "marker")
			writeTestFile(t, outMarker, "out", 0644)
			distMarker := filepath.Join(be.DistDir, "marker")
			if !tc.distMissing {
				if err := os.MkdirAll(be.DistDir, 0755); err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, distMarker, "dist", 0644)
			}

			cleanBuildDirs(be, tc.mode)

			_, outErr := os.Stat(outMarker)
			if tc.cleanOut && !os.IsNotExist(outErr) || !tc.cleanOut && outErr != nil {
				t.Fatalf("unexpected out marker state: %v", outErr)
			}
			_, distErr := os.Stat(be.DistDir)
			if tc.cleanDist || tc.distMissing {
				if !os.IsNotExist(distErr) {
					t.Fatalf("dist directory was not removed or was recreated: %v", distErr)
				}
			} else if _, err := os.Stat(distMarker); err != nil {
				t.Fatalf("dist content was not preserved: %v", err)
			}
		})
	}
}
