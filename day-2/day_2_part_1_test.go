// package main
//
// import "testing"
//
// // roygbV roygBv royGbv roYgbv rOygbv Roygbvroygbvroygbv
// //
// //
// //
// // vbgyor
// // 6 11 16 21 26 30 (если не считать последнюю R)
//
// func TestDay2Part1(t *testing.T) {
// 	tests := []struct {
// 		name  string
// 		input string
// 		want  int
// 	}{
// 		{"Part I: roygbv", "roygbv", 11},
// 		{"Part I: vbgyor", "vbgyor", 30},
// 		{"Part I: vvvvvv", "vvvvvv", 35},
// 		{"Part I: obbvb", "obbvb", 16},
// 	}
//
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := Day2Part2(tt.input)
//
// 			if got != tt.want {
// 				t.Errorf("Day2(%v) = %v, want %d", tt.input, got, tt.want)
// 			}
// 		})
// 	}
// }
