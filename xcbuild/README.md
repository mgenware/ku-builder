# xcbuild

`github.com/mgenware/ku-builder/xcbuild` packages already-built Apple dynamic
libraries and their headers into `.framework` bundles and `.xcframework`
products. It does not compile libraries or create the input `dist` directories;
build and install the libraries first using ku-builder (see the
[main README](../README.md)).

Run the packaging program from the same working directory used for the builds,
because ku-builder's build paths are relative to the process's working
directory.

## Requirements

- macOS with Xcode and the Apple command-line tools: `xcodebuild`, `lipo`,
  `otool`, and `install_name_tool`. `codesign` and `ln` are used as applicable.
- Existing dynamic library (`.dylib`) builds and headers in each selected SDK's
  `dist` directory.
- This package is for Apple SDKs: macOS, iOS device, and iOS Simulator. Do not
  use the Android SDK with `Build`.

## Basic usage

Call `xcbuild.Build` once from a small Go program. At least one of
`DefaultTarget` or `AllowedTargets` must be set. If `AllowedTargets` is empty,
the default target is the only allowed target. To let `-target` select among
multiple targets, list them in `AllowedTargets`.

```go
package main

import "github.com/mgenware/ku-builder/xcbuild"

func main() {
    xcbuild.Build(&xcbuild.XCBuildOptions{
        DefaultTarget: "libexample",
    })
}
```

See the [libpng XCBuild example](../example/libpng/xcbuild/main.go) for a
complete, runnable configuration. Run it with the same target name used when
building the input libraries.

## Options

`XCBuildOptions` configures target selection, library filtering, headers, and
module maps:

| Field | Behavior |
| ----- | -------- |
| `DefaultTarget` | Fallback target passed to ku-builder's CLI parser. Required if `-target` is not supplied. |
| `AllowedTargets` | Optional allow-list for `-target`. If empty, only `DefaultTarget` is allowed. |
| `LibNames` | Optional filter for dylibs to package. Names match the dylib name derived from the filename, usually including `lib` (for example, `libexample`). If empty, all detected dylibs are packaged. |
| `LibSubDir` | Optional subdirectory beneath each `dist/lib` where input dylibs are found. |
| `IncludeSubDir` | Optional subdirectory beneath each `dist/include` used as the starting point for header lookup. |
| `HeaderSearchMap` | Maps an exact dylib name (for example, `libexample`) to a header file or directory, relative to `dist/include` plus `IncludeSubDir`. |
| `GetDylibModuleMapContent` | Optional callback to supply module-map text for each dylib and SDK. If omitted, a map is generated automatically from the default header lookup described below. |
| `AggressiveDepRpathUpdates` | By default, only dependencies whose paths are under the current build-type directory are rewritten. When true, dependencies outside `/usr/lib` and `/System/Library` are rewritten too. |

`GetDylibModuleMapContent` receives the dylib name and SDK in an
`XCDylibContext`. When supplied, its content replaces the automatically
generated module map.

## CLI and selected SDKs

`Build` parses ku-builder's standard build-program flags. The default platform
is `darwin`, which selects macOS, iOS device, and iOS Simulator SDKs. You can
select a narrower set with:

```bash
go run <packaging-program> -platform macos
go run <packaging-program> -platform ios
go run <packaging-program> -sdk iphonesimulator
go run <packaging-program> -platform darwin -arch arm64
go run <packaging-program> -target libexample -sign "<signing identity>"
```

`-platform` accepts `macos`, `ios`, or `darwin` (and the standard shorthand
aliases); `-sdk` selects one SDK. `-arch` selects an architecture supported by
every selected SDK; otherwise all supported architectures are used. The Apple
architectures are macOS `arm64` and `x86_64`, and `arm64` for iOS device and
Simulator. `-debug`/`-d` uses debug build outputs; release is the default.
Run the program with its working directory set to the build root containing
the input `build/` tree. If `-target` selects a value other than the default,
that value must be in `AllowedTargets`.

`-sign` signs generated frameworks and XCFrameworks. `-hardened` enables the
hardened runtime for macOS framework signing. Other common parser flags such as
`-action`, `-dylib`, and `-clean` do not change the packaging procedure in
`Build`.

## Input layout and library discovery

For each selected SDK, `Build` looks in the first selected architecture's
target distribution directory for dylibs:

```text
build/{release|debug}/sdk-<sdk>/<arch>/<target>/dist/
  lib/<LibSubDir>/<library>.dylib
  include/<IncludeSubDir>/...
```

Only regular, non-symlink files ending in `.dylib` are discovered. The library
name is the filename before its first dot (for example,
`libexample.2.dylib` becomes `libexample`). `LibNames`, when set, filters by
that name. A missing `dist/lib` directory or no matching dylibs stops the
build.

The same dylib names must be available in the selected architecture directories
for every SDK being packaged. The framework binary is assembled from those
architecture-specific dylibs with `lipo`.

## Header selection, copying, and module maps

Headers are taken from the **arm64** target's `dist/include` directory for each
SDK. After applying `IncludeSubDir`, a dylib named `libexample` searches only
`include/example/` by default (the `lib` prefix is removed). All files in that
directory are listed recursively as `header` entries and copied recursively
into the framework's `Headers/` directory. Files are listed as paths relative
to their source header directory, so nested headers retain their subdirectory
paths in the module map.

If that directory is missing or contains no files, packaging stops with a
`No headers found` error. There is no fallback to `include/libexample/`,
`include/libexample.h`, or the whole `include/` directory.
`HeaderSearchMap["libexample"]` explicitly overrides the search path. A mapped
directory is recursively listed and its contents are copied into `Headers/`;
a mapped file is copied into `Headers/` using its filename and listed as the
sole header in the default module map. A missing or empty mapped source also
stops packaging with an error.

Every detected dylib gets a `Modules/module.modulemap`. The default map names
the framework module after the dylib and contains one `header` declaration for
each discovered file, followed by `export *`. To use a different module name,
header list, or module-map structure, provide `GetDylibModuleMapContent`; its
returned text is used as-is. The callback overrides the module-map contents,
but the header source must still be found and contain files to copy into the
framework.

## Framework and XCFramework outputs

For each SDK, a framework is written under:

```text
build/{release|debug}/sdk-<sdk>/framework/<target>/<library>.framework/
```

iOS frameworks use a flat layout. macOS frameworks use a versioned
`Versions/A` layout with `Current`, `Headers`, `Resources`, and binary symlinks.
Each framework gets a generated `Info.plist`.

For each dylib, `xcodebuild -create-xcframework` combines the selected SDK
frameworks into:

```text
build/{release|debug}/xcframework/<platform>/<target>/<library>.xcframework/
```

With one SDK selected, the output platform name is `macos` for `macosx` and
`ios` for either iOS SDK. With multiple SDKs, it follows the selected platform
(`darwin` by default).

## Dependency paths and signing

Before creating frameworks, `Build` updates each input dylib's install name to
its framework `@rpath` location and rewrites eligible dependency paths to
framework `@rpath` locations. By default, only paths under the current
`build/{release|debug}` directory are rewritten; aggressive mode rewrites
non-system dependencies as well. The dylibs under `dist/lib` are modified in
place. Packaging then checks that no `/Users/...` dependency remains.

If `-sign` is provided, the generated frameworks are signed before XCFramework
creation, and the resulting XCFrameworks are signed afterward. For macOS
frameworks, `-hardened` adds the hardened-runtime signing option.
