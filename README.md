# gwc-projectroot

`gwc-projectroot` is a lightweight, zero-dependency Go utility to reliably find and resolve paths relative to your project's root directory.

It automatically detects the project root by searching upwards from the current working directory for a `go.mod` file. This is especially useful in tests or CLI applications where the working directory may vary.

## Features

- **Automatic Root Detection**: Finds the project root containing the `go.mod` file.
- **Environment Variable Override**: Allows explicitly setting the project root via the `PROJECT_ROOT` environment variable.
- **Path Resolution**: Easily resolve any relative path to an absolute path from the project root.
- **Zero Dependencies**: Pure standard library implementation.

## Installation

```bash
go get github.com/yannick2025-tech/gwc-projectroot
```

## Usage

Imagine your project has the following structure:

```
/path/to/your-project
├── go.mod
├── configs/
│   └── app.yaml
└── internal/
    └── services/
        └── my_service.go
```

You can easily get the absolute path to `app.yaml` from anywhere in your code:

```go
package services

import (
	"fmt"
	"github.com/yannick2025-tech/gwc-projectroot"
)

func LoadConfig() {
	// ResolvePath converts a path relative to the project root into an absolute path.
	configPath := projectroot.ResolvePath("configs/app.yaml")

	fmt.Println(configPath)
	// Output will be: /path/to/your-project/configs/app.yaml

	// You can also get the root path directly
	fmt.Println("Project Root:", projectroot.RootPath)
}
```

This works even if your code is run from `/path/to/your-project/internal/services`.
