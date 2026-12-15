package rotter

import (
	"fmt"
	"io"
	"os"
)

// Run prints the application name to stdout.
func Run() {
	run(os.Stdout)
}

func run(w io.Writer) {
	fmt.Fprintln(w, "rotter")
}
