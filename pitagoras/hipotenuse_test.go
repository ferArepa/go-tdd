package pitagoras

import "testing"

func TestHipotenuse(t *testing.T) {

	t.Run("should return 200 with passed values", func(t *testing.T) {

		var want float32 = 200
		got := Hipotenuse(10, 10)

		if want != got {
			wantMesssage := int(want)
			gotMesssage := int(got)

			t.Errorf("test failed want %d, got %d", wantMesssage, gotMesssage)
		}
	})

	t.Run("should return 162 with passed values", func(t *testing.T) {

		var want float32 = 162
		got := Hipotenuse(9, 9)

		if want != got {
			wantMesssage := int(want)
			gotMesssage := int(got)

			t.Errorf("test failed want %d, got %d", wantMesssage, gotMesssage)
		}
	})
	t.Run("should return 24 with passed values", func(t *testing.T) {

		var want float32 = 34
		got := Hipotenuse(5, 3)

		if want != got {
			wantMesssage := int(want)
			gotMesssage := int(got)

			t.Errorf("test failed want %d, got %d", wantMesssage, gotMesssage)
		}
	})

}
