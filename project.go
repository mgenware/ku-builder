package ku

import (
	"fmt"
	"path/filepath"

	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder/io2"
)

// Configures project setup and build-system-specific options.
type ProjectInitOptions struct {
	// Contains build-system-specific setup arguments.
	Args []string
	// Contains setup environment variables.
	Env []string

	// Installs binaries, libraries, and headers to dist.
	DistBuild bool

	// Controls CMake setup argument generation.
	GetCmakeSetupArgsOptions *GetCmakeGenArgsOptions
	// Configures CMake setup process arguments and environment.
	RunCmakeSetupOptions *RunCmakeGenOptions

	// Controls Meson setup argument generation.
	GetMesonSetupArgsOptions *GetMesonSetupArgsOptions
	// Configures Meson setup process arguments and environment.
	RunMesonSetupOptions *RunMesonSetupOptions

	// Configures extra Make compiler and preprocessor flags.
	MakeExtraCAndCXXFlags []string
	// Contains extra Make linker flags.
	MakeExtraLDFlags []string
}

// Project defines the lifecycle of a buildable source project.
type Project interface {
	// This calls `CloneAndGotoRepoSource` first, then runs the project setup command.
	Init(opt *ProjectInitOptions)

	// Starts the build process. This should be called after `Init`.
	Build()

	// Installs the built library. This should be called after `Build`.
	Install(outFile string, vfOpt *VerifyFileOptions)

	// Returns the core builder for this project. This is used for advanced users who want to run custom commands.
	CoreBuilder() *Builder
}

// CMakeProject implements Project using CMake.
type CMakeProject struct {
	builder *Builder
}

// NewCMakeProject creates a CMake-backed project.
func NewCMakeProject(repo *RepoInfo, buildEnv *BuildEnv, libType LibType) Project {
	builder := NewBuilder(repo, buildEnv, libType)
	return &CMakeProject{
		builder: builder,
	}
}

// CoreBuilder returns the underlying Builder.
func (p *CMakeProject) CoreBuilder() *Builder {
	return p.builder
}

// Init clones and configures the CMake project.
func (p *CMakeProject) Init(opt *ProjectInitOptions) {
	if opt == nil {
		opt = &ProjectInitOptions{}
	}

	b := p.builder
	if err := b.setDistBuild(opt.DistBuild); err != nil {
		b.Shell.Quit(err.Error())
		return
	}
	b.CloneAndGotoRepoSource()

	args := b.GetCmakeGenArgsWithOptions(opt.GetCmakeSetupArgsOptions)
	if len(opt.Args) > 0 {
		args = append(args, opt.Args...)
	}

	env := []string{}
	if len(opt.Env) > 0 {
		env = append(env, opt.Env...)
	}

	var genOpt *RunCmakeGenOptions
	// Merge options.
	if opt.RunCmakeSetupOptions != nil {
		genOpt = opt.RunCmakeSetupOptions
		genOpt.Args = append(args, genOpt.Args...)
		genOpt.Env = append(env, genOpt.Env...)
	} else {
		genOpt = &RunCmakeGenOptions{
			Args: args,
			Env:  env,
		}
	}

	b.RunCmakeGen(genOpt)
}

// Build builds the CMake project.
func (p *CMakeProject) Build() {
	b := p.builder
	b.GoToBuildDir()
	b.RunCmakeBuild()
}

// Install installs the CMake project output.
func (p *CMakeProject) Install(outFile string, vfOpt *VerifyFileOptions) {
	b := p.builder
	b.RunCmakeInstall(outFile, vfOpt)
}

// MakeProject implements Project using Make and configure scripts.
type MakeProject struct {
	builder *Builder
}

// CoreBuilder returns the underlying Builder.
func (p *MakeProject) CoreBuilder() *Builder {
	return p.builder
}

// NewMakeProject creates a Make-backed project.
func NewMakeProject(repo *RepoInfo, buildEnv *BuildEnv, libType LibType) Project {
	builder := NewBuilder(repo, buildEnv, libType)
	return &MakeProject{
		builder: builder,
	}
}

// Init clones and configures the Make project.
func (p *MakeProject) Init(opt *ProjectInitOptions) {
	if opt == nil {
		opt = &ProjectInitOptions{}
	}

	b := p.builder
	if err := b.setDistBuild(opt.DistBuild); err != nil {
		b.Shell.Quit(err.Error())
		return
	}
	srcDir := b.CloneAndGotoRepoSource()

	env := b.GetMakeToolchainEnv(&GetToolchainEnvOptions{
		MakeOnlySetCompilerFlags:  true,
		MakeOnlyExtraCAndCXXFlags: opt.MakeExtraCAndCXXFlags,
		MakeOnlyExtraLDFlags:      opt.MakeExtraLDFlags,
	})

	// Note: `opt.Env` should come at last to allow overriding builtin env if needed.
	env = append(env, b.GetKuBuiltinEnv(true)...)
	env = append(env, opt.Env...)

	// Run ./configure at build dir, not source dir.
	b.GoToBuildDir()
	configureFilePath := filepath.Join(srcDir, "configure")
	if !io2.FileExists(configureFilePath) {
		b.Shell.Quit(fmt.Sprintf("configure script not found at %s", configureFilePath))
	}
	b.Shell.Spawn(&j9.SpawnOpt{
		Name: configureFilePath,
		Args: append([]string{"--prefix=" + b.installPrefix()}, opt.Args...),
		Env:  env,
	})
}

// Build builds the Make project.
func (p *MakeProject) Build() {
	b := p.builder
	b.GoToBuildDir()
	b.RunMake()
}

// Install installs the Make project output.
func (p *MakeProject) Install(outFile string, vfOpt *VerifyFileOptions) {
	b := p.builder
	b.RunMakeInstall(outFile, vfOpt)
}

// MesonProject implements Project using Meson.
type MesonProject struct {
	builder *Builder
}

// CoreBuilder returns the underlying Builder.
func (p *MesonProject) CoreBuilder() *Builder {
	return p.builder
}

// NewMesonProject creates a Meson-backed project.
func NewMesonProject(repo *RepoInfo, buildEnv *BuildEnv, libType LibType) Project {
	builder := NewBuilder(repo, buildEnv, libType)
	return &MesonProject{
		builder: builder,
	}
}

// Init clones and configures the Meson project.
func (p *MesonProject) Init(opt *ProjectInitOptions) {
	if opt == nil {
		opt = &ProjectInitOptions{}
	}

	bp := p.builder
	if err := bp.setDistBuild(opt.DistBuild); err != nil {
		bp.Shell.Quit(err.Error())
		return
	}
	bp.CloneAndGotoRepoSource()

	args := bp.GetMesonSetupArgsWithOptions(opt.GetMesonSetupArgsOptions)
	if len(opt.Args) > 0 {
		args = append(args, opt.Args...)
	}
	env := opt.Env

	var genOpt *RunMesonSetupOptions
	if opt.RunMesonSetupOptions != nil {
		genOpt = opt.RunMesonSetupOptions
		genOpt.Args = append(args, genOpt.Args...)
		genOpt.Env = append(env, genOpt.Env...)
	} else {
		genOpt = &RunMesonSetupOptions{
			Args: args,
			Env:  env,
		}
	}

	bp.RunMesonSetup(genOpt)
}

// Build builds the Meson project.
func (p *MesonProject) Build() {
	b := p.builder
	b.GoToBuildDir()
	b.RunMesonCompile()
}

// Install installs the Meson project output.
func (p *MesonProject) Install(outFile string, vfOpt *VerifyFileOptions) {
	b := p.builder
	b.RunMesonInstall(outFile, vfOpt)
}
