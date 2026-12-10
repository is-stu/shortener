package shortcode

import (
	"errors"
	"strings"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		in   uint64
		want string
	}{
		{0, "0"},
		{61, "Z"},
		{62, "10"},
		{1000000, "4c92"},
	}

	for _, tt := range tests {
		got := Encode(tt.in)
		t.Log("Got:", got)
		if got != tt.want {
			t.Errorf("Encode(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestDecode(t *testing.T) {
	tests := []struct {
		in      string
		want    uint64
		wantErr error
	}{
		{"0", 0, nil},
		{"Z", 61, nil},
		{"10", 62, nil},
		{"4c92", 1000000, nil},
		{"", 0, ErrInvalidLength},
		{"ab-c", 0, ErrInvalidChar},
		{"lYGhA16ahyg", 0, ErrOverflow},
	}

	for _, tt := range tests {
		got, err := Decode(tt.in)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("Decode(%q) error = %v, want %v", tt.in, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("Decode(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestGenerate(t *testing.T) {
	code, err := Generate(7)
	if err != nil {
		t.Fatalf("Generate(7) error = %v", err)
	}
	if len(code) != 7 {
		t.Errorf("len = %d, want 7", len(code))
	}
	for i := 0; i < len(code); i++ {
		if strings.IndexByte(Alphabet, code[i]) == -1 {
			t.Errorf("invalid char %q in %q", code[i], code)
		}
	}
}

func TestGenerateInvalidLength(t *testing.T) {
	for _, n := range []int{0, -1} {
		if _, err := Generate(n); !errors.Is(err, ErrInvalidLength) {
			t.Errorf("Generate(%d) error = %v, want %v", n, err, ErrInvalidLength)
		}
	}
}

func TestGenerateUnique(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 10000; i++ {
		code, err := Generate(7)
		if err != nil {
			t.Fatal(err)
		}
		if seen[code] {
			t.Fatalf("duplicate code %q after %d iterations", code, i)
		}
		seen[code] = true
	}
}
