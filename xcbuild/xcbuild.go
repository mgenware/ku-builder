package xcbuild

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder"
	"github.com/mgenware/ku-builder/io2"
)

// Build creates XCFramework and framework outputs from a build configuration.
func Build(opt *XCBuildOptions) {
	if opt == nil {
		fmt.Println("No options provided")
		os.Exit(1)
	}

	cliOpt := &ku.CLIOptions{
		DefaultTarget:   opt.DefaultTarget,
		AllowedTargets:  opt.AllowedTargets,
		DefaultPlatform: ku.PlatformDarwin,
	}

	cliArgs := ku.ParseCLIArgs(cliOpt)
	shell := ku.NewShell(ku.CreateDefaultTunnel(), cliArgs)
	buildTypeDir := ku.GetBuildTypeDir(cliArgs.DebugBuild)
	target := cliArgs.Target

	xcCtx := &XCContext{
		CLIArgs: cliArgs,
		Tunnel:  shell.Tunnel,
		Target:  target,
	}

	var userLibs map[string]bool
	if len(opt.LibNames) > 0 {
		userLibs = make(map[string]bool)
		for _, lib := range opt.LibNames {
			userLibs[lib] = true
		}
	}

	// Target lib names with modulemap (NOTE: key is target lib names).
	moduleMapTargetLibNames := make(map[string]bool)
	if opt.GetModuleMapTargets != nil {
		moduleMapTargets := opt.GetModuleMapTargets(xcCtx)
		for _, target := range moduleMapTargets {
			moduleMapTargetLibNames[ku.GetTargetLibName(target)] = true
		}
	}

	// List of dylib info including ffapp.
	// Initialized in the first SDK loop.
	var dylibInfoList []XCDylibInfo
	sdks := cliArgs.SDKs
	if sdks == nil {
		sdks = ku.PlatformSDKs[ku.PlatformDarwin]
	}
	platformStr := string(cliArgs.PlatformArg)
	if len(sdks) == 1 {
		switch sdks[0] {
		case ku.SDKMacos:
			platformStr = string(ku.PlatformMacos)
		case ku.SDKIos, ku.SDKIosSimulator:
			platformStr = string(ku.PlatformIos)
		}
	}
	if platformStr == "" {
		platformStr = "darwin"
	}

	// K: library name
	// V: framework info
	// Example:
	// K: libavformat
	// V: [
	// 	iphoneos/framework/ffprobe/libavformat.framework,
	// 	iphonesimulator/framework/ffprobe/libavformat.framework
	// ]
	fwMap := make(map[string][]iFrameworkInfo)

	for _, sdk := range sdks {
		sdkDir := ku.GetSDKDir(buildTypeDir, sdk)
		archs := ku.SDKArchs[sdk]
		sdkFwDir := filepath.Join(ku.GetSDKFrameworkDir(sdkDir), target)

		// Get the first arch lib dir to get dylib info.
		firstArchLibDir := ""
		for _, arch := range archs {
			archDir := ku.GetSDKArchDir(sdkDir, arch)
			targetDir := filepath.Join(archDir, target)
			distDir := ku.GetTargetDistDir(targetDir)
			distLibDir := goToLibDir(distDir, opt.LibSubDir)
			if firstArchLibDir == "" {
				firstArchLibDir = distLibDir
			}
		} // end of for archs

		if dylibInfoList == nil {
			fmt.Printf("Search for library names in %v\n", firstArchLibDir)
			dylibInfoList = getDylibsInfo(shell, firstArchLibDir, userLibs)
			fmt.Printf("Found library names: %v\n", dylibInfoList)

			if len(dylibInfoList) == 0 {
				fmt.Println("No library names found")
				os.Exit(1)
			}
		}

		hasLibModulemapSet := false
		// Used to get headers for the resulting dylib.
		arm64TargetDir := filepath.Join(ku.GetSDKArchDir(sdkDir, ku.ArchArm64), target)

		// Create frameworks.
		for _, dylibInfo := range dylibInfoList {
			// https://developer.apple.com/documentation/bundleresources/placing-content-in-a-bundle
			// iOS and macOS has different framework structures.
			// Use arm64 headers for the resulting dylib.
			dylibCtx := &XCDylibContext{
				Info:  &dylibInfo,
				SDK:   sdk,
				XCCtx: xcCtx,
			}

			arm64DistDir := ku.GetTargetDistDir(arm64TargetDir)
			srcDylibHeadersDir := filepath.Join(arm64DistDir, "include")
			if opt.IncludeSubDir != "" {
				srcDylibHeadersDir = filepath.Join(srcDylibHeadersDir, opt.IncludeSubDir)
			}

			// Check if `../include/${libabc}` exists.
			headersWithDylibName := filepath.Join(srcDylibHeadersDir, dylibInfo.Name)
			dylibNameWithoutLibPrefix := trimLibPrefix(dylibInfo.Name)
			// Check if `../include/${abc}` exists.
			headersWithDylibNameWithoutLibPrefix := filepath.Join(srcDylibHeadersDir, dylibNameWithoutLibPrefix)
			if opt.LibHeaderPathMap != nil && opt.LibHeaderPathMap[dylibInfo.Name] != "" {
				srcDylibHeadersDir = filepath.Join(srcDylibHeadersDir, opt.LibHeaderPathMap[dylibInfo.Name])
			} else if io2.DirectoryExists(headersWithDylibName) {
				srcDylibHeadersDir = headersWithDylibName
			} else if io2.DirectoryExists(headersWithDylibNameWithoutLibPrefix) {
				srcDylibHeadersDir = headersWithDylibNameWithoutLibPrefix
			} else if !io2.DirectoryExists(srcDylibHeadersDir) {
				fmt.Printf("Headers dir not found: %s\n", srcDylibHeadersDir)
				os.Exit(1)
			}
			isMacos := sdk == ku.SDKMacos
			srcDylibFat := ku.FatSDKs[sdk]
			hasModuleMap := moduleMapTargetLibNames[dylibInfo.Name]

			fwPath := filepath.Join(sdkFwDir, dylibInfo.Name+".framework")
			var fwContentDir string
			if isMacos {
				fwContentDir = filepath.Join(fwPath, "Versions/A")
			} else {
				fwContentDir = fwPath
			}

			var fwInfoPlistDir string
			if isMacos {
				fwInfoPlistDir = filepath.Join(fwContentDir, "Resources")
			} else {
				fwInfoPlistDir = fwContentDir
			}

			fwBinPath := filepath.Join(fwContentDir, dylibInfo.Name)
			fwInfoPlistPath := filepath.Join(fwInfoPlistDir, "Info.plist")
			fwHeadersDir := filepath.Join(fwContentDir, "Headers")
			fwModulesDir := filepath.Join(fwContentDir, "Modules")

			// Clean the framework dir first.
			io2.CleanDir(fwPath)
			io2.Mkdirp(fwInfoPlistDir)
			io2.Mkdirp(fwHeadersDir)
			io2.Mkdirp(fwModulesDir)

			// Loop each arch and create a list of dylib paths.
			var archDylibPaths []string
			for _, arch := range archs {
				archDir := ku.GetSDKArchDir(sdkDir, arch)
				targetDir := filepath.Join(archDir, target)
				distDir := ku.GetTargetDistDir(targetDir)
				distLibDir := goToLibDir(distDir, opt.LibSubDir)
				archDylibPath := filepath.Join(distLibDir, dylibInfo.FileName)
				archDylibPaths = append(archDylibPaths, archDylibPath)
			}

			// Set dylib rpath before lipo.
			for _, archDylibPath := range archDylibPaths {
				// Set dylib rpath.
				shell.Spawn(&j9.SpawnOpt{
					Name: "install_name_tool",
					Args: []string{"-id", "@rpath/" + dylibInfo.Name + ".framework/" + dylibInfo.Name, archDylibPath},
				})

				// Set rpath of dependencies.
				updateDylibDepRpath(shell, archDylibPath, buildTypeDir, opt.AggressiveDepRpathUpdates)
				// Verify no local dependencies.
				verifyNoLocalDepInDylib(shell, archDylibPath)
			}

			// lipo
			var lipoArgs []string
			lipoArgs = append(lipoArgs, "-create")
			// If `archDylibPaths` has multiple items, lipo also creates a fat binary.
			lipoArgs = append(lipoArgs, archDylibPaths...)
			lipoArgs = append(lipoArgs, "-output")
			lipoArgs = append(lipoArgs, fwBinPath)
			shell.Spawn(&j9.SpawnOpt{
				Name: "lipo",
				Args: lipoArgs},
			)

			// Add Info.plist
			infoPlistContent := infoPlistForFw(dylibInfo.Name, "com.mgenware", isMacos)
			err := os.WriteFile(fwInfoPlistPath, []byte(infoPlistContent), 0644)
			if err != nil {
				shell.Quit(fmt.Sprintf("Error writing Info.plist at %s: %v", fwInfoPlistPath, err))
			}

			// Headers
			shell.Shell("cp -R " + filepath.Join(srcDylibHeadersDir, "*") + " " + fwHeadersDir)

			// Modulemap for [target].framework.
			if hasModuleMap {
				fmt.Printf("Creating modulemap for %s\n", dylibInfo.Name)
				fwModuleMapFile := filepath.Join(fwModulesDir, "module.modulemap")

				var fwModuleMapContent string
				if opt.GetDylibModuleMapContent != nil {
					fwModuleMapContent = opt.GetDylibModuleMapContent(dylibCtx)
				} else {
					fwModuleMapContent = moduleMapForFw(dylibInfo.Name)
				}
				err = os.WriteFile(fwModuleMapFile, []byte(fwModuleMapContent), 0644)
				if err != nil {
					shell.Quit(fmt.Sprintf("Error writing module.modulemap at %s: %v", fwModuleMapFile, err))
				}
				hasLibModulemapSet = true
			}

			// Set up symlinks for macOS framework.
			if isMacos {
				// Create Versions/Current symlink first.
				// Other symlinks depend on this.
				shell.Spawn(&j9.SpawnOpt{
					Name: "ln",
					Args: []string{"-s", "A", filepath.Join(fwPath, "Versions/Current")},
				})
				symItems := []string{"Headers", "Resources", dylibInfo.Name}
				if hasModuleMap {
					symItems = append(symItems, "Modules")
				}
				for _, symName := range symItems {
					shell.Spawn(&j9.SpawnOpt{
						Name:       "ln",
						Args:       []string{"-s", "Versions/Current/" + symName, filepath.Join(fwPath, symName)},
						WorkingDir: fwPath,
					})
				}
			}

			// Sign the framework.
			if cliArgs.SignArg != "" {
				signType := codeSignTypeIosFramework
				if isMacos {
					signType = codeSignTypeMacFramework
				}
				codeSign(shell, fwBinPath, cliArgs.SignArg, signType)
			}

			// Save the dylib path.
			fwInfo := iFrameworkInfo{
				LibInfo:          dylibInfo,
				Path:             fwPath,
				BinPath:          fwBinPath,
				SourceHeadersDir: srcDylibHeadersDir,
				SourceDylibPaths: archDylibPaths,
				IsFat:            srcDylibFat,
			}

			fwMap[dylibInfo.Name] = append(fwMap[dylibInfo.Name], fwInfo)
		} // end of creating frameworks from `dylibInfoList`.
		if !hasLibModulemapSet {
			shell.Quit(fmt.Sprintf("No modulemap set for target %s, `moduleMapSet`: %v, `dylibInfoList`: %v", target, moduleMapTargetLibNames, dylibInfoList))
		}
	} // end of `for sdks`.

	xcRootDir := ku.GetXCFrameworkDir(buildTypeDir)
	xcDir := filepath.Join(xcRootDir, platformStr, target)
	io2.CleanDir(xcDir)
	var xcList []string

	// Create xcframeworks.
	for _, dylibInfo := range dylibInfoList {
		xcLibDir := filepath.Join(xcDir, dylibInfo.Name+".xcframework")

		var xcArgs []string
		sdkFwList := fwMap[dylibInfo.Name]
		if len(sdkFwList) == 0 {
			shell.Quit("No SDK dylib found for library: " + dylibInfo.Name)
		}

		xcArgs = append(xcArgs, "-create-xcframework")
		for _, sdkFw := range sdkFwList {
			xcArgs = append(xcArgs, "-framework", sdkFw.Path)
		}
		xcArgs = append(xcArgs, "-output")
		xcArgs = append(xcArgs, xcLibDir)
		shell.Spawn(&j9.SpawnOpt{
			Name: "xcodebuild",
			Args: xcArgs},
		)
		xcList = append(xcList, xcLibDir)
	}

	// Signing.
	if cliArgs.SignArg != "" {
		shell.Log(j9.LogLevelWarning, "Signing xcframeworks")
		for _, xc := range xcList {
			codeSign(shell, xc, cliArgs.SignArg, codeSignTypeXCFramework)
		}
	}

	shell.Log(j9.LogLevelInfo, "🚕 XC build completed")
}

