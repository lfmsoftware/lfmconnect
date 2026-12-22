// Command lfm-control runs an LFMconnect control node.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/khuopio/lfmconnect/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("lfm-control", version.String())
		return
	}
	fmt.Fprintln(os.Stderr, "lfm-control: nothing to run yet; only -version is implemented")
	os.Exit(1)
}
