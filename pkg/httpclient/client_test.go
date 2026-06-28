package httpclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	c := New(10*time.Second, false)
	if c == nil {
		t.Fatal("expected non-nil client")
	}
	defer c.Close()
}

func TestNewClientInsecure(t *testing.T) {
	c := New(10*time.Second, true)
	if c == nil {
		t.Fatal("expected non-nil client")
	}
	defer c.Close()
}

func TestGetSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	c := New(5*time.Second, false)
	defer c.Close()

	status, _, err := c.Get(server.URL, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != http.StatusOK {
		t.Errorf("expected 200, got %d", status)
	}
}

func TestGetWithHeaders(t *testing.T) {
	var receivedUA string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedUA = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	c := New(5*time.Second, false)
	defer c.Close()

	headers := map[string]string{"User-Agent": "TestAgent/1.0"}
	_, _, err := c.Get(server.URL, headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if receivedUA != "TestAgent/1.0" {
		t.Errorf("expected TestAgent/1.0, got %s", receivedUA)
	}
}

func TestGetTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer server.Close()

	c := New(100*time.Millisecond, false)
	defer c.Close()

	_, _, err := c.Get(server.URL, nil)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}
