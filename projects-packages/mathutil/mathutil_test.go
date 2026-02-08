package mathutil

import "testing"

func TestAdd(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{2, 3, 5},
		{-1, 1, 0},
		{0, 0, 0},
		{-5, -3, -8},
	}
	for _, tc := range tests {
		got := Add(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("Add(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestSubtract(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{10, 5, 5},
		{1, 1, 0},
		{0, 5, -5},
	}
	for _, tc := range tests {
		got := Subtract(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("Subtract(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{3, 4, 12},
		{-2, 5, -10},
		{0, 100, 0},
	}
	for _, tc := range tests {
		got := Multiply(tc.a, tc.b)
		if got != tc.want {
			t.Errorf("Multiply(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestDivide(t *testing.T) {
	result, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("Divide(10, 2) returned unexpected error: %v", err)
	}
	if result != 5 {
		t.Errorf("Divide(10, 2) = %f, want 5", result)
	}

	_, err = Divide(10, 0)
	if err == nil {
		t.Error("Divide(10, 0) should return error, got nil")
	}
}

func TestFactorial(t *testing.T) {
	tests := []struct {
		n       int
		want    int
		wantErr bool
	}{
		{0, 1, false},
		{1, 1, false},
		{5, 120, false},
		{6, 720, false},
		{-1, 0, true},
	}
	for _, tc := range tests {
		got, err := Factorial(tc.n)
		if tc.wantErr && err == nil {
			t.Errorf("Factorial(%d) should return error", tc.n)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("Factorial(%d) returned unexpected error: %v", tc.n, err)
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("Factorial(%d) = %d, want %d", tc.n, got, tc.want)
		}
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{0, false},
		{1, false},
		{2, true},
		{3, true},
		{4, false},
		{17, true},
		{20, false},
		{97, true},
	}
	for _, tc := range tests {
		got := IsPrime(tc.n)
		if got != tc.want {
			t.Errorf("IsPrime(%d) = %t, want %t", tc.n, got, tc.want)
		}
	}
}
