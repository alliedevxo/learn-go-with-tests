package iteration

import (
	"testing"
)

func TestRepeat(t *testing.T) {
	t.Run("n number of times", func(t *testing.T) {
		got := Repeat("a", 5)
		want := "aaaaa"
	
		assertCorrectString(t, got, want)
	})
	
	t.Run("zero times", func (t *testing.T) {
		got := Repeat("b", 0)
		want := ""

		assertCorrectString(t, got, want)
	})
}

func assertCorrectString(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("expected %q but got %q", want, got)
	}
}


func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a", 5)
	}
}
