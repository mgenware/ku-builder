package ku

import (
	"os"
	"strings"

	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder/util"
)

// Shell executes commands and stores parsed CLI arguments for a build session.
type Shell struct {
	// Args contains the parsed command-line arguments.
	Args *CLIArgs
	// Tunnel provides the underlying local shell operations.
	Tunnel *j9.Tunnel

	shellCache *util.StringCache
}

// NewShell creates a Shell backed by a command tunnel.
func NewShell(tunnel *j9.Tunnel, args *CLIArgs) *Shell {
	return &Shell{
		Tunnel:     tunnel,
		Args:       args,
		shellCache: util.NewStringCache(),
	}
}

// Shell executes a shell command and returns trimmed output.
func (s *Shell) Shell(cmd string) string {
	output := s.Tunnel.Shell(&j9.ShellOpt{
		Cmd: cmd})
	return strings.TrimSpace(string(output))
}

// ShellCached executes a command once and caches its output for repeated calls.
func (s *Shell) ShellCached(cmd string) string {
	return s.shellCache.Get(cmd, func() string {
		return s.Shell(cmd)
	})
}

// Spawn starts a process and waits for it through the tunnel.
func (s *Shell) Spawn(opt *j9.SpawnOpt) {
	s.Tunnel.Spawn(opt)
}

// SpawnRaw starts a process and returns its error without translation.
func (s *Shell) SpawnRaw(opt *j9.SpawnOpt) error {
	return s.Tunnel.SpawnRaw(opt)
}

// Logger returns the tunnel logger.
func (s *Shell) Logger() j9.Logger {
	return s.Tunnel.Logger()
}

// Log writes a message using the tunnel logger.
func (s *Shell) Log(level int, message string) {
	s.Tunnel.Logger().Log(level, message)
}

// CD changes the tunnel working directory.
func (s *Shell) CD(dir string) {
	s.Tunnel.CD(dir)
}

// Quit logs an error and exits the process.
func (s *Shell) Quit(msg string) {
	s.Tunnel.Logger().Log(j9.LogLevelError, msg)
	os.Exit(1)
}
