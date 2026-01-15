package projectroot

import (
	"os"
	"path/filepath"
	"testing"
)

// setupTestDir creates a temporary directory structure for testing.
// It returns the root path and a deep subdirectory path.
func setupTestDir(t *testing.T) (rootDir, subDir string) {
	t.Helper()
	rootDir = t.TempDir()

	// Create a go.mod file in the root
	if err := os.WriteFile(filepath.Join(rootDir, "go.mod"), []byte("module my/test/project"), 0644); err != nil {
		t.Fatalf("Failed to create go.mod: %v", err)
	}

	// Create a nested directory structure
	subDir = filepath.Join(rootDir, "internal", "app")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subdirectories: %v", err)
	}

	return rootDir, subDir
}

// withChdir changes the current working directory for the duration of the test
// and restores it afterwards.
func withChdir(t *testing.T, dir string, testFunc func()) {
	t.Helper()
	originalWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current working directory: %v", err)
	}

	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Failed to change directory to %s: %v", dir, err)
	}
	defer func() {
		if err := os.Chdir(originalWd); err != nil {
			t.Fatalf("Failed to restore original working directory: %v", err)
		}
	}()

	testFunc()
}

func TestDetectRootPath(t *testing.T) {
	rootDir, subDir := setupTestDir(t)

	// Run test from within the subdirectory
	withChdir(t, subDir, func() {
		// We need to re-initialize the RootPath as it's set during package init.
		// In a real scenario, the package is imported once. Here we force re-detection.
		detectedPath := detectRootPath()

		// On macOS, TempDir may return a path inside /var, which is a symlink
		// to /private/var. `detectRootPath` may return the resolved path.
		// To make the comparison robust, we resolve symlinks on both paths.
		evalRootDir, err := filepath.EvalSymlinks(rootDir)
		if err != nil {
			t.Fatalf("Failed to resolve symlinks for rootDir: %v", err)
		}

		if detectedPath != evalRootDir {
			t.Errorf("Expected root path to be '%s', but got '%s'", evalRootDir, detectedPath)
		}
	})
}

func TestResolvePath(t *testing.T) {
	rootDir, subDir := setupTestDir(t)

	// To make this test predictable, we manually set the RootPath variable.
	// The detection logic is tested separately in TestDetectRootPath.
	originalRootPath := RootPath
	RootPath = rootDir
	defer func() { RootPath = originalRootPath }()

	testCases := []struct {
		name         string
		relativePath string
		expectedPath string
	}{
		{"Simple file", "config.yaml", filepath.Join(rootDir, "config.yaml")},
		{"Nested file", "internal/db/migrations.go", filepath.Join(rootDir, "internal", "db", "migrations.go")},
		{"Absolute path", filepath.Join(rootDir, "abs", "file"), filepath.Join(rootDir, "abs", "file")},
		{"Current dir", ".", rootDir},
		{"Cleaned path", "internal/../config.yaml", filepath.Join(rootDir, "config.yaml")},
	}

	withChdir(t, subDir, func() {
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				resolved := ResolvePath(tc.relativePath)
				if resolved != tc.expectedPath {
					t.Errorf("Expected ResolvePath('%s') to be '%s', but got '%s'", tc.relativePath, tc.expectedPath, resolved)
				}
			})
		}
	})
}

func TestJoin(t *testing.T) {
	rootDir, _ := setupTestDir(t)
	originalRootPath := RootPath
	RootPath = rootDir
	defer func() { RootPath = originalRootPath }()

	expected := filepath.Join(rootDir, "a", "b", "c")
	result := Join("a", "b", "c")

	if result != expected {
		t.Errorf("Expected Join to be '%s', but got '%s'", expected, result)
	}
}

func TestRelativeToRoot(t *testing.T) {
	rootDir, _ := setupTestDir(t)
	originalRootPath := RootPath
	RootPath = rootDir
	defer func() { RootPath = originalRootPath }()

	absPath := filepath.Join(rootDir, "internal", "app.go")
	expected := "internal/app.go"

	result, err := RelativeToRoot(absPath)
	if err != nil {
		t.Fatalf("RelativeToRoot failed: %v", err)
	}

	// Normalize for windows
	if filepath.ToSlash(result) != expected {
		t.Errorf("Expected relative path to be '%s', but got '%s'", expected, result)
	}
}
