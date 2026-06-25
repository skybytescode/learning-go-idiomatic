package main

import "fmt"

// Embedding — composition, NOT inheritance
type Animal struct{ Name string }

func (a Animal) Speak() string { return a.Name + " makes a sound" }

type Dog struct {
	Animal           // embedded — Dog has Speak() method promoted
	Breed string
}

func (d Dog) Speak() string { // override — Dog has its own Speak
	return d.Name + " says: Woof!"
}

// Embedding interfaces
type Reader interface{ Read(p []byte) (n int, err error) }
type Writer interface{ Write(p []byte) (n int, err error) }
type ReadWriter interface {
	Reader
	Writer
}

// Wire: dependency injection via interfaces
type Logger interface{ Log(msg string) }
type ConsoleLogger struct{}
func (l ConsoleLogger) Log(msg string) { fmt.Println("[LOG]", msg) }

type Server struct {
	Logger Logger
}

func NewServer(logger Logger) *Server {
	return &Server{Logger: logger}
}

func (s *Server) Handle(req string) {
	s.Logger.Log("handling: " + req)
}

func main() {
	a := Animal{Name: "Generic"}
	fmt.Println(a.Speak())

	d := Dog{Animal: Animal{Name: "Rex"}, Breed: "Lab"}
	fmt.Println(d.Speak())     // Dog's Speak
	fmt.Println(d.Animal.Speak()) // Animal's Speak (explicit)
	fmt.Println(d.Name)        // promoted field

	// Dependency injection
	srv := NewServer(ConsoleLogger{})
	srv.Handle("/api/users")
}
