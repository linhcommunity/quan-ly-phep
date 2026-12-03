package handlers

import "testing"

func TestLevenshtein(t *testing.T) {
	tests := []struct {
		left, right string
		want        int
	}{
		{left: "", right: "", want: 0},
		{left: "xã", right: "", want: 2},
		{left: "phuong", right: "phuong", want: 0},
		{left: "phuong", right: "phuongx", want: 1},
		{left: "kitten", right: "sitting", want: 3},
	}
	for _, test := range tests {
		if got := levenshtein(test.left, test.right); got != test.want {
			t.Errorf("levenshtein(%q, %q) = %d, want %d", test.left, test.right, got, test.want)
		}
	}
}

func TestNormalizeNhapNgu(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "1/2002", want: "01/2002"},
		{input: "01/2002", want: "01/2002"},
		{input: "2/2002", want: "02/2002"},
		{input: "09/2002", want: "09/2002"},
		{input: "10/2002", want: "10/2002"},
		{input: "12/2002", want: "12/2002"},
	}
	for _, test := range tests {
		got, err := normalizeNhapNgu(test.input)
		if err != nil {
			t.Errorf("normalizeNhapNgu(%q) returned error: %v", test.input, err)
			continue
		}
		if got != test.want {
			t.Errorf("normalizeNhapNgu(%q) = %q, want %q", test.input, got, test.want)
		}
	}

	for _, input := range []string{"", "13/2002", "001/2002", "9/02", "thang9/2002"} {
		if _, err := normalizeNhapNgu(input); err == nil {
			t.Errorf("normalizeNhapNgu(%q) should return an error", input)
		}
	}
}
