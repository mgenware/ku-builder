package ku

import (
	"fmt"
	"path/filepath"

	"github.com/mgenware/ku-builder/io2"
)

// Builder provides build-system operations for a repository and build environment.
type Builder struct {
	// Repo describes the source repository.
	Repo *RepoInfo
	// BuildEnv contains resolved paths and target configuration.
	BuildEnv *BuildEnv

	// LibType identifies the library type being built.
	LibType LibType

	// For convenience.
	Shell *Shell
	// OS contains platform and toolchain operations.
	OS *OSEnv
	// CLIArgs contains the resolved command-line arguments.
	CLIArgs *CLIArgs

	repoRootDir string
	// Could be empty for non-CMake or non-Meson projects.
	buildDir string
	// Selected by the project's most recent Init.
	distBuild bool
}

// NewBuilder creates a Builder for a repository and build environment.
func NewBuilder(repo *RepoInfo, buildEnv *BuildEnv, libType LibType) *Builder {
	return &Builder{
		Repo:        repo,
		BuildEnv:    buildEnv,
		LibType:     libType,
		Shell:       buildEnv.Shell,
		OS:          buildEnv.OSEnv,
		CLIArgs:     buildEnv.Shell.Args,
		repoRootDir: generateRepoRootDir(repo),
	}
}

func (bp *Builder) setDistBuild(distBuild bool) error {
	if distBuild && (bp.BuildEnv.DistDir == "" || bp.BuildEnv.DistLibDir == "" || bp.BuildEnv.DistIncludeDir == "") {
		return fmt.Errorf("DistBuild requires dist, include, and lib paths")
	}
	bp.distBuild = distBuild
	return nil
}

func (bp *Builder) prepareInstall() {
	if bp.distBuild {
		io2.Mkdirp(bp.BuildEnv.DistIncludeDir)
		io2.Mkdirp(bp.BuildEnv.DistLibDir)
	}
}

func (bp *Builder) installPrefix() string {
	if bp.distBuild {
		return bp.BuildEnv.DistDir
	}
	return bp.BuildEnv.OutDir
}

// VerifyFile checks the library selected by the builder's dist mode and verification options.
func (bp *Builder) VerifyFile(outFile string, opt *VerifyFileOptions) {
	if outFile == "" {
		return
	}
	if !SupportedLibTypes[bp.LibType] {
		bp.Shell.Quit(fmt.Sprintf("Invalid libType: %v, valid types: %v", bp.LibType, SupportedLibTypes))
		return
	}
	if opt == nil {
		opt = &VerifyFileOptions{}
	}

	libType := bp.LibType
	if opt.Dylib {
		libType = LibTypeDynamic
	}
	filePath := bp.getVerifyFilePath(outFile, libType)
	e := bp.OS
	e.VerifyFileArch(libType, filePath)
	if !opt.SkipDarwinSDKVerCheck && e.IsDarwinPlatform() && libType == LibTypeStatic {
		minSDKVer := opt.DarwinSDKVer
		if minSDKVer == "" {
			minSDKVer = e.MinDarwinSDKVer()
		}
		e.VerifyDarwinStaticLibSDK(filePath, minSDKVer, e.SDK)
	}
}

func (bp *Builder) getVerifyFilePath(outFile string, libType LibType) string {
	libDir := bp.BuildEnv.OutLibDir
	if bp.distBuild {
		libDir = bp.BuildEnv.DistLibDir
	}
	return filepath.Join(libDir, outFile+bp.OS.LibTypeExt(libType))
}

// GetKuBuiltinEnv returns ku-builder environment variables for a build or setup phase.
func (bp *Builder) GetKuBuiltinEnv(setup bool) []string {
	be := bp.BuildEnv
	e := be.OSEnv

	libTypeExt := e.LibTypeExt(bp.LibType)
	targetLibFileName := be.TargetLibName + libTypeExt
	pkgConfigLibDir := filepath.Join(be.OutDir, "lib", "pkgconfig")

	env := []string{
		"KU_SDK=" + string(e.SDK),
		"KU_ARCH=" + string(e.Arch),
		"KU_ARCH_DIR=" + be.ArchDir,
		"KU_TARGET=" + be.Target,
		"KU_TARGET_LIB_NAME=" + be.TargetLibName,
		"KU_TARGET_DIR=" + be.TargetDir,
		"KU_OUT_DIR=" + be.OutDir,
		"KU_OUT_INCLUDE_DIR=" + be.OutIncludeDir,
		"KU_OUT_LIB_DIR=" + be.OutLibDir,
		"KU_LIB_TYPE=" + bp.LibType.String(),
		"KU_LIB_TYPE_EXT=" + libTypeExt,
		"KU_TARGET_LIB_FILENAME=" + targetLibFileName,
	}
	if be.DistDir != "" {
		env = append(env,
			"KU_DIST_DIR="+be.DistDir,
			"KU_DIST_INCLUDE_DIR="+be.DistIncludeDir,
			"KU_DIST_LIB_DIR="+be.DistLibDir,
		)
	}

	if setup {
		env = append(env,
			"PKG_CONFIG="+bp.OS.GetPkgConfigPath(),
			// Force pkg-config to only look in our output directory for .pc files. This is needed to prevent pkg-config from auto-detecting libraries from the host system.
			"PKG_CONFIG_LIBDIR="+pkgConfigLibDir,
		)
	}

	return env
}

// GetCoreSetupEnv returns build-system-independent setup environment variables.
func (bp *Builder) GetCoreSetupEnv() []string {
	be := bp.BuildEnv
	e := be.OSEnv
	env := []string{}

	if e.IsAndroidPlatform() {
		ndk := e.GetNDKPath()
		abi := GetABI(e.Arch)
		env = append(env,
			"ANDROID_NDK="+ndk,
			"ANDROID_ABI="+abi,
			"ANDROID_PLATFORM=android-"+MinAndroidAPI,
			"ANDROID_NATIVE_API_LEVEL=android-"+MinAndroidAPI,
		)
	}
	return env
}

// NotNullOrQuit exits through the shell when a required value is nil.
func (bp *Builder) NotNullOrQuit(v interface{}, name string) {
	if v == nil {
		bp.BuildEnv.Shell.Quit(fmt.Sprintf("%s should not be nil", name))
	}
}

func (bp *Builder) createBuildDir(repoName string, cleanBuild bool) {
	buildEnv := bp.BuildEnv
	buildDir := filepath.Join(buildEnv.TmpBuildDir, repoName)
	if buildEnv.Shell.Args.CleanBuild || cleanBuild {
		io2.CleanDir(buildDir)
	} else {
		io2.Mkdirp(buildDir)
	}
	bp.buildDir = buildDir
}

func (bp *Builder) mustGetBuildDir(cleanBuild bool) string {
	if bp.buildDir == "" {
		bp.createBuildDir(bp.Repo.Name, cleanBuild)
	}
	return bp.buildDir
}

// GetBuildDir returns the current build directory, if one has been selected.
func (bp *Builder) GetBuildDir() string {
	return bp.buildDir
}

func generateRepoRootDir(repo *RepoInfo) string {
	if repo.LocalRepoDir != "" {
		return repo.LocalRepoDir
	}
	var ver string
	if repo.Tag != "" {
		ver = repo.Tag
	} else if repo.Commit != "" {
		ver = repo.Commit
	} else if repo.UrlArchiveName != "" {
		ver = repo.UrlArchiveName
	} else if repo.Branch != "" {
		ver = repo.Branch
	} else {
		ver = "_latest_"
	}
	return filepath.Join(GlobalRepoDir, string(repo.Name), ver)
}
