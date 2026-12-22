// Command lfm-node runs an LFMconnect radio node.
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
		fmt.Println("lfm-node", version.String())
		return
	}
	fmt.Fprintln(os.Stderr, "lfm-node: nothing to run yet; only -version is implemented")
	os.Exit(1)
}
