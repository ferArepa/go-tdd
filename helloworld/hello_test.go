package main

import "testing"

func TestHello(t *testing.T) {

	t.Run("saying hello to people", func(t *testing.T) {

		got := Hello("Chris", "")
		want := "Hello, Chris"
		asserCorrectMessage(t, got, want)

	})
	t.Run("saying hello world when an empty string is passed ", func(t *testing.T) {

		got := Hello("", "")
		want := "Hello, World"
		asserCorrectMessage(t, got, want)
	})

	t.Run("saying hello world when an empty string is passed ", func(t *testing.T) {

		got := Hello("Elodie", "Spanish")
		want := "Hola, Elodie"
		asserCorrectMessage(t, got, want)
	})

	t.Run("saying hello world when an empty string is passed ", func(t *testing.T) {

		got := Hello("Marie", "French")
		want := "Bonjour, Marie"
		asserCorrectMessage(t, got, want)
	})

}
func asserCorrectMessage(t testing.TB, got, want string) {

	t.Helper()
	if want != got {
		t.Errorf("got %q, want %q", got, want)
	}

}
