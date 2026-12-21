package xcbuild

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/mgenware/j9/v3"
	"github.com/mgenware/ku-builder"
)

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

func moduleMapForFw(libName, includeDir string) (string, string, error) {
	headerDir := filepath.Join(includeDir, libName)
	info, err := os.Stat(headerDir)
	if err == nil && info.IsDir() {
		content, err := moduleMapForHeaderDir(libName, headerDir)
		return headerDir, content, err
	}
	if err != nil && !os.IsNotExist(err) {
		return "", "", fmt.Errorf("failed to inspect header directory %s: %w", headerDir, err)
	}

	headerFile := filepath.Join(includeDir, libName+".h")
	info, err = os.Stat(headerFile)
	if err != nil {
		return "", "", fmt.Errorf("neither header directory %s nor header file %s exists: %w", headerDir, headerFile, err)
	}
	if !info.Mode().IsRegular() {
		return "", "", fmt.Errorf("header file is not a regular file: %s", headerFile)
	}

	return includeDir, moduleMapContent(libName, []string{libName + ".h"}), nil
}

func moduleMapForHeaderDir(libName, headerDir string) (string, error) {
	var headers []string
	err := filepath.WalkDir(headerDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			info, err = os.Stat(path)
			if err != nil {
				return err
			}
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		relPath, err := filepath.Rel(headerDir, path)
		if err != nil {
			return err
		}
		headers = append(headers, filepath.ToSlash(relPath))
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("failed to list headers in %s: %w", headerDir, err)
	}
	if len(headers) == 0 {
		return "", fmt.Errorf("no files found in header directory: %s", headerDir)
	}
	sort.Strings(headers)
	return moduleMapContent(libName, headers), nil
}

func moduleMapContent(libName string, headers []string) string {
	var content strings.Builder
	fmt.Fprintf(&content, "framework module %s {\n", libName)
	for _, header := range headers {
		fmt.Fprintf(&content, "\theader %s\n", strconv.Quote(header))
	}
	content.WriteString("\texport *\n}\n")
	return content.String()
}
