package main

import (
	"github.com/LoicBarel/pokedexcli/internal/pokecache"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello    world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "qual lumpur WOWOWW Incroyable",
			expected: []string{"qual", "lumpur", "wowoww", "incroyable"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("lenghth does not match: %v vs %v", actual, c.expected)
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("'%v' does not match expected word '%v'", word, expectedWord)
			}
		}

	}
}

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
	}

	for _, c := range cases {
		cache.Add(c.key, c.val)
	}
}
