package pokecache

import (
	"testing"
)

func TestAddGet(t *testing.T) {
	cache := NewCache()
	key := "key1"
	val := []byte("val1")

	cache.Add(key, val)

	got, ok := cache.Get(key)

	if !ok {
		t.Errorf("Key was not found. Received: %t", ok)
	}

	if string(got) != string(val) {
		t.Errorf("Values are not equivalent. Expected %q, Received: %q", val, got)
	}
}

func TestMissingKey(t *testing.T) {
	cache := NewCache()
	key := "missing"

	got, ok := cache.Get(key)

	if ok {
		t.Errorf("Key was found. Expected: %t, Received %t", false, ok)
	}

	if got != nil {
		t.Errorf("Value is not nil. Expected: nil, Received: %q", got)
	}
}

func TestReplacedValue(t *testing.T) {
	cache := NewCache()
	key := "color"

	val1 := []byte("red")
	cache.Add(key, val1)

	val2 := []byte("blue")
	cache.Add(key, val2)

	got, ok := cache.Get(key)

	if !ok {
		t.Errorf("Key was not found. Received: %t", ok)
	}

	if string(got) != string(val2) {
		t.Errorf("Incorrect value was retrieved. Expected: %s, Received: %s", val2, got)
	}
}

func TestMultipleKeys(t *testing.T) {
	cache := NewCache()
	key1 := "apple"
	val1 := []byte("red")

	cache.Add(key1, val1)

	key2 := "banana"
	val2 := []byte("yellow")

	cache.Add(key2, val2)

	got1, ok1 := cache.Get(key1)

	got2, ok2 := cache.Get(key2)

	if !ok1 {
		t.Errorf("Key was not found. Received: %t", ok1)
	}

	if string(got1) != string(val1) {
		t.Errorf("Values are not equivalent. Expected %q, Received: %q", val1, got1)
	}

	if !ok2 {
		t.Errorf("Key was not found. Received: %t", ok2)
	}

	if string(got2) != string(val2) {
		t.Errorf("Values are not equivalent. Expected %q, Received: %q", val2, got2)
	}
}
