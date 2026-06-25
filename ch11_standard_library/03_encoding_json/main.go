package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type Person struct {
	Name    string   `json:"name"`
	Age     int      `json:"age"`
	Email   string   `json:"email,omitempty"` // omit if empty
	private string   // unexported — not marshaled
}

type Response struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	// Marshal — Go → JSON
	p := Person{Name: "Alice", Age: 30, Email: "alice@example.com"}
	data, err := json.Marshal(p)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))

	// MarshalIndent — pretty print
	pretty, _ := json.MarshalIndent(p, "", "  ")
	fmt.Println(string(pretty))

	// Unmarshal — JSON → Go
	jsonStr := `{"name":"Bob","age":25}`
	var p2 Person
	if err := json.Unmarshal([]byte(jsonStr), &p2); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(p2.Name, p2.Age)

	// JSON streams — encoder/decoder for io.Reader/Writer
	encoder := json.NewEncoder(&bytes.Buffer{})
	_ = encoder.Encode(Person{Name: "Carol", Age: 28})

	decoder := json.NewDecoder(strings.NewReader(`{"name":"Dave","age":22}`))
	var p3 Person
	_ = decoder.Decode(&p3)
	fmt.Println(p3)

	// map for dynamic JSON
	raw := `{"status":200,"message":"ok","data":{"id":1}}`
	var m map[string]interface{}
	json.Unmarshal([]byte(raw), &m)
	fmt.Println(m["status"], m["message"])

	// Custom JSON parsing with json.RawMessage
	type Container struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}
	c := Container{}
	json.Unmarshal([]byte(`{"type":"user","payload":{"name":"Eve"}}`), &c)
	fmt.Println(c.Type, string(c.Payload))
}
