// Package projectroot provides utilities to determine and work with the project's root directory.
package projectroot

import (
	"os"
	"path/filepath"
	"runtime"
)

var (
	// RootPath stores the absolute path to project root
	RootPath string
)

func init() {
	// Initialize root path on package import
	RootPath = detectRootPath()
}

// detectRootPath finds the project root directory
func detectRootPath() string {
	// Option 1: Use environment variable (for explicit override)
	if envPath := os.Getenv("PROJECT_ROOT"); envPath != "" {
		if absPath, err := filepath.Abs(envPath); err == nil {
			return absPath
		}
	}

	// Option 2: Find directory containing go.mod
	if path := findGoModPath(); path != "" {
		return path
	}

	// Option 3: Use current working directory
	if cwd, err := os.Getwd(); err == nil {
		return cwd
	}

	// Option 4: Fallback to executable directory
	if exePath, err := os.Executable(); err == nil {
		return filepath.Dir(exePath)
	}

	// Final fallback: Use source file directory
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Dir(filename)
}

// findGoModPath searches for go.mod file
func findGoModPath() string {
	// Start from current directory
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}

	// Traverse upwards until we find go.mod
	current := cwd
	for {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current
		}

		parent := filepath.Dir(current)
		if parent == current {
			break // Reached root directory
		}
		current = parent
	}

	return ""
}

// ResolvePath converts relative path to absolute path based on project root
func ResolvePath(relativePath string) string {
	// Handle absolute paths directly
	if filepath.IsAbs(relativePath) {
		return relativePath
	}

	// Clean and join paths
	cleanPath := filepath.Clean(relativePath)

	// Handle special cases
	if cleanPath == "." {
		return RootPath
	}

	return filepath.Join(RootPath, relativePath)
}

// Join creates path relative to project root
func Join(elements ...string) string {
	allPaths := []string{RootPath}
	allPaths = append(allPaths, elements...)
	return filepath.Join(allPaths...)
}

// RelativeToRoot returns path relative to project root
func RelativeToRoot(absolutePath string) (string, error) {
	abs, err := filepath.Abs(absolutePath)
	if err != nil {
		return "", err
	}
	return filepath.Rel(RootPath, abs)
}
