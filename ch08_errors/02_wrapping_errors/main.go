package main

import (
	"errors"
	"fmt"
	"os"
)

// Custom error types
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: field %q: %s", e.Field, e.Message)
}

// Wrapping errors — preserve context while adding info
func readConfig(path string) error {
	_, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("readConfig: %w", err) // %w wraps
	}
	return nil
}

func loadApp(configPath string) error {
	if err := readConfig(configPath); err != nil {
		return fmt.Errorf("loadApp: %w", err) // chain wrapping
	}
	return nil
}

func validate(name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Message: "cannot be empty"}
	}
	return nil
}

func main() {
	// errors.Is — checks all wrapped errors in chain
	err := loadApp("/nonexistent/config.yaml")
	if err != nil {
		fmt.Println(err) // full chain

		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("file not found (via Is)")
		}
	}

	// errors.As — extract specific error type from chain
	valErr := validate("")
	var ve *ValidationError
	if errors.As(valErr, &ve) {
		fmt.Printf("field: %s, message: %s\n", ve.Field, ve.Message)
	}

	// Wrapping with defer
	err2 := doWithCleanup("task1")
	fmt.Println(err2)
}

func doWithCleanup(name string) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("doWithCleanup[%s]: %w", name, err)
		}
	}()
	return errors.New("something failed")
}
