package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunAuth(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Authenticated-User")
		if got != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer srv.Close()

	if err := runAuth([]string{"--host", srv.URL}, "secret"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if got != "secret" {
		t.Fatalf("header = %q, want %q", got, "secret")
	}
	if err := runAuth([]string{"--host", srv.URL}, "wrong"); err == nil {
		t.Fatal("expected error on 401")
	}
	if err := runAuth(nil, "secret"); err == nil {
		t.Fatal("expected error without --host")
	}
	if err := runAuth([]string{"--host", srv.URL}, ""); err == nil {
		t.Fatal("expected error without AUTH_TOKEN")
	}
}