// CodeSignType identifies the signing layout for an XCFramework product.
type CodeSignType string

const (
	codeSignTypeXCFramework  CodeSignType = "xcframework"
	codeSignTypeIosFramework CodeSignType = "ios_framework"
	codeSignTypeMacFramework CodeSignType = "mac_framework"
)

func codeSign(shell *ku.Shell, path string, signIdentity string, signType CodeSignType) {
	cliArgs := shell.Args
	args := []string{"--force", "--timestamp", "-s", signIdentity}
	if signType == codeSignTypeMacFramework && cliArgs.HardenedRuntime {
		args = append(args, "--options", "runtime")
	}
	args = append(args, path)
	shell.Spawn(&j9.SpawnOpt{
		Name: "codesign",
		Args: args,
	})
	verifyCodeSign(shell, path)
}

func verifyCodeSign(shell *ku.Shell, path string) {
	output := shell.Shell("codesign -dvvv \"" + path + "\"")
	if !strings.Contains(output, "Authority") {
		shell.Quit("Code signing verification failed for: " + path)
	}
}

func getDylibsInfo(shell *ku.Shell, libDir string, userLibs map[string]bool) []XCDylibInfo {
	var builtLibs []XCDylibInfo

	if !io2.DirectoryExists(libDir) {
		shell.Quit("lib dir not found: " + libDir)
	}

	files, err := os.ReadDir(libDir)
	if err != nil {
		shell.Quit(fmt.Sprintf("failed to read dir: %v in `getDylibInfo`", err))
	}
	for _, file := range files {
		fileName := file.Name()
		// Skip symbolic links.
		if file.IsDir() || file.Type()&fs.ModeSymlink != 0 {
			continue
		}
		// Skip non dylib files.
		if !strings.HasSuffix(fileName, ".dylib") {
			continue
		}

		libName := strings.Split(fileName, ".")[0]

		if userLibs == nil || userLibs[libName] {
			builtLib := XCDylibInfo{
				Name:     libName,
				FileName: fileName,
			}
			builtLibs = append(builtLibs, builtLib)
		}

	}
	return builtLibs
}

