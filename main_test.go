package main

import "testing"

func TestGreet(t *testing.T) {
	if got := Greet("wizard"); got != "hello wizard" {
		t.Fatalf("Greet = %q", got)
	}
}
