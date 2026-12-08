package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestCacheAddAndGet(t *testing.T) {
	cache := NewCache(time.Hour)
	want := []byte("pikachu")
	cache.Add("pokemon", want)

	got, ok := cache.Get("pokemon")
	if !ok {
		t.Fatal("Get() reported that an added key was missing")
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("Get() = %q, want %q", got, want)
	}
}

func TestCacheGetMissingKey(t *testing.T) {
	cache := NewCache(time.Hour)

	got, ok := cache.Get("missing")
	if ok {
		t.Fatal("Get() reported that a missing key exists")
	}
	if got != nil {
		t.Fatalf("Get() = %v, want nil", got)
	}
}

func TestCacheReplaceValueAndPreserveOtherKeys(t *testing.T) {
	cache := NewCache(time.Hour)
	cache.Add("first", []byte("old"))
	cache.Add("second", []byte("unchanged"))
	cache.Add("first", []byte("new"))

	got, ok := cache.Get("first")
	if !ok {
		t.Fatal("Get() reported that the replaced key was missing")
	}
	if want := []byte("new"); !bytes.Equal(got, want) {
		t.Fatalf("Get(first) = %q, want %q", got, want)
	}

	got, ok = cache.Get("second")
	if !ok {
		t.Fatal("Get() reported that the second key was missing")
	}
	if want := []byte("unchanged"); !bytes.Equal(got, want) {
		t.Fatalf("Get(second) = %q, want %q", got, want)
	}
}

func TestCacheKeepsFreshEntries(t *testing.T) {
	cache := NewCache(200 * time.Millisecond)
	want := []byte("fresh")
	cache.Add("fresh", want)
	time.Sleep(50 * time.Millisecond)

	got, ok := cache.Get("fresh")
	if !ok {
		t.Fatal("fresh entry was reaped too early")
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("Get() = %q, want %q", got, want)
	}
}

func TestCacheReapsOldEntries(t *testing.T) {
	cache := NewCache(20 * time.Millisecond)
	cache.Add("old", []byte("stale"))
	deadline := time.After(time.Second)
	checkTicker := time.NewTicker(5 * time.Millisecond)
	defer checkTicker.Stop()

	for {
		select {
		case <-deadline:
			t.Fatal("old entry was not reaped within one second")
		case <-checkTicker.C:
			if _, ok := cache.Get("old"); !ok {
				return
			}
		}
	}
}
