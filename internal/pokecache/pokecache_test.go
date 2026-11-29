package pokecache

import "testing"

func TestCache(t *testing.T) {
	cache := NewCache()
	cases := []struct {
		key   string
		value []byte
	}{
		{"key1", []byte("value1")},
		{"key2", []byte("value2")},
		{"key3", []byte("value3")},
	}

	for _, c := range cases {
		cache.Add(c.key, c.value)
	}

	for _, c := range cases {
		if val, ok := cache.Get(c.key); !ok || val == nil || string(val) != string(c.value) {
			t.Errorf("Expected %s for key %s, got %s", c.value, c.key, val)
		}
	}
}
