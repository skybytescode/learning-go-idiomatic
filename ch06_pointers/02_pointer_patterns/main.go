package main

import "fmt"

// Pointers indicate mutable parameters — clear API intent
type Counter struct{ count int }

func (c *Counter) Increment() { c.count++ }
func (c Counter) Value() int  { return c.count }

// Pointers for optional values (zero value vs no value)
func findUser(id int) *string {
	users := map[int]string{1: "Alice", 2: "Bob"}
	if name, ok := users[id]; ok {
		return &name
	}
	return nil // explicitly "not found"
}

// Zero value vs no value — use pointer when meaningful
type Config struct {
	Host    string
	Port    *int // nil means "use default"
	Debug   bool
}

func getPort(cfg Config) int {
	if cfg.Port != nil {
		return *cfg.Port
	}
	return 8080 // default
}

// Pointer passing performance: large structs benefit
type BigData struct {
	Data [1024]byte
}

func processValue(d BigData)  { _ = d.Data[0] } // copies 1KB
func processPtr(d *BigData)   { _ = d.Data[0] } // copies 8 bytes

func main() {
	c := &Counter{}
	c.Increment()
	c.Increment()
	fmt.Println(c.Value()) // 2

	if name := findUser(1); name != nil {
		fmt.Println("found:", *name)
	}
	if name := findUser(99); name == nil {
		fmt.Println("user 99 not found")
	}

	port := 9090
	cfg := Config{Host: "localhost", Port: &port}
	fmt.Println(getPort(cfg))
	fmt.Println(getPort(Config{Host: "prod"})) // 8080 default
}
