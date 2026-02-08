package stringutil

import "testing"

func TestReverse(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"hello", "olleh"},
		{"", ""},
		{"a", "a"},
		{"racecar", "racecar"},
	}
	for _, tc := range tests {
		got := Reverse(tc.input)
		if got != tc.want {
			t.Errorf("Reverse(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"racecar", true},
		{"hello", false},
		{"A man a plan a canal Panama", true},
		{"", true},
		{"Madam", true},
	}
	for _, tc := range tests {
		got := IsPalindrome(tc.input)
		if got != tc.want {
			t.Errorf("IsPalindrome(%q) = %t, want %t", tc.input, got, tc.want)
		}
	}
}

func TestWordCount(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"Go is awesome", 3},
		{"", 0},
		{"hello", 1},
		{"  spaced  out  words  ", 3},
	}
	for _, tc := range tests {
		got := WordCount(tc.input)
		if got != tc.want {
			t.Errorf("WordCount(%q) = %d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestCapitalize(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"hello world", "Hello World"},
		{"go is great", "Go Is Great"},
		{"", ""},
		{"already Capitalized", "Already Capitalized"},
	}
	for _, tc := range tests {
		got := Capitalize(tc.input)
		if got != tc.want {
			t.Errorf("Capitalize(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input  string
		maxLen int
		want   string
	}{
		{"Hello, World!", 8, "Hello..."},
		{"short", 10, "short"},
		{"Hi", 2, "Hi"},
		{"Hello", 3, "Hel"},
	}
	for _, tc := range tests {
		got := Truncate(tc.input, tc.maxLen)
		if got != tc.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tc.input, tc.maxLen, got, tc.want)
		}
	}
}
