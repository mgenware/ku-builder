package xcbuild

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder"
	"github.com/mgenware/ku-builder/io2"
)

type frameworkBuildContext struct {
	shell        *ku.Shell
	options      *XCBuildOptions
	xcCtx        *XCContext
	buildTypeDir string
	sdk          ku.SDKEnum
	sdkDir       string
	target       string
	archs        []ku.ArchEnum
}

func (ctx *frameworkBuildContext) buildFramework(dylibInfo XCDylibInfo) iFrameworkInfo {
	shell := ctx.shell
	opt := ctx.options
	sdk := ctx.sdk
	target := ctx.target
	archs := ctx.archs
	sdkFwDir := filepath.Join(ku.GetSDKFrameworkDir(ctx.sdkDir), target)

	// Use arm64 headers for the resulting dylib.
	arm64TargetDir := filepath.Join(ku.GetSDKArchDir(ctx.sdkDir, ku.ArchArm64), target)
	dylibCtx := &XCDylibContext{
		Info:  &dylibInfo,
		SDK:   sdk,
		XCCtx: ctx.xcCtx,
	}

	arm64DistDir := ku.GetTargetDistDir(arm64TargetDir)
	includeDir := filepath.Join(arm64DistDir, "include")
	if opt.IncludeSubDir != "" {
		includeDir = filepath.Join(includeDir, opt.IncludeSubDir)
	}

	mappedPath := opt.HeaderSearchMap[dylibInfo.Name]
	srcHeadersPath := headerPathForDylib(includeDir, dylibInfo.Name, mappedPath)
	fwModuleMapContent, isDir, err := moduleMapForHeaderPath(dylibInfo.Name, srcHeadersPath, mappedPath != "")
	if err != nil {
		shell.Quit(fmt.Sprintf("No headers found: %s (%v)", srcHeadersPath, err))
	}
	if opt.GetDylibModuleMapContent != nil {
		fwModuleMapContent = opt.GetDylibModuleMapContent(dylibCtx)
	}

	isMacos := sdk == ku.SDKMacos
	srcDylibFat := ku.FatSDKs[sdk]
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

	io2.CleanDir(fwPath)
	io2.Mkdirp(fwInfoPlistDir)
	io2.Mkdirp(fwHeadersDir)
	io2.Mkdirp(fwModulesDir)

	var archDylibPaths []string
	for _, arch := range archs {
		archDir := ku.GetSDKArchDir(ctx.sdkDir, arch)
		targetDir := filepath.Join(archDir, target)
		distDir := ku.GetTargetDistDir(targetDir)
		distLibDir := goToLibDir(distDir, opt.LibSubDir)
		archDylibPath := filepath.Join(distLibDir, dylibInfo.FileName)
		archDylibPaths = append(archDylibPaths, archDylibPath)
	}

	for _, archDylibPath := range archDylibPaths {
		shell.Spawn(&j9.SpawnOpt{
			Name: "install_name_tool",
			Args: []string{"-id", "@rpath/" + dylibInfo.Name + ".framework/" + dylibInfo.Name, archDylibPath},
		})

		updateDylibDepRpath(shell, archDylibPath, ctx.buildTypeDir, opt.AggressiveDepRpathUpdates)
		verifyNoLocalDepInDylib(shell, archDylibPath)
	}

	var lipoArgs []string
	lipoArgs = append(lipoArgs, "-create")
	lipoArgs = append(lipoArgs, archDylibPaths...)
	lipoArgs = append(lipoArgs, "-output", fwBinPath)
	shell.Spawn(&j9.SpawnOpt{
		Name: "lipo",
		Args: lipoArgs,
	})

	infoPlistContent := infoPlistForFw(dylibInfo.Name, "com.mgenware", isMacos)
	err = os.WriteFile(fwInfoPlistPath, []byte(infoPlistContent), 0644)
	if err != nil {
		shell.Quit(fmt.Sprintf("Error writing Info.plist at %s: %v", fwInfoPlistPath, err))
	}

	shell.Spawn(&j9.SpawnOpt{
		Name: "cp",
		Args: headerCopyArgs(srcHeadersPath, fwHeadersDir, isDir),
	})

	fmt.Printf("Creating modulemap for %s\n", dylibInfo.Name)
	fwModuleMapFile := filepath.Join(fwModulesDir, "module.modulemap")
	err = os.WriteFile(fwModuleMapFile, []byte(fwModuleMapContent), 0644)
	if err != nil {
		shell.Quit(fmt.Sprintf("Error writing module.modulemap at %s: %v", fwModuleMapFile, err))
	}

	if isMacos {
		shell.Spawn(&j9.SpawnOpt{
			Name: "ln",
			Args: []string{"-s", "A", filepath.Join(fwPath, "Versions/Current")},
		})
		symItems := []string{"Headers", "Resources", dylibInfo.Name, "Modules"}
		for _, symName := range symItems {
			shell.Spawn(&j9.SpawnOpt{
				Name:       "ln",
				Args:       []string{"-s", "Versions/Current/" + symName, filepath.Join(fwPath, symName)},
				WorkingDir: fwPath,
			})
		}
	}

	if shell.Args.SignArg != "" {
		signType := codeSignTypeIosFramework
		if isMacos {
			signType = codeSignTypeMacFramework
		}
		codeSign(shell, fwBinPath, shell.Args.SignArg, signType)
	}

	return iFrameworkInfo{
		LibInfo:           dylibInfo,
		Path:              fwPath,
		BinPath:           fwBinPath,
		SourceHeadersPath: srcHeadersPath,
		SourceDylibPaths:  archDylibPaths,
		IsFat:             srcDylibFat,
	}
}

func headerPathForDylib(includeDir, dylibName, headerPath string) string {
	if headerPath != "" {
		return filepath.Join(includeDir, headerPath)
	}
	return filepath.Join(includeDir, trimLibPrefix(dylibName))
}

func headerCopyArgs(src, dest string, isDir bool) []string {
	if isDir {
		return []string{"-R", src + string(filepath.Separator) + ".", dest}
	}
	return []string{"-RL", src, dest}
}
