package main

import "testing"

// roygbV roygBv royGbv roYgbv rOygbv Roygbvroygbvroygbv
//
//
//
// vbgyor
// 6 11 16 21 26 30 (если не считать последнюю R)

func TestDay2Part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"Part II: vrvbvg", "vrvbvg", 33},
		{"Part II: groovyyoyo", "groovyyoyo", 55},
		{"Part II: roygbvroygbvroygbv", "roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Day2Part2(tt.input)

			if got != tt.want {
				t.Errorf("Day2Part2(%v) = %v, want %d", tt.input, got, tt.want)
			}
		})
	}
}
