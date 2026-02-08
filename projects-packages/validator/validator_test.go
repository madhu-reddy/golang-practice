package validator

import "testing"

func TestIsEmail(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"user@example.com", true},
		{"name.last@domain.co", true},
		{"invalid-email", false},
		{"@missing.com", false},
		{"user@.com", false},
		{"", false},
	}
	for _, tc := range tests {
		got := IsEmail(tc.input)
		if got != tc.want {
			t.Errorf("IsEmail(%q) = %t, want %t", tc.input, got, tc.want)
		}
	}
}

func TestIsURL(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"https://golang.org", true},
		{"http://example.com/path?q=1", true},
		{"not-a-url", false},
		{"ftp://invalid.com", false},
		{"", false},
	}
	for _, tc := range tests {
		got := IsURL(tc.input)
		if got != tc.want {
			t.Errorf("IsURL(%q) = %t, want %t", tc.input, got, tc.want)
		}
	}
}

func TestIsNumeric(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"12345", true},
		{"123abc", false},
		{"", false},
		{"0", true},
	}
	for _, tc := range tests {
		got := IsNumeric(tc.input)
		if got != tc.want {
			t.Errorf("IsNumeric(%q) = %t, want %t", tc.input, got, tc.want)
		}
	}
}

func TestIsAlpha(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"Hello", true},
		{"Hello123", false},
		{"", false},
		{"abc", true},
	}
	for _, tc := range tests {
		got := IsAlpha(tc.input)
		if got != tc.want {
			t.Errorf("IsAlpha(%q) = %t, want %t", tc.input, got, tc.want)
		}
	}
}

func TestIsStrongPassword(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"Passw0rd!", true},
		{"weak", false},
		{"NoSpecial1", false},
		{"nouppercase1!", false},
		{"NOLOWERCASE1!", false},
		{"NoDigits!!", false},
		{"Ab1!", false}, // too short
	}
	for _, tc := range tests {
		got := IsStrongPassword(tc.input)
		if got != tc.want {
			t.Errorf("IsStrongPassword(%q) = %t, want %t", tc.input, got, tc.want)
		}
	}
}

func TestIsNotEmpty(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"hello", true},
		{"  hello  ", true},
		{"", false},
		{"   ", false},
	}
	for _, tc := range tests {
		got := IsNotEmpty(tc.input)
		if got != tc.want {
			t.Errorf("IsNotEmpty(%q) = %t, want %t", tc.input, got, tc.want)
		}
	}
}

func TestIsInRange(t *testing.T) {
	tests := []struct {
		n, min, max int
		want        bool
	}{
		{5, 1, 10, true},
		{1, 1, 10, true},
		{10, 1, 10, true},
		{0, 1, 10, false},
		{15, 1, 10, false},
	}
	for _, tc := range tests {
		got := IsInRange(tc.n, tc.min, tc.max)
		if got != tc.want {
			t.Errorf("IsInRange(%d, %d, %d) = %t, want %t", tc.n, tc.min, tc.max, got, tc.want)
		}
	}
}
