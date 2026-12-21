package ku

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder/io2"
)

// Contains resolved SDK, architecture, target, output, and temporary paths.
type BuildEnv struct {
	// Provides command and logging operations.
	Shell *Shell
	// Contains the selected SDK and architecture.
	OSEnv *OSEnv

	// References the parsed shell arguments.
	CLIArgs *CLIArgs
	// References the selected SDK.
	SDK SDKEnum
	// References the selected architecture.
	Arch ArchEnum

	// Names the build target, such as ffmpeg.
	Target string
	// Names the target library, such as libffmpeg.
	TargetLibName string

	// BuildTypeDir = ${RootBuildDir}/${release/debug}
	BuildTypeDir string
	// SDKDir = ${BuildTypeDir}/${Platform}/${SDK}
	SDKDir string
	// ArchDir = ${BuildTypeDir}/${Platform}/${SDK}/${Arch}
	ArchDir string

	// TargetDir: ${ArchDir}/${Target}
	TargetDir string

	// Out = ${TargetDir}/out
	OutDir string
	// ${OutDir}/include
	OutIncludeDir string
	// ${OutDir}/lib
	OutLibDir string

	// Dist dir for the target; created when needed.
	DistDir string
	// ${DistDir}/include
	DistIncludeDir string
	// ${DistDir}/lib
	DistLibDir string

	// TmpDir = ${TargetDir}/tmp
	TmpDir string

	// TmpBuildDir is the temporary build directory.
	TmpBuildDir string
	// TmpCrossfileDir is the temporary cross-file directory.
	TmpCrossfileDir string
}

// NewBuildEnv creates a BuildEnv from a shell and operating-system environment.
func NewBuildEnv(shell *Shell, env *OSEnv) *BuildEnv {
	cliArgs := shell.Args

	buildTypeDir := GetBuildTypeDir(cliArgs.DebugBuild)
	sdkDir := GetSDKDir(buildTypeDir, env.SDK)
	archDir := filepath.Join(sdkDir, string(env.Arch))
	target := cliArgs.Target
	targetDir := filepath.Join(archDir, target)
	outDir := filepath.Join(targetDir, OutDirName)
	distDir := filepath.Join(targetDir, DistDirName)
	tmpDir := filepath.Join(targetDir, "tmp")
	tmpBuildDir := filepath.Join(tmpDir, "build")
	tmpCrossfileDir := filepath.Join(tmpDir, "crossfiles")

	// Validate arch.
	sdkArchs := SDKArchs[env.SDK]
	if !slices.Contains(sdkArchs, env.Arch) {
		shell.Quit(fmt.Sprintf("Unsupported arch %s for SDK %s, valid archs: %v", env.Arch, env.SDK, sdkArchs))
	}
	outIncludeDir := filepath.Join(outDir, "include")
	outLibDir := filepath.Join(outDir, "lib")

	io2.Mkdirp(outIncludeDir)
	io2.Mkdirp(outLibDir)

	ctx := &BuildEnv{
		Shell:   shell,
		OSEnv:   env,
		CLIArgs: shell.Args,
		SDK:     env.SDK,
		Arch:    env.Arch,

		Target: target,

		BuildTypeDir:    buildTypeDir,
		SDKDir:          sdkDir,
		ArchDir:         archDir,
		TargetDir:       targetDir,
		OutDir:          outDir,
		OutIncludeDir:   outIncludeDir,
		OutLibDir:       outLibDir,
		DistDir:         distDir,
		DistIncludeDir:  filepath.Join(distDir, "include"),
		DistLibDir:      filepath.Join(distDir, "lib"),
		TmpDir:          tmpDir,
		TmpBuildDir:     tmpBuildDir,
		TmpCrossfileDir: tmpCrossfileDir,
	}

	targetLibName := GetTargetLibName(target)
	ctx.TargetLibName = targetLibName

	return ctx
}

// CreateTmpPatchDir creates and returns the temporary patch directory.
func (be *BuildEnv) CreateTmpPatchDir() string {
	dir := filepath.Join(be.TmpDir, "patch")
	io2.Mkdirp(dir)
	return dir
}

// LogSummary logs the target SDK and architecture being built.
func (be *BuildEnv) LogSummary() {
	shell := be.Shell
	cliArgs := shell.Args
	osEnv := be.OSEnv

	shell.Log(j9.LogLevelWarning, "Building target: "+cliArgs.Target+"-"+string(osEnv.SDK)+"-"+string(osEnv.Arch))
}

// VerifyFileOptions controls post-build file verification.
type VerifyFileOptions struct {
	// Verify a dynamic library even when the builder's library type is static.
	Dylib bool
	// SkipDarwinSDKVerCheck disables minimum SDK version verification on Darwin.
	SkipDarwinSDKVerCheck bool
	// DarwinSDKVer overrides the minimum Darwin SDK version used during verification.
	DarwinSDKVer string
}
