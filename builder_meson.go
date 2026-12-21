package ku

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder/io2"
)

// GetMesonSetupArgsOptions controls Meson setup argument generation.
type GetMesonSetupArgsOptions struct {
	// If true, run `meson configure` instead of `meson setup`.
	Configure bool
	// CleanBuild clears the Meson build directory before setup.
	CleanBuild bool
}

// GetMesonSetupArgs returns the default Meson setup arguments.
func (bp *Builder) GetMesonSetupArgs() []string {
	return bp.GetMesonSetupArgsWithOptions(nil)
}

// GetMesonSetupArgsWithOptions returns Meson setup arguments with custom options.
func (bp *Builder) GetMesonSetupArgsWithOptions(opt *GetMesonSetupArgsOptions) []string {
	if opt == nil {
		opt = &GetMesonSetupArgsOptions{}
	}

	rootAction := "setup"
	if opt.Configure {
		rootAction = "configure"
	}
	args := []string{rootAction}
	cliArgs := bp.CLIArgs
	buildEnv := bp.BuildEnv
	libType := bp.LibType

	if cliArgs.CleanBuild || opt.CleanBuild {
		args = append(args, "--wipe")
	}
	var buildType string
	if cliArgs.DebugBuild {
		buildType = "debug"
		args = append(args, "--debug")
	} else {
		buildType = "release"
	}
	args = append(args, "--buildtype="+buildType)

	var libTypeArg string
	if libType == LibTypeStatic {
		libTypeArg = "static"
	} else {
		libTypeArg = "shared"
	}
	args = append(args, "--default-library="+libTypeArg)

	args = append(args, "--prefix="+bp.installPrefix())
	args = append(args, "--cmake-prefix-path="+buildEnv.OutDir)

	crossFilePath, err := bp.writeCrossFile()
	if err != nil {
		bp.Shell.Quit(fmt.Sprintf("Failed to create crossfile: %v", err))
		return nil
	}
	if !opt.Configure {
		args = append(args, "--cross-file="+crossFilePath)
	}

	// Append the build dir as the last argument.
	args = append(args, bp.mustGetBuildDir(opt.CleanBuild))
	return args
}

// RunMesonSetupOptions configures Meson setup.
type RunMesonSetupOptions struct {
	// Args contains Meson command-line arguments.
	Args []string
	// Env contains environment variables for the Meson process.
	Env []string
}

// RunMesonSetup runs Meson setup or configure.
func (bp *Builder) RunMesonSetup(opt *RunMesonSetupOptions) {
	bp.NotNullOrQuit(opt, "opt")

	// Note: `opt.Env` should come at last to allow overriding builtin env if needed.
	env := append(bp.GetCoreSetupEnv(), bp.GetKuBuiltinEnv(true)...)
	env = append(env, opt.Env...)

	bp.Shell.Spawn(&j9.SpawnOpt{
		Name: "meson",
		Args: opt.Args,
		Env:  env,
	})
}

// MesonActionType identifies a Meson compile or install action.
// MesonActionType identifies a Meson compile or install action.
type MesonActionType string

// Supported Meson action values.
const (
	MesonActionCompile MesonActionType = "compile"
	MesonActionInstall MesonActionType = "install"
)

// RunMesonBuildOrInstallOptions configures a Meson compile or install operation.
type RunMesonBuildOrInstallOptions struct {
	// Required.
	Action MesonActionType

	// Target selects a Meson target.
	Target string
	// ExtraArgs contains additional Meson arguments.
	ExtraArgs []string
	// Env contains environment variables for the Meson process.
	Env []string
}

// RunMesonBuildOrInstall runs a Meson compile or install action.
func (bp *Builder) RunMesonBuildOrInstall(opt *RunMesonBuildOrInstallOptions, outFile string, vfOpt *VerifyFileOptions) {
	bp.NotNullOrQuit(opt, "opt")
	bp.NotNullOrQuit(opt.Action, "opt.Action")

	cliArgs := bp.CLIArgs

	args := []string{
		string(opt.Action),
	}

	// Strip during production install.
	if opt.Action == MesonActionInstall && !cliArgs.DebugBuild {
		args = append(args, "--strip")
	}

	if opt.Action == MesonActionCompile {
		numCores := runtime.NumCPU()
		args = append(args, "-j", fmt.Sprintf("%v", numCores))
	}

	// Extra args.
	if len(opt.ExtraArgs) > 0 {
		args = append(args, opt.ExtraArgs...)
	}

	// Target is the last argument.
	if opt.Target != "" {
		if opt.Action == MesonActionInstall {
			bp.Shell.Quit("opt.Target is not supported for install")
		}
		args = append(args, opt.Target)
	}

	// Note: `opt.Env` should be set after `GetKuBuiltinEnv`.
	env := append(bp.GetKuBuiltinEnv(false), opt.Env...)
	env = append(env,
		"KU_MESON_ACTION="+string(opt.Action),
	)
	if opt.Action == MesonActionInstall {
		bp.prepareInstall()
	}
	bp.Shell.Spawn(&j9.SpawnOpt{
		Name: "meson",
		Args: args,
		Env:  env,
	})

	bp.VerifyFile(outFile, vfOpt)
}

