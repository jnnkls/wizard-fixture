// Command wizard-fixture is a minimal Project to prove wizard's CI template live.
package main

import "fmt"

// Greet returns the greeting for name.
func Greet(name string) string { return "hello " + name }

func main() { fmt.Println(Greet("wizard")) }
