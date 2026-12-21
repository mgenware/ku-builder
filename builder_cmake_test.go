package ku

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestCmakeInstallDirectories(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "out")
	dist := filepath.Join(root, "dist")

	for _, tc := range []struct {
		name           string
		distDir        string
		distLibDir     string
		distIncludeDir string
		distBuild      bool
		binDir         string
		libDir         string
		includeDir     string
	}{
		{name: "out", binDir: out, libDir: filepath.Join(out, "lib"), includeDir: filepath.Join(out, "include")},
		{name: "out-with-dist", distDir: dist, distLibDir: filepath.Join(dist, "lib"), distIncludeDir: filepath.Join(dist, "include"), binDir: out, libDir: filepath.Join(out, "lib"), includeDir: filepath.Join(out, "include")},
		{name: "dist", distDir: dist, distLibDir: filepath.Join(dist, "lib"), distIncludeDir: filepath.Join(dist, "include"), distBuild: true, binDir: dist, libDir: filepath.Join(dist, "lib"), includeDir: filepath.Join(dist, "include")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shell := NewShell(CreateDefaultTunnel(), &CLIArgs{})
			osEnv := NewOSEnv(shell, "", "")
			be := &BuildEnv{
				Shell:          shell,
				OSEnv:          osEnv,
				OutDir:         out,
				OutLibDir:      filepath.Join(out, "lib"),
				OutIncludeDir:  filepath.Join(out, "include"),
				DistDir:        tc.distDir,
				DistLibDir:     tc.distLibDir,
				DistIncludeDir: tc.distIncludeDir,
				TmpBuildDir:    filepath.Join(root, tc.name, "build"),
			}
			builder := NewBuilder(&RepoInfo{Name: "test"}, be, LibTypeStatic)
			if err := builder.setDistBuild(tc.distBuild); err != nil {
				t.Fatal(err)
			}
			args := builder.GetCmakeGenArgs()
			for _, want := range []string{
				"-DCMAKE_INSTALL_PREFIX=" + out,
				"-DCMAKE_INSTALL_BINDIR=" + tc.binDir,
				"-DCMAKE_INSTALL_LIBDIR=" + tc.libDir,
				"-DCMAKE_INSTALL_INCLUDEDIR=" + tc.includeDir,
				"-DCMAKE_PREFIX_PATH=" + out,
				"-DCMAKE_LIBRARY_PATH=" + filepath.Join(out, "lib"),
			} {
				if !slices.Contains(args, want) {
					t.Errorf("missing argument %q in %v", want, args)
				}
			}
		})
	}
}

func TestDistBuildRequiresDistDirectories(t *testing.T) {
	for _, be := range []*BuildEnv{
		{},
		{DistDir: "/dist"},
		{DistLibDir: "/dist/lib"},
		{DistDir: "/dist", DistLibDir: "/dist/lib"},
	} {
		builder := &Builder{BuildEnv: be}
		if err := builder.setDistBuild(true); err == nil {
			t.Fatal("expected an error when dist directories are missing")
		}
	}
}

func TestDistBuildIsPerBuilder(t *testing.T) {
	be := &BuildEnv{OutDir: "/out", DistDir: "/dist", DistLibDir: "/dist/lib", DistIncludeDir: "/dist/include"}
	dependency := &Builder{BuildEnv: be}
	final := &Builder{BuildEnv: be}
	if err := final.setDistBuild(true); err != nil {
		t.Fatal(err)
	}
	if got := dependency.installPrefix(); got != be.OutDir {
		t.Errorf("dependency prefix = %q, want %q", got, be.OutDir)
	}
	if got := final.installPrefix(); got != be.DistDir {
		t.Errorf("final prefix = %q, want %q", got, be.DistDir)
	}
}
