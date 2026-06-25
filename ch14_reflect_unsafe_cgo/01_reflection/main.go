package main

import (
	"fmt"
	"reflect"
)

// Reflection: inspect types and values at runtime.
// Use sparingly — it's slow and bypasses type safety.

func typeInfo(i interface{}) {
	t := reflect.TypeOf(i)
	v := reflect.ValueOf(i)
	fmt.Printf("type=%v kind=%v value=%v\n", t, t.Kind(), v)
}

// Build a data marshaler using reflection
func toMap(i interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	v := reflect.ValueOf(i)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return result
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}
		tag := field.Tag.Get("map")
		if tag == "" {
			tag = field.Name
		}
		result[tag] = v.Field(i).Interface()
	}
	return result
}

// Check if interface value is nil (tricky without reflection)
func isNil(i interface{}) bool {
	if i == nil {
		return true
	}
	v := reflect.ValueOf(i)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface,
		reflect.Map, reflect.Ptr, reflect.Slice:
		return v.IsNil()
	}
	return false
}

// Making new values with reflection
func makeSlice(elemType reflect.Type, length int) interface{} {
	sliceType := reflect.SliceOf(elemType)
	s := reflect.MakeSlice(sliceType, length, length)
	return s.Interface()
}

func main() {
	typeInfo(42)
	typeInfo("hello")
	typeInfo([]int{1, 2, 3})

	type Config struct {
		Host  string `map:"host"`
		Port  int    `map:"port"`
		Debug bool
	}
	m := toMap(Config{Host: "localhost", Port: 8080, Debug: true})
	fmt.Println(m)

	var p *int
	fmt.Println(isNil(nil))   // true
	fmt.Println(isNil(p))     // true
	fmt.Println(isNil("hi"))  // false

	s := makeSlice(reflect.TypeOf(0), 5)
	fmt.Println(s) // [0 0 0 0 0]

	// Setting values via reflection
	x := 42
	rv := reflect.ValueOf(&x).Elem()
	rv.SetInt(100)
	fmt.Println(x) // 100
}
