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