func infoPlistForFw(libName, org string, isMacos bool) string {
	var tail string
	// For minimum system version, macOS uses `LSMinimumSystemVersion`, while iOS uses `MinimumOSVersion`.
	if isMacos {
		tail += `		<key>LSMinimumSystemVersion</key>
		<string>` + ku.MinMacosVersion + `</string>`
	} else {
		tail += `		<key>MinimumOSVersion</key>
		<string>` + ku.MinIosVersion + `</string>`
	}

	var supportedPlatform string
	if isMacos {
		supportedPlatform = "MacOSX"
	} else {
		supportedPlatform = "iPhoneOS"
	}

	tail += `		<key>CFBundleSupportedPlatforms</key>
		<array>
				<string>` + supportedPlatform + `</string>
		</array>`

	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
  <dict>
		<key>CFBundleExecutable</key>
		<string>` + libName + `</string>
    <key>CFBundleIdentifier</key>
    <string>` + org + "." + libName + `</string>
    <key>CFBundleName</key>
    <string>` + libName + `</string>
		<key>CFBundleInfoDictionaryVersion</key>
  	<string>6.0</string>
    <key>CFBundleVersion</key>
    <string>1.0.0</string>
    <key>CFBundleShortVersionString</key>
    <string>1.0.0</string>
		<key>CFBundlePackageType</key>
  	<string>FMWK</string>
` + tail + `
  </dict>
</plist>`
}

func moduleMapForFw(libName string) string {
	return `framework module ` + libName + ` {
	header "` + libName + `.h"

	export *
}`
}

func verifyNoLocalDepInDylib(shell *ku.Shell, dylibPath string) {
	output := shell.Shell("otool -L \"" + dylibPath + "\"")
	if strings.Contains(output, "  /Users/") {
		shell.Quit("Local dependency found in dylib: " + dylibPath + "\n" + output)
	}
}

func updateDylibDepRpath(shell *ku.Shell, dylibPath string, buildDir string, aggressiveDepRpathUpdates bool) {
	output := shell.Shell("otool -L \"" + dylibPath + "\"")
	output = strings.TrimSpace(output)
	lines := strings.Split(output, "\n")
	// Skip the first line, which is the dylib path.
	lines = lines[1:]

	// Replace dylib dependency paths into dep names with rpath.
	// Example: <build>/sdk-macosx/arm64/ffprobe/lib/libswresample.5.dylib
	var depPaths []string
	// Example: libswresample
	var replaceNames []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if aggressiveDepRpathUpdates {
			// Aggressive dep rpath updates.
			// Only deps in system paths are ignored.
			if strings.HasPrefix(line, "/usr/lib/") || strings.HasPrefix(line, "/System/Library/") {
				continue
			}
		} else {
			// Default dep rpath updates.
			// Deps that are not in build dir are ignored.
			if !strings.HasPrefix(line, buildDir) {
				continue
			}
		}
		// Example: <build>/sdk-macosx/arm64/ffprobe/lib/libswresample.5.dylib (compatibility version 5.0.0, current version 5.3.100)
		parenthesesIndex := strings.Index(line, "(")
		var resultLine string
		if parenthesesIndex == -1 {
			resultLine = line
		} else {
			resultLine = strings.TrimSpace(line[:parenthesesIndex])
		}
		depPaths = append(depPaths, resultLine)

		// Extract the dylib name without version and extension.
		fileName := filepath.Base(resultLine)
		fileName = strings.Split(fileName, ".")[0]
		replaceNames = append(replaceNames, fileName)
	}

	// Set dep rpath.
	if len(depPaths) > 0 {
		var args []string
		for i := 0; i < len(depPaths); i++ {
			args = append(args, "-change", depPaths[i], "@rpath/"+replaceNames[i]+".framework/"+replaceNames[i])
		}
		args = append(args, dylibPath)
		shell.Spawn(&j9.SpawnOpt{
			Name: "install_name_tool",
			Args: args,
		})
	}
}

func trimLibPrefix(s string) string {
	if strings.HasPrefix(s, "lib") {
		return s[3:]
	}
	return s
}

func goToLibDir(parent string, libSubDir string) string {
	libDir := filepath.Join(parent, "lib")
	if libSubDir != "" {
		libDir = filepath.Join(libDir, libSubDir)
	}
	return libDir
}
