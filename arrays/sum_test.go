package arrays

import "testing"

func TestSum(t *testing.T) {

	t.Run("should return 15 with the given values", func(t *testing.T) {

		numbers := []int{1, 2, 3, 4, 5}

		got := Sum(numbers)

		want := 15

		if got != want {
			t.Errorf("test failed wanted %d, got %d given %v", want, got, numbers)
		}
	})

}
