package maps

import (
	"errors"
	"fmt"
)

// DictionaryErr is a parametric error type that carries contextual information.
type DictionaryErr struct {
	Kind  string // error kind: "ValueNotFound", "KeyNotFound", "ValueExists", "WordDoesNotExist"
	Value string // optional contextual value (e.g., the key or value that caused the error)
}

var (
	ErrValueNotFound    = errors.New("no value associated with the key")
	ErrKeyNotFound      = errors.New("key not found")
	ErrValueExists      = errors.New("value already present")
	ErrWordDoesNotExist = errors.New("value doesnt exists")
)

func (e DictionaryErr) Error() string {
	switch e.Kind {
	case "ValueNotFound":
		return fmt.Sprintf("no value associated with the key %q", e.Value)
	case "KeyNotFound":
		return fmt.Sprintf("key %q not found", e.Value)
	case "ValueExists":
		return fmt.Sprintf("value %q already present", e.Value)
	case "WordDoesNotExist":
		return fmt.Sprintf("key %q does not exist", e.Value)
	default:
		return e.Kind
	}
}

func (e DictionaryErr) Is(target error) bool {
	switch target {
	case ErrValueNotFound:
		return e.Kind == "ValueNotFound"
	case ErrKeyNotFound:
		return e.Kind == "KeyNotFound"
	case ErrValueExists:
		return e.Kind == "ValueExists"
	case ErrWordDoesNotExist:
		return e.Kind == "WordDoesNotExist"
	}
	return false
}

type Dictionary map[string]string

func (d Dictionary) Search(word string) (string, error) {
	value, ok := d[word]
	if !ok {
		return "", DictionaryErr{Kind: "ValueNotFound", Value: word}
	}
	return value, nil
}

// Add A map value is a pointer to a runtime.hmap structure.
// https://dave.cheney.net/2017/04/30/if-a-map-isnt-a-reference-variable-what-is-it
func (d Dictionary) Add(key, value string) error {
	_, err := d.Search(key)
	switch {
	case errors.Is(err, ErrValueNotFound):
		d[key] = value
	case err == nil:
		return DictionaryErr{Kind: "ValueExists", Value: key}
	default:
		return err
	}
	return nil
}

func (d Dictionary) Update(key, value string) error {
	_, err := d.Search(key)
	switch {
	case err == nil:
		d[key] = value
	case errors.Is(err, ErrValueNotFound):
		return DictionaryErr{Kind: "WordDoesNotExist", Value: key}
	default:
		return err
	}
	return nil
}

func (d Dictionary) Delete(key string) error {
	_, err := d.Search(key)
	switch {
	case errors.Is(err, ErrValueNotFound):
		return DictionaryErr{Kind: "KeyNotFound", Value: key}
	case err == nil:
		delete(d, key)
		return nil
	default:
		return err
	}
}
