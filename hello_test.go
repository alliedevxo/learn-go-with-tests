package main

import "testing"

func TestHello(t *testing.T) {
	got  := Hello("Allie")
	want := "Hello, Allie!"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
