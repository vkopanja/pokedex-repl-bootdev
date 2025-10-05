package pokecache

import (
	"testing"
	"time"
)

func TestCache_Add(t *testing.T) {
	cache := NewCache(10 * time.Second)
	cache.Add("test1", []byte("test string"))
}

func TestCache_Get(t *testing.T) {
	expected := "test string"

	cache := NewCache(10 * time.Second)
	cache.Add("test1", []byte(expected))

	value, exists := cache.Get("test1")
	if !exists {
		t.Fatalf("expected key test1 not found in cache")
	}

	cacheValue := string(value)
	if cacheValue != expected {
		t.Errorf("expected value was %s, found %s", expected, cacheValue)
	}
}

func TestCache_Reaping(t *testing.T) {
	expected := "test string"

	cache := NewCache(2 * time.Second)
	cache.Add("test1", []byte(expected))

	value, exists := cache.Get("test1")
	if !exists {
		t.Fatalf("expected key test1 not found in cache")
	}

	cacheValue := string(value)
	if cacheValue != expected {
		t.Errorf("expected value was %s, found %s", expected, cacheValue)
	}

	time.Sleep(4 * time.Second)

	_, exists = cache.Get("test1")
	if exists {
		t.Fatalf("key 'test1' not reaped from cache after 4 seconds")
	}
}
