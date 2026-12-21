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
