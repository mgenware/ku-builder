package ku

import (
	"path/filepath"
	"strings"
)

// MinMacosVersion is the minimum macOS deployment target.
const MinMacosVersion = "13.0"

// MinIosVersion is the minimum iOS deployment target.
const MinIosVersion = "16.0"

// MinAndroidAPI is the minimum Android API level.
const MinAndroidAPI = "26"

// OutDirName is the name of the output directory.
const OutDirName = "out"

// DistDirName is the name of the distribution directory.
const DistDirName = "dist"

// GlobalRepoDir is the default directory for repository checkouts.
var GlobalRepoDir string
var globalBuildDir string

// PlatformEnum identifies a supported build platform.
type PlatformEnum string

// Supported platform values.
const (
	PlatformMacos   PlatformEnum = "macos"
	PlatformIos     PlatformEnum = "ios"
	PlatformDarwin  PlatformEnum = "darwin"
	PlatformAndroid PlatformEnum = "android"
)

// ArchEnum identifies a supported CPU architecture.
type ArchEnum string

// Supported architecture values.
const (
	ArchArm64  ArchEnum = "arm64"
	ArchX86_64 ArchEnum = "x86_64"
)

// SupportedArchs contains the architectures accepted by the CLI.
var SupportedArchs = map[ArchEnum]bool{
	ArchArm64:  true,
	ArchX86_64: true,
}

// SDKEnum identifies a supported SDK.
type SDKEnum string

// Supported SDK values.
const (
	SDKMacos        SDKEnum = "macosx"
	SDKIos          SDKEnum = "iphoneos"
	SDKIosSimulator SDKEnum = "iphonesimulator"
	SDKAndroid      SDKEnum = "android"
)

// SupportedSDKs contains the SDKs accepted by the CLI.
var SupportedSDKs = map[SDKEnum]bool{
	SDKMacos:        true,
	SDKIos:          true,
	SDKIosSimulator: true,
	SDKAndroid:      true,
}

// FatSDKs contains SDKs that need to be built as fat binaries.
var FatSDKs = map[SDKEnum]bool{
	SDKMacos:        true,
	SDKIosSimulator: true,
}

// PlatformSDKs maps platforms to their supported SDKs.
var PlatformSDKs = map[PlatformEnum][]SDKEnum{
	PlatformMacos:   {SDKMacos},
	PlatformIos:     {SDKIos, SDKIosSimulator},
	PlatformDarwin:  {SDKMacos, SDKIos, SDKIosSimulator},
	PlatformAndroid: {SDKAndroid},
}

// SDKArchs maps SDKs to their supported architectures.
var SDKArchs = map[SDKEnum][]ArchEnum{
	SDKMacos:        {ArchArm64, ArchX86_64},
	SDKIos:          {ArchArm64},
	SDKIosSimulator: {ArchArm64},
	SDKAndroid:      {ArchArm64, ArchX86_64},
}

// LibType identifies whether a library is static or dynamic.
type LibType int

// Supported library types.
const (
	LibTypeStatic LibType = iota
	LibTypeDynamic
)

// String returns the textual name of the library type.
func (t LibType) String() string {
	switch t {
	case LibTypeStatic:
		return "static"
	case LibTypeDynamic:
		return "dynamic"
	default:
		return "unknown"
	}
}

// BuildSystemEnum identifies a supported build system.
type BuildSystemEnum string

// Supported build system values.
const (
	BuildSystemMake  BuildSystemEnum = "make"
	BuildSystemCmake BuildSystemEnum = "cmake"
	BuildSystemMeson BuildSystemEnum = "meson"
)

// SupportedLibTypes contains the library types supported by ku-builder.
var SupportedLibTypes = map[LibType]bool{
	LibTypeStatic:  true,
	LibTypeDynamic: true,
}

// GetBuildTypeDir returns the build directory for a debug or release build.
func GetBuildTypeDir(debug bool) string {
	if debug {
		return filepath.Join(globalBuildDir, "debug")
	}
	return filepath.Join(globalBuildDir, "release")
}

// GetSDKDir joins a build directory and SDK directory name.
func GetSDKDir(buildDir string, sdk SDKEnum) string {
	return filepath.Join(buildDir, "sdk-"+string(sdk))
}

// GetSDKArchDir joins an SDK directory and architecture directory name.
func GetSDKArchDir(sdkDir string, arch ArchEnum) string {
	return filepath.Join(sdkDir, string(arch))
}

// GetSDKFrameworkDir returns the framework directory under an SDK directory.
func GetSDKFrameworkDir(sdkDir string) string {
	return filepath.Join(sdkDir, "framework")
}

// GetXCFrameworkDir returns the XCFramework output directory.
func GetXCFrameworkDir(buildTypeDir string) string {
	return filepath.Join(buildTypeDir, "xcframework")
}

// GetOldArch returns the legacy architecture name used by some toolchains.
func GetOldArch(arch ArchEnum) string {
	if arch == ArchArm64 {
		return "aarch64"
	}
	return "x86_64"
}

// GetABI returns the Android ABI name for an architecture.
func GetABI(arch ArchEnum) string {
	if arch == ArchArm64 {
		return "arm64-v8a"
	}
	return "x86_64"
}

// GetTargetLibName ensures that a target library name starts with "lib".
func GetTargetLibName(target string) string {
	if strings.HasPrefix(target, "lib") {
		return target
	}
	return "lib" + target
}

func mustAbs(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		panic(err)
	}
	return abs
}

func init() {
	GlobalRepoDir = mustAbs("./repo")
	globalBuildDir = mustAbs("./build")
}
