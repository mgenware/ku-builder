package xcbuild

import (
	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder"
)

// XCContext contains shared CLI and shell state for XCFramework builds.
type XCContext struct {
	// Contains parsed command-line arguments.
	CLIArgs *ku.CLIArgs
	// Provides process and shell operations.
	Tunnel *j9.Tunnel
	// Names the selected build target.
	Target string
}

// XCDylibContext contains a dynamic library build context and target SDK.
type XCDylibContext struct {
	// References the parent XCFramework build context.
	XCCtx *XCContext
	// Describes the dynamic library.
	Info *XCDylibInfo
	// Identifies the target SDK.
	SDK ku.SDKEnum
}

// XCBuildOptions configures an XCFramework build.
type XCBuildOptions struct {
	// Provides the fallback target if -target is not provided in CLI args.
	DefaultTarget string

	// Lists the allowed targets for CLI args.
	AllowedTargets []string
	// LibNames filters detected dylibs by name. If empty, all detected dylibs
	// are packaged.
	LibNames []string

	// Maps library names to header files or directories relative to the include directory.
	HeaderSearchMap map[string]string

	// GetDylibModuleMapContent returns module map content for a dynamic library.
	GetDylibModuleMapContent func(ctx *XCDylibContext) string

	// Searches this optional subdirectory under lib/ for dylibs.
	LibSubDir string

	// Searches this optional subdirectory under include/ for headers.
	IncludeSubDir string

	// Updates only dependency rpaths in the build directory by default.
	// Set to true to update all dependency rpaths outside /usr/bin.
	AggressiveDepRpathUpdates bool
}

// XCDylibInfo describes a dynamic library name and file name.
type XCDylibInfo struct {
	// Names the library or tool, such as libavformat or ffprobe.
	Name string
	// Names the dynamic library file, such as libavformat.61.7.100.dylib.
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
	SourceHeadersPath string
	// Example: sdk-iphoneos/arm64/ffprobe/lib/libavformat.dylib
	// Could be multiple if fat.
	SourceDylibPaths []string
	// IsFat reports whether the library has multiple architectures.
	IsFat bool
}
