package ku

import (
	"fmt"
	"runtime"

	"github.com/mgenware/j9/v3"
)

// RunMakeCleanRaw runs make clean and returns any process error.
func (bp *Builder) RunMakeCleanRaw() error {
	env := bp.GetKuBuiltinEnv(false)
	return bp.BuildEnv.Shell.SpawnRaw(&j9.SpawnOpt{
		Name: "make",
		Args: []string{"clean"},
		Env:  env,
	})
}

// RunMakeClean runs make clean and exits via panic if it fails.
func (bp *Builder) RunMakeClean() {
	err := bp.RunMakeCleanRaw()
	if err != nil {
		panic(err)
	}
}

// RunMakeWithArgs runs Make with custom spawn options.
func (bp *Builder) RunMakeWithArgs(opt *j9.SpawnOpt) {
	if opt == nil {
		opt = &j9.SpawnOpt{}
	}
	numCores := runtime.NumCPU()

	// Note: `opt.Env` should be set after `GetKuBuiltinEnv`.
	env := append(bp.GetKuBuiltinEnv(false), opt.Env...)
	spawnOpt := *opt
	spawnOpt.Name = "make"
	spawnOpt.Args = append([]string{fmt.Sprintf("-j%v", numCores)}, opt.Args...)
	spawnOpt.Env = env
	bp.BuildEnv.Shell.Spawn(&spawnOpt)
}

// RunMake builds the project using Make.
func (bp *Builder) RunMake() {
	bp.RunMakeWithArgs(nil)
}

// RunMakeInstall runs make install and verifies an optional output file.
func (bp *Builder) RunMakeInstall(outFile string, vfOpt *VerifyFileOptions) {
	env := bp.GetKuBuiltinEnv(false)
	bp.prepareInstall()
	bp.BuildEnv.Shell.Spawn(&j9.SpawnOpt{
		Name: "make",
		Args: []string{"install"},
		Env:  env,
	})
	bp.VerifyFile(outFile, vfOpt)
}
