package overlay

import "testing"

func TestClamp(t *testing.T) {
	single := []Rect{{0, 0, 1920, 1040}}
	dual := []Rect{{-1920, 0, 1920, 1040}, {0, 0, 2560, 1400}}

	tests := []struct {
		name  string
		r     Rect
		areas []Rect
		want  Rect
	}{
		{"no work areas returns r unchanged", Rect{5, 6, 540, 480}, nil, Rect{5, 6, 540, 480}},
		{"inside one area unchanged", Rect{100, 100, 540, 480}, single, Rect{100, 100, 540, 480}},
		{"hanging off the right edge", Rect{1700, 100, 540, 480}, single, Rect{1380, 100, 540, 480}},
		{"two monitors, more on left", Rect{-300, 100, 540, 480}, dual, Rect{-540, 100, 540, 480}},
		{"two monitors, more on right", Rect{-100, 100, 540, 480}, dual, Rect{0, 100, 540, 480}},
		{"monitor is gone, nearest area", Rect{5000, 3000, 540, 480}, single, Rect{1380, 560, 540, 480}},
		{"bigger than the area is shrunk", Rect{0, 0, 3000, 2000}, single, Rect{0, 0, 1920, 1040}},
		{"zero-size rect unchanged", Rect{10, 10, 0, 0}, single, Rect{10, 10, 0, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Clamp(tc.r, tc.areas); got != tc.want {
				t.Errorf("Clamp(%v) = %v, want %v", tc.r, got, tc.want)
			}
		})
	}
}
