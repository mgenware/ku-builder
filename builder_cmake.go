package ku

import (
	"fmt"
	"runtime"

	"github.com/mgenware/j9/v3"
)

// RunCmakeGenOptions configures CMake project generation.
type RunCmakeGenOptions struct {
	// Args contains CMake command-line arguments.
	Args []string
	// Env contains environment variables for the CMake process.
	Env []string
}

// RunCmakeGen runs CMake to generate a build tree.
func (bp *Builder) RunCmakeGen(opt *RunCmakeGenOptions) {
	bp.NotNullOrQuit(opt, "opt")

	// Note: `opt.Env` should come at last to allow overriding builtin env if needed.
	env := append(bp.GetKuBuiltinEnv(true), opt.Env...)
	env = append(env,
		"KU_CMAKE_ACTION=gen",
	)

	bp.Shell.Spawn(&j9.SpawnOpt{
		Name: "cmake",
		Args: opt.Args,
		Env:  env,
	})
}

// CmakeActionType identifies a CMake build or install action.
// CmakeActionType identifies a CMake build or install action.
type CmakeActionType string

// Supported CMake action values.
const (
	CmakeActionBuild   CmakeActionType = "build"
	CmakeActionInstall CmakeActionType = "install"
)

// RunCmakeBuildOrInstallOptions configures a CMake build or install operation.
type RunCmakeBuildOrInstallOptions struct {
	// Required.
	Action CmakeActionType

	// Target selects a CMake target; an empty Target builds the default target.
	Target string
	// ExtraArgs contains additional CMake arguments.
	ExtraArgs []string
	// Env contains environment variables for the CMake process.
	Env []string
}

// RunCmakeBuildOrInstall runs a CMake build or install action.
func (bp *Builder) RunCmakeBuildOrInstall(opt *RunCmakeBuildOrInstallOptions, outFile string, vfOpt *VerifyFileOptions) {
	bp.NotNullOrQuit(opt, "opt")
	bp.NotNullOrQuit(opt.Action, "opt.Action")

	args := []string{
		"--" + string(opt.Action), ".",
	}

	if opt.Target != "" {
		if opt.Action == CmakeActionInstall {
			bp.Shell.Quit("opt.Target is not supported for install")
		}
		args = append(args, "--target", opt.Target)
	}

	var config string
	cliArgs := bp.Shell.Args
	if cliArgs.DebugBuild {
		config = "Debug"
	} else {
		config = "Release"
	}
	args = append(args, "--config", config)

	// Strip during production install.
	if opt.Action == CmakeActionInstall && !cliArgs.DebugBuild {
		// This uses `CMAKE_STRIP`, which is set by Android toolchain.
		args = append(args, "--strip")
	}

	if opt.Action == CmakeActionBuild {
		numCores := runtime.NumCPU()
		args = append(args, "-j", fmt.Sprintf("%v", numCores))
	}

	// Extra args.
	if len(opt.ExtraArgs) > 0 {
		args = append(args, opt.ExtraArgs...)
	}

	// Note: `opt.Env` should be set after `GetKuBuiltinEnv`.
	env := append(bp.GetKuBuiltinEnv(false), opt.Env...)
	env = append(env,
		"KU_CMAKE_ACTION="+string(opt.Action),
	)
	if opt.Action == CmakeActionInstall {
		bp.prepareInstall()
	}
	bp.Shell.Spawn(&j9.SpawnOpt{
		Name: "cmake",
		Args: args,
		Env:  env,
	})

	bp.VerifyFile(outFile, vfOpt)
}

// RunCmakeBuild builds the default CMake target.
func (bp *Builder) RunCmakeBuild() {
	bp.RunCmakeBuildTarget("")
}

// RunCmakeBuildTarget builds a named CMake target.
func (bp *Builder) RunCmakeBuildTarget(target string) {
	opt := &RunCmakeBuildOrInstallOptions{
		Action: CmakeActionBuild,
		Target: target,
	}
	bp.RunCmakeBuildOrInstall(opt, "", nil)
}

// RunCmakeInstall installs the CMake project and verifies an optional output file.
func (bp *Builder) RunCmakeInstall(outFile string, vfOpt *VerifyFileOptions) {
	opt := &RunCmakeBuildOrInstallOptions{
		Action: CmakeActionInstall,
	}
	bp.RunCmakeBuildOrInstall(opt, outFile, vfOpt)
}

// GetCmakeGenArgsOptions controls CMake argument generation.
type GetCmakeGenArgsOptions struct {
	// EnableSystemPath enables the system include and library search paths.
	EnableSystemPath bool
	// Preset selects a CMake preset name.
	Preset string
	// CleanBuild clears the CMake build directory before generation.
	CleanBuild bool
}

// GetCmakeGenArgs returns the default CMake generation arguments.
func (bp *Builder) GetCmakeGenArgs() []string {
	return bp.GetCmakeGenArgsWithOptions(nil)
}

