package maps

import (
	"errors"
	"testing"
)

func TestSearch(t *testing.T) {

	assertStrings := func(t testing.TB, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("got %q want %q given, %q", got, want, "test")
		}
	}

	assertError := func(t testing.TB, got, want error) {
		t.Helper()
		if !errors.Is(got, want) {
			t.Errorf("got error %q want %q", got, want)
		}
	}

	assertNoError := func(t testing.TB, got error) {
		t.Helper()
		if got != nil {
			t.Errorf("got error %q want nil", got)
		}
	}

	assertMapEntry := func(tb testing.TB, dictionary Dictionary, key, value string) {
		t.Helper()
		got, err := dictionary.Search("test")
		if err != nil {
			t.Fatal("should find added word:", err)
		}

		assertStrings(t, got, value)

	}

	dictionary := Dictionary{"test": "this is just a test"}

	t.Run("known word", func(t *testing.T) {
		got, _ := dictionary.Search("test")
		want := "this is just a test"

		assertStrings(t, got, want)
	})

	t.Run("unknown word", func(t *testing.T) {
		_, err := dictionary.Search("unknown")

		if err == nil {
			t.Fatal("expected to get an error.")
		}
		assertError(t, err, ErrValueNotFound)
	})

	t.Run("add a new value", func(t *testing.T) {
		dictionary := Dictionary{}
		err := dictionary.Add("test", "this is just a test")
		assertNoError(t, err)
		want := "this is just a test"
		assertMapEntry(t, dictionary, "test", want)
	})

	t.Run("add existing value", func(t *testing.T) {
		key := "test"
		definition := "this is just a test"
		dictionary := Dictionary{key: definition}
		err := dictionary.Add(key, "this is just a test")
		assertError(t, err, ErrValueExists)
		assertMapEntry(t, dictionary, key, definition)
	})

	t.Run("update existing value", func(t *testing.T) {
		key := "test"
		value := "a value"
		dictionary := Dictionary{key: value}
		newValue := "a new value"
		dictionary.Update(key, newValue)
		assertMapEntry(t, dictionary, key, newValue)

	})

	t.Run("update non existing value", func(t *testing.T) {
		key := "test"
		value := "a value"
		dictionary := Dictionary{}
		err := dictionary.Update(key, value)
		assertError(t, err, ErrWordDoesNotExist)

	})

	t.Run("delete a key", func(t *testing.T) {
		key := "test"
		dictionary := Dictionary{key: "test definition"}
		dictionary.Delete(key)
		_, err := dictionary.Search(key)
		assertError(t, err, ErrValueNotFound)
	})

	t.Run("delete non existent key", func(t *testing.T) {
		key := "test"
		dictionary := Dictionary{}
		err := dictionary.Delete(key)
		assertError(t, err, ErrKeyNotFound)
	})

}
