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
				name        string
				useDist     bool
				libType     LibType
				verifyDylib bool
			}{
				{name: "out"},
				{name: "out-with-dist"},
				{name: "dist", useDist: true},
				{name: "dynamic-out", libType: LibTypeDynamic},
				{name: "dynamic-dist", useDist: true, libType: LibTypeDynamic},
				{name: "static-project-dylib", useDist: true, verifyDylib: true},
			} {
				if tc.verifyDylib && kind != "cmake" {
					continue
				}
				t.Run(tc.name, func(t *testing.T) {
					root := t.TempDir()
					src := filepath.Join(root, "src")
					if err := os.Mkdir(src, 0755); err != nil {
						t.Fatal(err)
					}
					writeTestFile(t, filepath.Join(src, "fixture.c"), "int fixture(void) { return 1; }\n", 0644)
					if kind == "cmake" {
						writeTestFile(t, filepath.Join(src, "fixture.h"), "int fixture(void);\n", 0644)
						library := "add_library(fixture fixture.c)"
						if tc.verifyDylib {
							library = "add_library(fixture SHARED fixture.c)"
						}
						writeTestFile(t, filepath.Join(src, "CMakeLists.txt"), "cmake_minimum_required(VERSION 3.16)\nproject(fixture C)\n"+library+"\ninstall(TARGETS fixture ARCHIVE DESTINATION \"${CMAKE_INSTALL_LIBDIR}\" LIBRARY DESTINATION \"${CMAKE_INSTALL_LIBDIR}\")\ninstall(FILES fixture.h DESTINATION \"${CMAKE_INSTALL_INCLUDEDIR}\")\n", 0644)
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
					be.DistDir = filepath.Join(root, "dist")
					be.DistIncludeDir = filepath.Join(be.DistDir, "include")
					be.DistLibDir = filepath.Join(be.DistDir, "lib")
					if tc.useDist {
						prefix = be.DistDir
					}
					repo := &RepoInfo{Name: "fixture", LocalRepoDir: src}
					var project Project
					switch kind {
					case "cmake":
						project = NewCMakeProject(repo, be, tc.libType)
					case "meson":
						project = NewMesonProject(repo, be, tc.libType)
					default:
						project = NewMakeProject(repo, be, tc.libType)
					}
					initOpt := &ProjectInitOptions{DistBuild: tc.useDist}
					var verifyOpt *VerifyFileOptions
					if tc.useDist {
						verifyOpt = &VerifyFileOptions{Dylib: tc.verifyDylib}
					}
					project.Init(initOpt)
					project.Build()
					if _, err := os.Stat(be.DistDir); !os.IsNotExist(err) {
						t.Fatalf("dist directory exists before install or cannot be inspected: %v", err)
					}
					project.Install("libfixture", verifyOpt)
					if tc.useDist {
						for _, dir := range []string{be.DistIncludeDir, be.DistLibDir} {
							if info, err := os.Stat(dir); err != nil || !info.IsDir() {
								t.Fatalf("dist install did not create %s: %v", dir, err)
							}
						}
					} else if _, err := os.Stat(be.DistDir); !os.IsNotExist(err) {
						t.Fatalf("out install created dist or cannot be inspected: %v", err)
					}
					ext := ".a"
					if tc.libType == LibTypeDynamic || tc.verifyDylib {
						ext = ".dylib"
					}
					if _, err := os.Stat(filepath.Join(prefix, "lib", "libfixture"+ext)); err != nil {
						t.Fatal(err)
					}
					if kind == "cmake" {
						if _, err := os.Stat(filepath.Join(prefix, "include", "fixture.h")); err != nil {
							t.Fatal(err)
						}
					}
					if tc.name == "out-with-dist" {
						project.Init(&ProjectInitOptions{DistBuild: true})
						project.Build()
						project.Install("libfixture", nil)
						if _, err := os.Stat(filepath.Join(be.DistLibDir, "libfixture.a")); err != nil {
							t.Fatal(err)
						}
						if kind == "cmake" {
							if _, err := os.Stat(filepath.Join(be.DistIncludeDir, "fixture.h")); err != nil {
								t.Fatal(err)
							}
						}
					}
					if tc.name == "dist" {
						marker := filepath.Join(be.DistDir, "marker")
						writeTestFile(t, marker, "preserve", 0644)
						project.Install("libfixture", nil)
						if _, err := os.Stat(marker); err != nil {
							t.Fatalf("repeated install removed existing dist content: %v", err)
						}
						project.Init(nil)
						project.Build()
						project.Install("libfixture", nil)
						if _, err := os.Stat(filepath.Join(be.OutLibDir, "libfixture.a")); err != nil {
							t.Fatal(err)
						}
						if kind == "cmake" {
							if _, err := os.Stat(filepath.Join(be.OutIncludeDir, "fixture.h")); err != nil {
								t.Fatal(err)
							}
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
printf 'prefix := %s\nCC := %s\nCFLAGS := %s\nAR := %s\nsrc := %s\nlib_type := %s\n' "$prefix" "$CC" "$CFLAGS" "$AR" "$src" "$KU_LIB_TYPE" > Makefile
cat "$src/Makefile.in" >> Makefile
`

const makeTestMakefile = `
ifeq ($(lib_type),dynamic)
libfile := libfixture.dylib
else
libfile := libfixture.a
endif
all: $(libfile)
fixture.o:
	$(CC) $(CFLAGS) -c "$(src)/fixture.c" -o fixture.o
libfixture.a: fixture.o
	$(AR) rcs libfixture.a fixture.o
libfixture.dylib: fixture.o
	$(CC) $(CFLAGS) -dynamiclib -o libfixture.dylib fixture.o
install: $(libfile)
	mkdir -p "$(prefix)/lib"
	cp "$(libfile)" "$(prefix)/lib/"
`
