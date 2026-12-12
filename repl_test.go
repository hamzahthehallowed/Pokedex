package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "PIKACHU",
			expected: []string{"pikachu"},
		},
		{
			input:    " ",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// Checks the length of the actual slice

		if len(actual) != len(c.expected) {
			t.Errorf("Slice lengths don't match: got %v, want %v", len(actual), len(c.expected))
			continue
		}
		// If the lengths don't match, prints Errorf

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Words do not match: got %v, want %v", word, expectedWord)
			}
		}
	}

}
