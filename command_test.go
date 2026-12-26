package command_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-while"
)

// errBad is the error of the body for the line "bad".
var errBad = errors.New("bad")

// words returns each word of a line as a line.
func words(line []byte) ([][]byte, error) {
	if string(line) == "bad" {
		return nil, errBad
	}
	var lines [][]byte
	for word := range strings.FieldsSeq(string(line)) {
		lines = append(lines, []byte(word))
	}
	return lines, nil
}

func TestWhile(t *testing.T) {
	for _, tt := range []struct {
		name     string
		input    []string
		want     []string
		wantErrs int
	}{
		{name: "W1 one line for each", input: []string{"a", "b"}, want: []string{"a", "b"}},
		{name: "W1 more and no lines", input: []string{"a b", "", "c"}, want: []string{"a", "b", "c"}},
		{name: "W1 no input"},
		{name: "W3 an error", input: []string{"a", "bad", "b"}, want: []string{"a", "b"}, wantErrs: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := make([][]byte, len(tt.input))
			for i, line := range tt.input {
				in[i] = []byte(line)
			}
			var got []string
			errs := 0
			for item := range command.While(words).Execute(t.Context(), gloo.StreamOf(in...)).Chan() {
				switch {
				case item.Error == nil:
					got = append(got, string(item.Value))
				case errors.Is(item.Error, errBad):
					errs++
				default:
					t.Errorf("unexpected error: %v", item.Error)
				}
			}
			if !slices.Equal(got, tt.want) || errs != tt.wantErrs {
				t.Errorf("got %q with %d errors, want %q with %d", got, errs, tt.want, tt.wantErrs)
			}
		})
	}
}

func TestWhile_RunsDoNotOverlap(t *testing.T) {
	running := 0 // the race detector reports two runs at the same time
	body := func(line []byte) ([][]byte, error) {
		running++
		defer func() { running-- }()
		if running != 1 {
			t.Errorf("W2: got %d runs at the same time", running)
		}
		return [][]byte{line}, nil
	}
	in := gloo.StreamOf(slices.Repeat([][]byte{[]byte("a")}, 100)...)
	if got, err := gloo.Collect(t.Context(), command.While(body).Execute(t.Context(), in)); len(got) != 100 ||
		err != nil {
		t.Errorf("got %d lines, %v, want 100", len(got), err)
	}
}
