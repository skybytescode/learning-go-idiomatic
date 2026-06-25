// When to use reflect, unsafe, cgo — and when NOT to.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// Use reflection when:
// 1. Writing serialization/deserialization libraries
// 2. Building dependency injection frameworks
// 3. Writing testing utilities (go-cmp, testify)

// DON'T use reflection when:
// 1. You know the types at compile time
// 2. Generics would solve it (Go 1.18+)
// 3. An interface would work

// Example: reflection is appropriate for a generic deep-copy
func deepCopy(src interface{}) interface{} {
	// Marshal to JSON and back — simple deep copy
	data, err := json.Marshal(src)
	if err != nil {
		return nil
	}
	dst := reflect.New(reflect.TypeOf(src)).Interface()
	json.Unmarshal(data, dst)
	return reflect.ValueOf(dst).Elem().Interface()
}

type Config struct {
	Host  string
	Port  int
	Tags  []string
}

func main() {
	original := Config{Host: "localhost", Port: 8080, Tags: []string{"web", "api"}}
	copied := deepCopy(original).(Config)
	copied.Tags[0] = "modified"

	fmt.Println("original:", original.Tags) // [web api] — unaffected
	fmt.Println("copied:  ", copied.Tags)   // [modified api]

	// Reflection shouldn't replace generics
	// BAD: reflect-based sum function
	// GOOD: generic sum function (see ch15)

	fmt.Println("Use reflection sparingly.")
	fmt.Println("Cgo is for integration with C libraries, not performance.")
	fmt.Println("unsafe is for precise memory control in rare cases.")
}
