package main

import (
	"os"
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
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "\tHello\nWORLD\t",
			expected: []string{"hello", "world"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q): got %d words, want %d", c.input, len(actual), len(c.expected))
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("cleanInput(%q): word %d = %q, want %q", c.input, i, word, expectedWord)
			}
		}
	}
}

func TestStartReplSharesConfig(t *testing.T) {
	input, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	if _, err := writer.WriteString("first\nsecond\n"); err != nil {
		writer.Close()
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	originalStdin := os.Stdin
	os.Stdin = input
	defer func() { os.Stdin = originalStdin }()

	cfg := &config{commands: make(map[string]cliCommand)}
	called := false
	cfg.commands["first"] = cliCommand{callback: func(got *config, args []string) error {
		if got != cfg {
			t.Error("callback did not receive the shared config")
		}
		got.commands["second"] = cliCommand{callback: func(got *config, args []string) error {
			if got != cfg {
				t.Error("second callback did not receive the shared config")
			}
			called = true
			return nil
		}}
		return nil
	}}

	startRepl(cfg)
	if !called {
		t.Error("REPL did not use the updated shared command registry")
	}
}
