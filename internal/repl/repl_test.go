package repl

import "testing"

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
			input:    "hello         world         ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello   abc      world         ",
			expected: []string{"hello", "abc", "world"},
		},
		{
			input:    "world",
			expected: []string{"world"},
		},
		{
			input:    "            ",
			expected: []string{},
		},
		{
			input:    "",
			expected: []string{},
		},
	}
	for _, c := range cases {
		actual := CleanInput(c.input)
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Fatalf("expected: %v == %v", word, expectedWord)
			}
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
		}
	}
}
