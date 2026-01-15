package projectroot_test

import (
	"fmt"

	projectroot "github.com/yannick2025-tech/gwc-projectroot" // This will be updated to the new module path
)

// This example demonstrates how to use ResolvePath to get an absolute path
// to a file relative to the project root.
func ExampleResolvePath() {
	// In a real scenario, the project root is detected automatically.
	// For this example to be predictable, we'll simulate being in a sub-directory.
	// The code below assumes a go.mod file exists in a parent directory.

	// Let's resolve the path to a hypothetical config file.
	configPath := projectroot.ResolvePath("configs/app.yaml")

	// The output will be the absolute path to your project's config file.
	// Since the absolute path depends on where you run the test, we can't
	// use a fixed output for the example. But we can print a relative-like version.
	rel, err := projectroot.RelativeToRoot(configPath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(rel)
	// Output: configs/app.yaml
}
