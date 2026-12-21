package xcbuild

import (
	"fmt"
	"os"
	"path/filepath"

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

	fwMap := make(map[string][]iFrameworkInfo)
	for _, sdk := range sdks {
		sdkDir := ku.GetSDKDir(buildTypeDir, sdk)
		archs := ku.SDKArchs[sdk]

		firstArchLibDir := ""
		for _, arch := range archs {
			archDir := ku.GetSDKArchDir(sdkDir, arch)
			targetDir := filepath.Join(archDir, target)
			distDir := ku.GetTargetDistDir(targetDir)
			distLibDir := goToLibDir(distDir, opt.LibSubDir)
			if firstArchLibDir == "" {
				firstArchLibDir = distLibDir
			}
		}

		if dylibInfoList == nil {
			fmt.Printf("Search for library names in %v\n", firstArchLibDir)
			dylibInfoList = getDylibsInfo(shell, firstArchLibDir, userLibs)
			fmt.Printf("Found library names: %v\n", dylibInfoList)
			if len(dylibInfoList) == 0 {
				fmt.Println("No library names found")
				os.Exit(1)
			}
		}

		frameworkCtx := &frameworkBuildContext{
			shell:        shell,
			options:      opt,
			xcCtx:        xcCtx,
			buildTypeDir: buildTypeDir,
			sdk:          sdk,
			sdkDir:       sdkDir,
			target:       target,
			archs:        archs,
		}
		for _, dylibInfo := range dylibInfoList {
			fwInfo := frameworkCtx.buildFramework(dylibInfo)
			fwMap[dylibInfo.Name] = append(fwMap[dylibInfo.Name], fwInfo)
		}
	}

	xcRootDir := ku.GetXCFrameworkDir(buildTypeDir)
	xcDir := filepath.Join(xcRootDir, platformStr, target)
	io2.CleanDir(xcDir)
	var xcList []string

	for _, dylibInfo := range dylibInfoList {
		xcLibDir := filepath.Join(xcDir, dylibInfo.Name+".xcframework")
		sdkFwList := fwMap[dylibInfo.Name]
		if len(sdkFwList) == 0 {
			shell.Quit("No SDK dylib found for library: " + dylibInfo.Name)
		}

		xcArgs := []string{"-create-xcframework"}
		for _, sdkFw := range sdkFwList {
			xcArgs = append(xcArgs, "-framework", sdkFw.Path)
		}
		xcArgs = append(xcArgs, "-output", xcLibDir)
		shell.Spawn(&j9.SpawnOpt{
			Name: "xcodebuild",
			Args: xcArgs,
		})
		xcList = append(xcList, xcLibDir)
	}

	if cliArgs.SignArg != "" {
		shell.Log(j9.LogLevelWarning, "Signing xcframeworks")
		for _, xc := range xcList {
			codeSign(shell, xc, cliArgs.SignArg, codeSignTypeXCFramework)
		}
	}

	shell.Log(j9.LogLevelInfo, "🚕 XC build completed")
}
