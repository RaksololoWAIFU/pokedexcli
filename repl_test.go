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
			input:    " Hello world ",
			expected: []string{"hello", "world"},
		},

		{
			input:    " jestem drzewem",
			expected: []string{"jestem", "drzewem"},
		},
		{
			input:    "kocham przyrode ",
			expected: []string{"kocham", "przyrode"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("the length dont match %v : %v", actual, c.expected)
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("words do not match %v : %v", word, expectedWord)
			}
		}
	}
}
