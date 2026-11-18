package dictionary

import (
	"errors"
	"fmt"
)

var (
	ErrKeyNotFound = errors.New("key not found")
	ErrKeyExists   = errors.New("key already exists")
)

// DictErr  associate a sentinel error to the key that provoked it
type DictErr struct {
	Err error
	Key string
}

func (e DictErr) Error() string {
	return fmt.Sprintf("%s: %q", e.Err, e.Key)
}

// Unwrap let errors.Is e errors.As to recover the underlying sentinel error
func (e DictErr) Unwrap() error {
	return e.Err
}

type Dictionary map[string]string

func New() Dictionary {
	return make(Dictionary)
}

func (d Dictionary) Search(key string) (string, error) {
	value, ok := d[key]
	if !ok {
		return "", DictErr{Err: ErrKeyNotFound, Key: key}
	}
	return value, nil
}

func (d Dictionary) Add(key, value string) error {
	if _, ok := d[key]; ok {
		return DictErr{Err: ErrKeyExists, Key: key}
	}
	d[key] = value
	return nil
}

func (d Dictionary) Update(key, value string) error {
	if _, ok := d[key]; !ok {
		return DictErr{Err: ErrKeyNotFound, Key: key}
	}
	d[key] = value
	return nil
}

func (d Dictionary) Delete(key string) error {
	if _, ok := d[key]; !ok {
		return DictErr{Err: ErrKeyNotFound, Key: key}
	}
	delete(d, key)
	return nil
}
