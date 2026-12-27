// Command wizard-fixture is a minimal Project to prove wizard's CI template live.
package main

import (
	"fmt"
	"os"
)

// Greet returns the greeting for name.
func Greet(name string) string { return "hello " + name }

func main() {
	out, err := decoder.String(Greet("wizard"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out)
}
