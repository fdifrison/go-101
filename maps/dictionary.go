package maps

import "errors"

const (
	ErrNotFound   = DictionaryErr("no value associated with the key")
	ErrWordExists = DictionaryErr("value already present")
)

type DictionaryErr string

func (e DictionaryErr) Error() string {
	return string(e)
}

type Dictionary map[string]string

func (d Dictionary) Search(word string) (string, error) {
	value, ok := d[word]
	if !ok {
		return "", ErrNotFound
	}
	return value, nil
}

// Add A map value is a pointer to a runtime.hmap structure.
// https://dave.cheney.net/2017/04/30/if-a-map-isnt-a-reference-variable-what-is-it
func (d Dictionary) Add(key, value string) error {
	_, err := d.Search(key)
	switch {
	case errors.Is(err, ErrNotFound):
		d[key] = value
	case err == nil:
		return ErrWordExists
	default:
		return err
	}
	return nil
}