// RunMesonCompile compiles the default Meson target.
func (bp *Builder) RunMesonCompile() {
	bp.RunMesonCompileTarget("")
}

// RunMesonCompileTarget compiles a named Meson target.
func (bp *Builder) RunMesonCompileTarget(target string) {
	opt := &RunMesonBuildOrInstallOptions{
		Action: MesonActionCompile,
		Target: target,
	}
	bp.RunMesonBuildOrInstall(opt, "", nil)
}

// RunMesonInstall installs the Meson project and verifies an optional output file.
func (bp *Builder) RunMesonInstall(outFile string, vfOpt *VerifyFileOptions) {
	opt := &RunMesonBuildOrInstallOptions{
		Action: MesonActionInstall,
	}
	bp.RunMesonBuildOrInstall(opt, outFile, vfOpt)
}

func (bp *Builder) writeCrossFile() (string, error) {
	be := bp.BuildEnv
	io2.Mkdirp(be.TmpCrossfileDir)

	crossfile := filepath.Join(be.TmpCrossfileDir, bp.Repo.Name)
	content := bp.createCrossFile()
	err := os.WriteFile(crossfile, []byte(content), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write cross file at %s: %w", crossfile, err)
	}
	return crossfile, nil
}

// Important! Don't add project-specific options because cross files are cached based on OS and architecture.
func (bp *Builder) createCrossFile() string {
	var sb strings.Builder
	osEnv := bp.OS
	be := bp.BuildEnv

	sb.WriteString("[binaries]\n")
	compilerPathMap := bp.GetToolchainPathMapWithOptions(BuildSystemMeson)
	for _, pair := range compilerPathMap {
		sb.WriteString(strings.ToLower(pair[0]))
		sb.WriteString(" = '")
		sb.WriteString(pair[1])
		sb.WriteString("'\n")
	}

	sb.WriteString("[built-in options]\n")
	cflags := bp.GetCompilerFlagsList(nil)
	ldflags := bp.GetCompilerFlagsList(&GetCompilerFlagsOptions{LD: true})
	sb.WriteString("c_args = ")
	sb.WriteString(joinStringsWithSingleQuotes(cflags))
	sb.WriteString("\n")
	sb.WriteString("cpp_args = ")
	sb.WriteString(joinStringsWithSingleQuotes(cflags))
	sb.WriteString("\n")
	sb.WriteString("c_link_args = ")
	sb.WriteString(joinStringsWithSingleQuotes(ldflags))
	sb.WriteString("\n")
	sb.WriteString("cpp_link_args = ")
	sb.WriteString(joinStringsWithSingleQuotes(ldflags))
	sb.WriteString("\n")
	sb.WriteString("b_staticpic = true\n")

	sb.WriteString("[properties]\n")
	// DO NOT set sys_root during cross-compilation.
	// We already have '-isysroot' set in cflags and cppflags.
	// Setting sys_root in crossfile will cause Meson to join this path with pkg-config search path, resulting in incorrect search paths.
	// sb.WriteString("sys_root = '" + osEnv.GetSDKRootPath() + "'\n")

	pkgConfigLibDir := filepath.Join(be.OutDir, "lib", "pkgconfig")
	sb.WriteString("pkg_config_libdir = '")
	sb.WriteString(pkgConfigLibDir)
	sb.WriteString("'\n")

	// Required when cross-compiling for a different architecture (e.g., x86_64 to ARM) and your build system cannot directly execute the generated target binaries.
	sb.WriteString("needs_exe_wrapper = true\n")

	sb.WriteString("[host_machine]\n")
	var system string
	isAndroid := osEnv.IsAndroidPlatform()
	if isAndroid {
		system = "android"
	} else {
		system = "darwin"
	}

	var subSystem string
	if osEnv.SDK == SDKIosSimulator {
		subSystem = "ios-simulator"
	}

	var cpu string
	switch osEnv.Arch {
	case ArchArm64:
		cpu = "aarch64"
	case ArchX86_64:
		cpu = "x86_64"
	}

	sb.WriteString(fmt.Sprintf("system = '%s'\n", system))
	if subSystem != "" {
		sb.WriteString(fmt.Sprintf("subsystem = '%s'\n", subSystem))
	}
	sb.WriteString(fmt.Sprintf("cpu_family = '%s'\n", cpu))
	sb.WriteString(fmt.Sprintf("cpu = '%s'\n", cpu))
	sb.WriteString("endian = 'little'\n")

	return sb.String()
}

func joinStringsWithSingleQuotes(list []string) string {
	var sb strings.Builder
	sb.WriteString("[")
	for i, s := range list {
		sb.WriteString(fmt.Sprintf("'%s'", s))
		if i != len(list)-1 {
			sb.WriteString(", ")
		}
	}
	sb.WriteString("]")
	return sb.String()
}
