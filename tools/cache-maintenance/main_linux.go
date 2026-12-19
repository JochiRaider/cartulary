// Command cache-maintenance is the standalone Linux host operator.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/JochiRaider/cartulary/internal/testutil/cachemaintenance"
)

func main() {
	apply := flag.Bool("apply", false, "apply the plan while unmanaged Go users are offline")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := cachemaintenance.Maintain(*apply); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
