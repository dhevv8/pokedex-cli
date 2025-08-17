package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases:=[]struct{
		input string
		expected []string
	}{
		{
            input:    "  hello  world  ",
            expected: []string{"hello", "world"},
        },
        {
            input:    "Charmander Bulbasaur PIKACHU",
            expected: []string{"charmander", "bulbasaur", "pikachu"},
        },
        {
            input:    "   spaced   out   ",
            expected: []string{"spaced", "out"},
        },
	}
	for _,c:=range cases{
		actual:=cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Expected length %d, got %d for input '%s'", len(c.expected), len(actual), c.input)
			continue
		}
		for i:=range actual{
			word:= actual[i]
			if word != c.expected[i] {
				t.Errorf("Expected '%s', got '%s' for input '%s'", c.expected[i], word, c.input)
			}
		}
	}
}

