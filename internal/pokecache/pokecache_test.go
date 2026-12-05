package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},

		{
			key: "https://instagram.com",
			val: []byte("cuteselfie"),
		},
		{
			key: "kocham przyrode ",
			val: []byte{},
		},
	}
	cache := NewCache(time.Hour)
	for _, c := range cases {
		cache.Add(c.key, c.val)

		val, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("expected to find key %s", c.key)
			continue
		}
		if string(val) != string(c.val) {
			t.Errorf("expected value %s, got %s", string(c.val), string(val))
		}
	}

	_, ok := cache.Get("https://RandomKeyBleehhhh.com")
	if ok {
		t.Errorf("expeceted not to find missing key")

	}
	cache.Add("https://example.com", []byte("NewWartoschehexdpl"))
	val, ok := cache.Get("https://example.com")
	if !ok || string(val) != "NewWartoschehexdpl" {
		t.Errorf("expected overwritten value 'NewWartoschehexdpl', got '%s'", string(val))
	}

}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))
	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}
	time.Sleep(waitTime)
	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("failed to clean up")
		return
	}

}
