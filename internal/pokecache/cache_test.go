package pokecache

import (
	"testing"
	"time"
)

func TestAddCacheEntry(t *testing.T) {

	var cache = NewCache()
	cases := []struct {
		key      string
		val      []byte
		expected map[string][]byte
	}{
		{
			key:      "toto",
			val:      []byte{120, 120},
			expected: map[string][]byte{"toto": {120, 120}},
		},
		{
			key:      "bisousbisous",
			val:      []byte{1, 10, 5},
			expected: map[string][]byte{"bisousbisous": {1, 10, 5}},
		},
		{
			key:      "toto",
			val:      []byte{12, 12},
			expected: map[string][]byte{"toto": {12, 12}},
		},
	}

	for _, c := range cases {
		cache.Add(c.key, c.val)
		if exist := cache.cacheEntry[c.key].val; exist == nil {
			t.Errorf("The key (%s) doesn't exist in Data map", c.key)
		}
		values := cache.cacheEntry[c.key].val
		expvalues := c.expected[c.key]
		if len(values) != len(expvalues) {
			t.Errorf("length does not match, have (%d) want (%d)", len(values), len(expvalues))
		}
		for i, v := range values {
			if v != expvalues[i] {
				t.Errorf("v (%d) does not match expected value (%d)", v, expvalues[i])
			}
		}
	}
}

func TestGetCacheEntry(t *testing.T) {

	var cache = Cache{
		cacheEntry: map[string]cacheEntry{
			"toto": {
				createAt: time.Now(),
				val:      []byte{120, 120},
			},
			"tota": {
				createAt: time.Now(),
				val:      []byte{42, 89},
			},
		},
	}
	cases := []struct {
		key      string
		expected []byte
	}{
		{
			key:      "toto",
			expected: []byte{120, 120},
		},
		{
			key:      "tota",
			expected: []byte{42, 89},
		},
	}

	for _, c := range cases {
		bytes, exist := cache.Get(c.key)
		if !exist {
			t.Errorf("Key %s does not exist", c.key)
		}
		if len(bytes) != len(c.expected) {
			t.Errorf("length does not match (%d vs %d)", len(bytes), len(c.expected))
		}
		for i, b := range bytes {
			if b != c.expected[i] {
				t.Errorf("byte %v does not match, expected : %v", b, c.expected[i])
			}
		}
	}

}

func TestReapLoop(t *testing.T) {

	var cache = map[int]*Cache{
		0: {
			age: 5 * time.Second,
			cacheEntry: map[string]cacheEntry{
				"toto": {
					createAt: time.Now().Add(0 * time.Second),
					val:      []byte{120, 120},
				},
				"tota": {
					createAt: time.Now(),
					val:      []byte{42, 89},
				},
			},
		},
		1: {
			age: 5 * time.Second,
			cacheEntry: map[string]cacheEntry{
				"tata": {
					createAt: time.Now().Add(6 * time.Second),
					val:      []byte{120, 120},
				},
				"titi": {
					createAt: time.Now(),
					val:      []byte{42, 89},
				},
			},
		},
	}
	cases := []struct {
		expectedRecords map[string]cacheEntry
	}{
		{
			expectedRecords: map[string]cacheEntry{},
		},
		{
			expectedRecords: map[string]cacheEntry{
				"tata": {
					createAt: time.Now().Add(6 * time.Second),
					val:      []byte{120, 120},
				},
			},
		},
	}

	for ci, c := range cases {
		ptr := cache[ci]
		ptr.ReapLoop()
		actualRecords := ptr.cacheEntry
		if len(actualRecords) != len(c.expectedRecords) {
			t.Errorf("length %v (actualRecords) does not match %v (expectedRecords)", len(actualRecords), len(c.expectedRecords))
		}
		for i, _ := range actualRecords {
			if _, ok := c.expectedRecords[i]; !ok {
				t.Errorf("key %v does not exist in expectedRecords", i)
			}
		}
	}
}
