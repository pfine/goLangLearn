package main

import "testing"

func TestGreeting(t *testing.T) {
	want := "Hello Go !!!"

	if got := greeting(); got != want {
		t.Fatalf("greeting() = %q, want %q", got, want)
	}
}
