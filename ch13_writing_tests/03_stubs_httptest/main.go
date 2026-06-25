package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// UserClient depends on an interface (easy to stub in tests)
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type UserService struct {
	baseURL string
	client  HTTPClient
}

func NewUserService(baseURL string) *UserService {
	return &UserService{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *UserService) GetUser(id int) (User, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/users/%d", s.baseURL, id), nil)
	if err != nil {
		return User{}, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return User{}, err
	}
	defer resp.Body.Close()

	var u User
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return User{}, err
	}
	return u, nil
}

func main() {
	svc := NewUserService("https://jsonplaceholder.typicode.com")
	u, err := svc.GetUser(1)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("User: %+v\n", u)
}
