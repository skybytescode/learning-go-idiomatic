// Circular dependencies are forbidden in Go.
// Solution: extract shared types to a third package.
//
// BAD:
//   package a imports package b
//   package b imports package a  <- circular!
//
// GOOD:
//   package types (shared types)
//   package a imports types
//   package b imports types
//
// Pattern: place interfaces in the package that uses them
// (accept interfaces, return structs).
package main

import "fmt"

// Demonstrating the interface-in-consumer pattern
type Saver interface {
	Save(data string) error
}

type Loader interface {
	Load(key string) (string, error)
}

// FileStore implements both without needing to import the consumer
type FileStore struct{ data map[string]string }

func NewFileStore() *FileStore {
	return &FileStore{data: make(map[string]string)}
}

func (f *FileStore) Save(data string) error {
	f.data[data] = data
	return nil
}

func (f *FileStore) Load(key string) (string, error) {
	v, ok := f.data[key]
	if !ok {
		return "", fmt.Errorf("key %q not found", key)
	}
	return v, nil
}

func main() {
	store := NewFileStore()
	_ = store.Save("hello")
	v, err := store.Load("hello")
	fmt.Println(v, err)
}
