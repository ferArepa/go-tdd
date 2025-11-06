package integers

import (
	"fmt"
	"testing"
)

func ExampleAdd() {
	sum := Add(1, 5)
	fmt.Println(sum)
	// Output: 6
}
func TestAdder(t *testing.T) {

	t.Run("should add 2 + 2 and return 4", func(t *testing.T) {

		sum := Add(2, 2)
		expected := 4

		if sum != expected {
			t.Errorf("expected %d but got %d", expected, sum)
		}

	})

	t.Run("should add 10 + 7 and return 17", func(t *testing.T) {

		sum := Add(10, 7)
		expected := 17

		if sum != expected {
			t.Errorf("expected %d but got %d", expected, sum)
		}

	})

}
