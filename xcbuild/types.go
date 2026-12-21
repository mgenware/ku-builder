package xcbuild

import (
	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder"
)

// XCContext contains shared CLI and shell state for XCFramework builds.
type XCContext struct {
	// CLIArgs contains parsed command-line arguments.
	CLIArgs *ku.CLIArgs
	// Tunnel provides process and shell operations.
	Tunnel *j9.Tunnel
	// Target is the selected build target.
	Target string
}

// XCDylibContext contains a dynamic library build context and target SDK.
type XCDylibContext struct {
	// XCCtx is the parent XCFramework build context.
	XCCtx *XCContext
	// Info describes the dynamic library.
	Info *XCDylibInfo
	// SDK is the target SDK.
	SDK ku.SDKEnum
}

// XCBuildOptions configures an XCFramework build.
type XCBuildOptions struct {
	// The fallback target if -target is not provided in CLI args.
	DefaultTarget string

	// The allowed targets for CLI args.
	AllowedTargets []string
	// LibNames contains library names included in the XCFramework.
	LibNames []string

	// K: lib name. V: header relative path.
	LibHeaderPathMap map[string]string

	// GetModuleMapTargets returns targets that should receive module maps.
	GetModuleMapTargets func(ctx *XCContext) []string
	// GetDylibModuleMapContent returns module map content for a dynamic library.
	GetDylibModuleMapContent func(ctx *XCDylibContext) string

	// An optional subdirectory under lib/ to search for dylibs.
	LibSubDir string

	// An optional subdirectory under include/ to search for headers.
	IncludeSubDir string

	// Default is false. Only update dependency rpaths that are in the build directory.
	// If true, update all dependency rpaths that are not in /usr/bin.
	AggressiveDepRpathUpdates bool
}

// XCDylibInfo describes a dynamic library name and file name.
type XCDylibInfo struct {
	// Can be either a lib name or ffapp (ffprobe).
	// Example: libavformat
	Name string
	// Example: libavformat.61.7.100.dylib
	FileName string
}

type iFrameworkInfo struct {
	// LibInfo identifies the library packaged in the framework.
	LibInfo XCDylibInfo
	// Example: sdk-iphoneos/framework/ffprobe/libavformat.framework
	Path string
	// Example: sdk-iphoneos/framework/ffprobe/libavformat.framework/libavformat
	BinPath string
	// Example: sdk-iphoneos/arm64/ffprobe/include/libavformat
	SourceHeadersDir string
	// Example: sdk-iphoneos/arm64/ffprobe/lib/libavformat.dylib
	// Could be multiple if fat.
	SourceDylibPaths []string
	// IsFat reports whether the library has multiple architectures.
	IsFat bool
}
