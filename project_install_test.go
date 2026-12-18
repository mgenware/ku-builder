package ku

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestProjectInstallDirectories(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("requires the Darwin toolchain")
	}
	for _, tool := range []string{"make", "pkg-config", "xcodebuild", "xcrun", "lipo", "otool"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not available", tool)
		}
	}
	arch := ArchArm64
	if runtime.GOARCH == "amd64" {
		arch = ArchX86_64
	} else if runtime.GOARCH != "arm64" {
		t.Skipf("unsupported architecture %s", runtime.GOARCH)
	}

	for _, kind := range []string{"cmake", "make", "meson"} {
		t.Run(kind, func(t *testing.T) {
			if kind == "meson" {
				for _, tool := range []string{"meson", "ninja"} {
					if _, err := exec.LookPath(tool); err != nil {
						t.Skipf("%s not available", tool)
					}
				}
			}
			if kind == "cmake" {
				if _, err := exec.LookPath("cmake"); err != nil {
					t.Skip("cmake not available")
				}
			}
			for _, tc := range []struct {
				name     string
				hasDist  bool
				useDist  bool
				override bool
			}{
				{name: "out"},
				{name: "out-with-dist", hasDist: true},
				{name: "dist", hasDist: true, useDist: true},
				{name: "override", hasDist: true, useDist: true, override: true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					root := t.TempDir()
					src := filepath.Join(root, "src")
					if err := os.Mkdir(src, 0755); err != nil {
						t.Fatal(err)
					}
					writeTestFile(t, filepath.Join(src, "fixture.c"), "int fixture(void) { return 1; }\n", 0644)
					if kind == "cmake" {
						writeTestFile(t, filepath.Join(src, "CMakeLists.txt"), "cmake_minimum_required(VERSION 3.16)\nproject(fixture C)\nadd_library(fixture STATIC fixture.c)\ninstall(TARGETS fixture ARCHIVE DESTINATION \"${CMAKE_INSTALL_LIBDIR}\")\n", 0644)
					} else if kind == "meson" {
						writeTestFile(t, filepath.Join(src, "meson.build"), "project('fixture', 'c')\nlibrary('fixture', 'fixture.c', install: true)\n", 0644)
					} else {
						writeTestFile(t, filepath.Join(src, "configure"), makeTestConfigure, 0755)
						writeTestFile(t, filepath.Join(src, "Makefile.in"), makeTestMakefile, 0644)
					}

					cli := &CLIArgs{DebugBuild: true, NoPull: true}
					shell := NewShell(CreateDefaultTunnel(), cli)
					osEnv := NewOSEnv(shell, SDKMacos, arch)
					out := filepath.Join(root, "out")
					be := &BuildEnv{
						Shell:           shell,
						OSEnv:           osEnv,
						CLIArgs:         cli,
						SDK:             SDKMacos,
						Arch:            arch,
						OutDir:          out,
						OutIncludeDir:   filepath.Join(out, "include"),
						OutLibDir:       filepath.Join(out, "lib"),
						TmpBuildDir:     filepath.Join(root, "build"),
						TmpCrossfileDir: filepath.Join(root, "crossfiles"),
					}
					prefix := out
					if tc.hasDist {
						be.DistDir = filepath.Join(root, "dist")
						be.DistIncludeDir = filepath.Join(be.DistDir, "include")
						be.DistLibDir = filepath.Join(be.DistDir, "lib")
					}
					if tc.useDist {
						prefix = be.DistDir
					}
					repo := &RepoInfo{Name: "fixture", LocalRepoDir: src}
					var project Project
					if kind == "cmake" {
						project = NewCMakeProject(repo, be, LibTypeStatic)
					} else if kind == "meson" {
						project = NewMesonProject(repo, be, LibTypeStatic)
					} else {
						project = NewMakeProject(repo, be, LibTypeStatic)
					}
					initOpt := &ProjectInitOptions{DistBuild: tc.useDist}
					var verifyOpt *VerifyFileOptions
					if tc.override {
						prefix = out
						if kind == "cmake" {
							initOpt.Args = []string{"-DCMAKE_INSTALL_LIBDIR=" + be.OutLibDir}
						} else {
							initOpt.Args = []string{"--prefix=" + out}
						}
						verifyOpt = &VerifyFileOptions{}
					}
					project.Init(initOpt)
					project.Build()
					project.Install("libfixture", verifyOpt)
					if _, err := os.Stat(filepath.Join(prefix, "lib", "libfixture.a")); err != nil {
						t.Fatal(err)
					}
					if tc.name == "out-with-dist" {
						project.Init(&ProjectInitOptions{DistBuild: true})
						project.Build()
						project.Install("libfixture", nil)
						if _, err := os.Stat(filepath.Join(be.DistLibDir, "libfixture.a")); err != nil {
							t.Fatal(err)
						}
					}
					if tc.name == "dist" {
						project.Init(nil)
						project.Build()
						project.Install("libfixture", nil)
						if _, err := os.Stat(filepath.Join(be.OutLibDir, "libfixture.a")); err != nil {
							t.Fatal(err)
						}
					}
				})
			}
		})
	}
}

func writeTestFile(t *testing.T, path, contents string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
}

const makeTestConfigure = `#!/bin/sh
set -eu
for arg in "$@"; do
  case "$arg" in --prefix=*) prefix=${arg#--prefix=} ;; esac
done
src=$(dirname "$0")
printf 'prefix := %s\nCC := %s\nCFLAGS := %s\nAR := %s\nsrc := %s\n' "$prefix" "$CC" "$CFLAGS" "$AR" "$src" > Makefile
cat "$src/Makefile.in" >> Makefile
`

const makeTestMakefile = `
all: libfixture.a
fixture.o:
	$(CC) $(CFLAGS) -c "$(src)/fixture.c" -o fixture.o
libfixture.a: fixture.o
	$(AR) rcs libfixture.a fixture.o
install: libfixture.a
	mkdir -p "$(prefix)/lib"
	cp libfixture.a "$(prefix)/lib/"
`
