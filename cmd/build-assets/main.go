// Command build-assets compiles pkg/web/static into pkg/web/dist (see pkg/web/buildassets).
//
// Run from the module root, or via go generate (see pkg/web/assets_generate.go).
package main

import (
	"fmt"
	"os"

	"go.rtnl.ai/endeavor/pkg/web/buildassets"
)

// main resolves the Go module root from the working directory and runs [buildassets.Build],
// exiting non-zero on failure. Successful builds write pkg/web/dist under that root.
func main() {
	var (
		wd   string
		root string
		err  error
	)

	if wd, err = os.Getwd(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if root, err = buildassets.FindModuleRoot(wd); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err = buildassets.Build(root); err != nil {
		fmt.Fprintln(os.Stderr, "build-assets:", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "build-assets: wrote %s/pkg/web/dist\n", root)
}
