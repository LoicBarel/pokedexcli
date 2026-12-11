package pokecache

import (
	"testing"
)

func TestAddingCacheEntry(t *testing.T) {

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
			key:      "totoa",
			val:      []byte{12, 12},
			expected: map[string][]byte{"toto": {12, 12}},
		},
	}

	for _, c := range cases {
		cache.Add(c.key, c.val)
		if exist := cache.Data[c.key]; exist == nil {
			t.Errorf("The key (%s) doesn't exist in Data map", c.key)
		}
		values := cache.Data[c.key]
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
