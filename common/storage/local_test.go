package storage

import (
	"context"
	"strings"
	"testing"
)

func TestLocalStorePutAndGet(t *testing.T) {
	store, err := NewLocal(t.TempDir(), "http://localhost/upload")
	if err != nil {
		t.Fatal(err)
	}
	object, err := store.Put(context.Background(), "customer/avatar.txt", "text/plain", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := store.Get(context.Background(), "customer/avatar.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "hello" {
		t.Fatalf("body = %q, want hello", raw)
	}
	if object.Key != "customer/avatar.txt" {
		t.Fatalf("key = %q", object.Key)
	}
}

func TestLocalStoreRejectsTraversal(t *testing.T) {
	store, err := NewLocal(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Put(context.Background(), "../secret.txt", "text/plain", strings.NewReader("bad")); err == nil {
		t.Fatal("expected traversal key to be rejected")
	}
}
