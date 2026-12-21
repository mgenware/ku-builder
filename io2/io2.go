package io2

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func pathExistsCore(path string) (os.FileInfo, error) {
	if fileInfo, err := os.Stat(path); err == nil {
		return fileInfo, nil
	} else if os.IsNotExist(err) {
		return nil, nil
	} else {
		return nil, err
	}
}

// FileExists reports whether a regular file exists at path.
func FileExists(file string) bool {
	info, err := pathExistsCore(file)
	if err != nil {
		return false
	}
	return info != nil && !info.IsDir()
}

// DirectoryExists reports whether a directory exists at path.
func DirectoryExists(dir string) bool {
	info, err := pathExistsCore(dir)
	if err != nil {
		return false
	}
	return info != nil && info.IsDir()
}

// FileMustExist verifies that a file exists or panics.
func FileMustExist(file string) string {
	if !FileExists(file) {
		panic(fmt.Errorf("File does not exist: %s", file))
	}
	return file
}

// DirectoryMustExist verifies that a directory exists or panics.
func DirectoryMustExist(dir string) string {
	if !DirectoryExists(dir) {
		panic(fmt.Errorf("Directory does not exist: %s", dir))
	}
	return dir
}

// ResolvePath resolves path to an absolute path.
func ResolvePath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		panic(fmt.Errorf("Failed to resolve path: %s, error: %w", path, err))
	}
	return abs
}

// IsDirectoryEmpty reports whether a directory contains no entries.
func IsDirectoryEmpty(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	_, err = f.Readdirnames(1) // Or f.Readdir(1)
	if err == io.EOF {
		return true, nil
	}
	return false, err // Either not empty or error, suits both cases
}

// Mkdirp creates a directory and any missing parent directories.
func Mkdirp(dir string) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		panic(fmt.Errorf("Failed to create directory: %s, error: %w", dir, err))
	}
}

// CleanDir removes a directory and recreates it as empty.
func CleanDir(dir string) {
	err := os.RemoveAll(dir)
	if err != nil {
		panic(fmt.Errorf("Failed to clean directory: %s, error: %w", dir, err))
	}
	Mkdirp(dir)
}

// JoinCLIFlags joins non-empty CLI flags with spaces.
func JoinCLIFlags(flags ...string) string {
	nonEmptyFlags := make([]string, 0, len(flags))
	for _, flag := range flags {
		if flag != "" {
			nonEmptyFlags = append(nonEmptyFlags, flag)
		}
	}
	return strings.Join(nonEmptyFlags, " ")
}

// PathMustExist verifies that a file or directory exists or panics.
func PathMustExist(path string) string {
	if !FileExists(path) && !DirectoryExists(path) {
		panic(fmt.Errorf("Path does not exist: %s", path))
	}
	return path
}
