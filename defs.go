package ku

import (
	"path/filepath"
	"strings"
)

// Specifies the minimum macOS deployment target.
const MinMacosVersion = "13.0"

// Specifies the minimum iOS deployment target.
const MinIosVersion = "16.0"

// Specifies the minimum Android API level.
const MinAndroidAPI = "26"

// Names the output directory.
const OutDirName = "out"

// Names the distribution directory.
const DistDirName = "dist"

// Stores the default directory for repository checkouts.
var GlobalRepoDir string
var globalBuildDir string

// Identifies a supported build platform.
type PlatformEnum string

const (
	// Targets macOS.
	PlatformMacos PlatformEnum = "macos"
	// Targets iOS devices.
	PlatformIos PlatformEnum = "ios"
	// Targets macOS and iOS.
	PlatformDarwin PlatformEnum = "darwin"
	// Targets Android.
	PlatformAndroid PlatformEnum = "android"
)

// Identifies a supported CPU architecture.
type ArchEnum string

const (
	// Targets 64-bit ARM.
	ArchArm64 ArchEnum = "arm64"
	// Targets 64-bit x86.
	ArchX86_64 ArchEnum = "x86_64"
)

// Lists the architectures accepted by the CLI.
var SupportedArchs = map[ArchEnum]bool{
	ArchArm64:  true,
	ArchX86_64: true,
}

// Identifies a supported SDK.
type SDKEnum string

const (
	// Targets the macOS SDK.
	SDKMacos SDKEnum = "macosx"
	// Targets the iOS device SDK.
	SDKIos SDKEnum = "iphoneos"
	// Targets the iOS simulator SDK.
	SDKIosSimulator SDKEnum = "iphonesimulator"
	// Targets the Android SDK.
	SDKAndroid SDKEnum = "android"
)

// Lists the SDKs accepted by the CLI.
var SupportedSDKs = map[SDKEnum]bool{
	SDKMacos:        true,
	SDKIos:          true,
	SDKIosSimulator: true,
	SDKAndroid:      true,
}

// Lists SDKs that need to be built as fat binaries.
var FatSDKs = map[SDKEnum]bool{
	SDKMacos:        true,
	SDKIosSimulator: true,
}

// Maps platforms to their supported SDKs.
var PlatformSDKs = map[PlatformEnum][]SDKEnum{
	PlatformMacos:   {SDKMacos},
	PlatformIos:     {SDKIos, SDKIosSimulator},
	PlatformDarwin:  {SDKMacos, SDKIos, SDKIosSimulator},
	PlatformAndroid: {SDKAndroid},
}

// Maps SDKs to their supported architectures.
var SDKArchs = map[SDKEnum][]ArchEnum{
	SDKMacos:        {ArchArm64, ArchX86_64},
	SDKIos:          {ArchArm64},
	SDKIosSimulator: {ArchArm64},
	SDKAndroid:      {ArchArm64, ArchX86_64},
}

// Identifies whether a library is static or dynamic.
type LibType int

const (
	// Represents a static library.
	LibTypeStatic LibType = iota
	// Represents a dynamic library.
	LibTypeDynamic
)

// Returns the textual name of the library type.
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

// Identifies a supported build system.
type BuildSystemEnum string

const (
	// Uses Make.
	BuildSystemMake BuildSystemEnum = "make"
	// Uses CMake.
	BuildSystemCmake BuildSystemEnum = "cmake"
	// Uses Meson.
	BuildSystemMeson BuildSystemEnum = "meson"
)

// Lists the library types supported by ku-builder.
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
