package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 10 * time.Millisecond

	cache := NewCache(interval)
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
	const interval = 10 * time.Millisecond

	cache := NewCache(interval)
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
	const interval = 10 * time.Millisecond

	cache := NewCache(interval)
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
	const interval = 10 * time.Millisecond

	cache := NewCache(interval)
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

func TestReapLoop(t *testing.T) {
	const interval = 10 * time.Millisecond
	s := NewCache(interval)

	s.Add("k", []byte("v"))

	//fresh: Should still be there right away
	if _, ok := s.Get("k"); !ok {
		t.Fatal("expected fresh entry")
	}

	//wait past expiry plus at least one more tick
	time.Sleep(3 * interval)

	if _, ok := s.Get("k"); ok {
		t.Fatal("expected entry to be reaped")
	}
}

func TestFreshEntryStays(t *testing.T) {
	const interval = time.Second
	s := NewCache(interval)

	s.Add("k", []byte("v"))

	//fresh: Should still be there right away
	if _, ok := s.Get("k"); !ok {
		t.Fatal("expected fresh entry")
	}

	//waits a short interval, way under the interval
	time.Sleep(50 * time.Millisecond)

	val, ok := s.Get("k")

	if !ok {
		t.Fatal("entry missing")
	}
	if string(val) != "v" {
		t.Fatalf("expected %q, got %q", "v", string(val))
	}
}
