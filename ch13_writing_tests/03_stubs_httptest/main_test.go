package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// httptest.NewServer — real HTTP server for integration tests
func TestGetUser_httptest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := User{ID: 1, Name: "Alice"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)
	}))
	defer server.Close()

	svc := NewUserService(server.URL)
	user, err := svc.GetUser(1)
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "Alice" {
		t.Errorf("got %q, want %q", user.Name, "Alice")
	}
}

// Stub via interface
type mockHTTPClient struct {
	resp *http.Response
	err  error
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return m.resp, m.err
}

func TestGetUser_error(t *testing.T) {
	svc := &UserService{
		baseURL: "http://test",
		client:  &mockHTTPClient{err: http.ErrHandlerTimeout},
	}
	_, err := svc.GetUser(1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
