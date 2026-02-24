package repl

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCleanInput(t *testing.T) {
	tests := map[string]struct {
		input string
		want []string
	}{
		"with leading and trailling space": { input: " hello world ", want: []string{ "hello", "world" } },
		"with double leading spaces": { input: "  hello earth", want: []string{ "hello", "earth" } },
		"with double inner spaces": { input: "hello  Terra", want: []string{ "hello", "terra" } },
		"with no spaces": { input: "mapa-mundi", want: []string{ "mapa-mundi" } },
		"with non Latin characters": { input: "It's 重音テト's world!", want: []string{ "it's", "重音テト's", "world!" } },
		"just a space": { input: " ", want: []string{ } },
		"0-lenght string": { input: "", want: []string{ } },
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got := cleanInput(tc.input)
			diff := cmp.Diff(tc.want, got)
			if diff != "" {
				t.Fatal(diff)
			}
		})
	}
}