// GetCmakeGenArgsWithOptions returns CMake generation arguments with custom options.
func (bp *Builder) GetCmakeGenArgsWithOptions(opt *GetCmakeGenArgsOptions) []string {
	if opt == nil {
		opt = &GetCmakeGenArgsOptions{}
	}

	libType := bp.LibType
	var isDylib bool
	if SupportedLibTypes[libType] {
		isDylib = libType == LibTypeDynamic
	} else {
		bp.Shell.Quit(fmt.Sprintf("Invalid libType: %v, valid types: %v", libType, SupportedLibTypes))
	}

	var targetOS string
	osEnv := bp.OS
	buildEnv := bp.BuildEnv
	cliArgs := bp.Shell.Args

	installBinDir := buildEnv.OutDir
	installLibDir := buildEnv.OutLibDir
	installIncludeDir := buildEnv.OutIncludeDir
	if bp.distBuild {
		installBinDir = buildEnv.DistDir
		installLibDir = buildEnv.DistLibDir
		installIncludeDir = buildEnv.DistIncludeDir
	}

	switch osEnv.SDK {
	case SDKMacos:
		targetOS = "Darwin"
	case SDKIos:
		fallthrough
	case SDKIosSimulator:
		targetOS = "iOS"
	case SDKAndroid:
		targetOS = "Android"
	}

	args := []string{
		"-DCMAKE_SYSTEM_NAME=" + targetOS,
		// Keep other relative install destinations and dependency searches in out.
		"-DCMAKE_INSTALL_PREFIX=" + buildEnv.OutDir,
		"-DCMAKE_INSTALL_BINDIR=" + installBinDir,
		"-DCMAKE_INSTALL_LIBDIR=" + installLibDir,
		"-DCMAKE_INSTALL_INCLUDEDIR=" + installIncludeDir,
		"-DCMAKE_PREFIX_PATH=" + buildEnv.OutDir,
		"-DCMAKE_LIBRARY_PATH=" + buildEnv.OutLibDir,
	}

	if !opt.EnableSystemPath {
		args = append(args,
			"-DCMAKE_FIND_USE_CMAKE_SYSTEM_PATH=0",
			"-DCMAKE_FIND_USE_SYSTEM_ENVIRONMENT_PATH=0",
		)
	}

	args = append(args,
		"-DCMAKE_POSITION_INDEPENDENT_CODE=1",
	)

	isDylibStr := "0"
	if isDylib {
		isDylibStr = "1"
	}
	args = append(args,
		"-DBUILD_SHARED_LIBS="+isDylibStr,
		"-DCMAKE_MAKE_PROGRAM="+osEnv.GetMakePath(),
	)

	if osEnv.IsDarwinPlatform() {
		targetTriple := osEnv.GetDarwinClangTargetTriple()
		args = append(args,
			// SDK
			"-DCMAKE_OSX_SYSROOT="+osEnv.GetSDKRootPath(),
			// Min SDK
			"-DCMAKE_OSX_DEPLOYMENT_TARGET="+osEnv.MinDarwinSDKVer(),
			// -arch
			"-DCMAKE_OSX_ARCHITECTURES="+string(osEnv.Arch),
			"-DCMAKE_MACOSX_BUNDLE=0",
			"-DCMAKE_XCODE_ATTRIBUTE_CODE_SIGNING_ALLOWED=0",
			"-DCMAKE_SYSTEM_PROCESSOR="+string(osEnv.Arch),
			// Lang targets.
			"-DCMAKE_C_COMPILER_TARGET="+targetTriple,
			"-DCMAKE_CXX_COMPILER_TARGET="+targetTriple,
			"-DCMAKE_ASM_COMPILER_TARGET="+targetTriple,
		)

		toolchainPathMap := bp.GetToolchainPathMapWithOptions(BuildSystemCmake)
		for _, pair := range toolchainPathMap {
			args = append(args, "-D"+pair[0]+"="+pair[1])
		}
	}

	if osEnv.IsAndroidPlatform() {
		coreEnv := bp.GetCoreSetupEnv()
		for _, val := range coreEnv {
			args = append(args, "-D"+val)
		}

		ndk := osEnv.GetNDKPath()
		abi := GetABI(osEnv.Arch)
		args = append(args,
			"-DCMAKE_ANDROID_NDK="+ndk,
			"-DCMAKE_TOOLCHAIN_FILE="+osEnv.GetNDKCmakeToolchainFile(),
			"-DCMAKE_ANDROID_ARCH_ABI="+abi,
			"-DCMAKE_SYSTEM_VERSION="+MinAndroidAPI,
		)
	}

	var buildType string
	if cliArgs.DebugBuild {
		buildType = "Debug"
	} else {
		buildType = "Release"
	}
	args = append(args, "-DCMAKE_BUILD_TYPE="+buildType)

	if cliArgs.CleanBuild || opt.CleanBuild {
		args = append(args, "--fresh")
	}
	if opt.Preset != "" {
		args = append(args, "--preset", opt.Preset)
	}

	// Put source and build dir arguments at the end.
	args = append(args, "-S", ".")
	args = append(args, "-B", bp.mustGetBuildDir(opt.CleanBuild))

	return args
}

// GoToBuildDir changes to the selected CMake or Meson build directory.
func (bp *Builder) GoToBuildDir() string {
	buildDir := bp.mustGetBuildDir(false)
	bp.Shell.CD(buildDir)
	return buildDir
}
