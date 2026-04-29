package integers

import (
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	t.Run("adding 5 numbers", func (t *testing.T) {
		numbers := []int{1, 2, 3, 4, 5}

		got := Sum(numbers)
		want := 15
	
		assertCorrectSum(t, got, want)			
	})

	t.Run("adding 0 numbers", func (t *testing.T) {
		numbers := []int{ }

		got := Sum(numbers)
		want := 0
	
		assertCorrectSum(t, got, want)			
	})
}

func assertCorrectSum(t testing.TB, got, want int) {
	t.Helper()
	
	if got != want {
		t.Errorf("expected %d but got %d", want, got)
	}
}

func TestSumAll(t *testing.T) {
	t.Run("summing multiple slices", func (t *testing.T) {
		got := SumAll([]int{1, 2}, []int{0,9})
		want := []int{3, 9}
	
		assertCorrectSumAll(t, got, want)
	})
	
	t.Run("summing zero slices", func (t *testing.T) {
		got := SumAll()
		want := []int{}
	
		assertCorrectSumAll(t, got, want)
	})
}

func assertCorrectSumAll(t testing.TB, got, want []int) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("expected %d but got %d", want, got)
	}
}

func TestSumAllTails(t *testing.T) {
	t.Run("Summing tails", func(t *testing.T) {
		got := SumAllTails([]int{1,2}, []int{0,9})
		want := []int{2, 9}
	
		assertCorrectSumAllTails(t, got, want)
	})

	t.Run("Empty slice", func(t *testing.T) {
		got := SumAllTails([]int{}, []int{0, 1, 2, 3})
		want := []int{0, 6}

		assertCorrectSumAllTails(t, got, want)
	})
	
}

func assertCorrectSumAllTails(t testing.TB, got, want []int) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("Expected %v but got %v", want, got)
	}
}
